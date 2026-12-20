// Package mail sends transactional email through a Postgres-backed job queue
// (River): the email is enqueued in the same transaction as the change that
// causes it (a reset token, a new account), and a worker delivers it with
// retries and exponential backoff. No extra infrastructure: Postgres is
// already the source of truth.
package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"react-golang/internal/platform/metrics"
)

// Message is a plain-text email.
type Message struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Text    string `json:"text"`
}

// Sender delivers one message now.
type Sender interface {
	Send(ctx context.Context, msg Message) error
}

// NewSender returns an SMTP sender, or (SMTP_URL empty, development only) a
// sender that writes the email to the log so links can be copied from it.
func NewSender(smtpURL, from string, logger *slog.Logger) (Sender, error) {
	fromAddr, err := mail.ParseAddress(from)
	if err != nil {
		return nil, fmt.Errorf("MAIL_FROM is not a valid address: %w", err)
	}
	if smtpURL == "" {
		return logSender{logger: logger}, nil
	}
	u, err := url.Parse(smtpURL)
	if err != nil || u.Hostname() == "" {
		return nil, errors.New("SMTP_URL must look like smtp://user:pass@host:587")
	}
	return &smtpSender{url: u, from: fromAddr}, nil
}

type logSender struct{ logger *slog.Logger }

func (s logSender) Send(ctx context.Context, msg Message) error {
	s.logger.WarnContext(ctx, "SMTP_URL not set, email not sent (development only)",
		"to", msg.To, "subject", msg.Subject, "text", msg.Text)
	return nil
}

type smtpSender struct {
	url  *url.URL
	from *mail.Address
}

// Send speaks SMTP: implicit TLS for smtps://, STARTTLS when the server offers
// it for smtp://, and AUTH PLAIN when the URL has credentials.
func (s *smtpSender) Send(ctx context.Context, msg Message) error {
	host := s.url.Hostname()
	port := s.url.Port()
	if port == "" {
		port = map[bool]string{true: "465", false: "587"}[s.url.Scheme == "smtps"]
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	dialer := &net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, port))
	if err != nil {
		return fmt.Errorf("smtp dial: %w", err)
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	tlsConfig := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
	if s.url.Scheme == "smtps" {
		conn = tls.Client(conn, tlsConfig)
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("smtp handshake: %w", err)
	}
	defer func() { _ = client.Close() }()

	if ok, _ := client.Extension("STARTTLS"); ok && s.url.Scheme == "smtp" {
		if err := client.StartTLS(tlsConfig); err != nil {
			return fmt.Errorf("smtp starttls: %w", err)
		}
	}
	if user := s.url.User; user != nil {
		password, _ := user.Password()
		if err := client.Auth(smtp.PlainAuth("", user.Username(), password, host)); err != nil {
			return fmt.Errorf("smtp auth: %w", err)
		}
	}
	if err := client.Mail(s.from.Address); err != nil {
		return fmt.Errorf("smtp MAIL FROM: %w", err)
	}
	if err := client.Rcpt(msg.To); err != nil {
		return fmt.Errorf("smtp RCPT TO: %w", err)
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp DATA: %w", err)
	}
	if _, err := w.Write(s.render(msg)); err != nil {
		return fmt.Errorf("smtp write: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("smtp send: %w", err)
	}
	return client.Quit()
}

// render builds the RFC 5322 message. Header values cannot carry CR/LF
// (header injection): addresses come from validated data, subjects are constants.
func (s *smtpSender) render(msg Message) []byte {
	clean := func(v string) string { return strings.NewReplacer("\r", "", "\n", "").Replace(v) }
	id := make([]byte, 12)
	_, _ = rand.Read(id)

	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\n", s.from.String())
	fmt.Fprintf(&b, "To: %s\r\n", clean(msg.To))
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", clean(msg.Subject)))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().UTC().Format(time.RFC1123Z))
	fmt.Fprintf(&b, "Message-ID: <%s@%s>\r\n", hex.EncodeToString(id), s.url.Hostname())
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
	qp := quotedprintable.NewWriter(&b)
	_, _ = qp.Write([]byte(strings.ReplaceAll(msg.Text, "\n", "\r\n")))
	_ = qp.Close()
	return b.Bytes()
}

// SendEmailArgs is the queued job. It holds single-use links, so completed
// jobs are kept only briefly (see the River client config in package app).
type SendEmailArgs struct {
	Message
}

func (SendEmailArgs) Kind() string { return "send_email" }

// MaxAttempts: 5 tries over ~2.5 minutes (10s, 20s, 40s, 80s between them).
func (SendEmailArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 5} }

// Worker delivers queued emails.
type Worker struct {
	river.WorkerDefaults[SendEmailArgs]
	sender  Sender
	metrics *metrics.Metrics
	logger  *slog.Logger
}

func NewWorker(sender Sender, m *metrics.Metrics, logger *slog.Logger) *Worker {
	return &Worker{sender: sender, metrics: m, logger: logger}
}

func (w *Worker) Work(ctx context.Context, job *river.Job[SendEmailArgs]) error {
	if err := w.sender.Send(ctx, job.Args.Message); err != nil {
		if job.Attempt >= job.MaxAttempts {
			w.metrics.MailDelivery("failed")
			w.logger.ErrorContext(ctx, "email failed after every retry", "subject", job.Args.Subject, "attempts", job.Attempt, "error", err)
		} else {
			w.logger.WarnContext(ctx, "email failed, will retry", "subject", job.Args.Subject, "attempt", job.Attempt, "error", err)
		}
		return err
	}
	w.metrics.MailDelivery("sent")
	return nil
}

func (w *Worker) NextRetry(job *river.Job[SendEmailArgs]) time.Time {
	return time.Now().Add(10 * time.Second << (job.Attempt - 1))
}

func (w *Worker) Timeout(*river.Job[SendEmailArgs]) time.Duration { return time.Minute }

// Queue enqueues emails.
type Queue struct {
	client *river.Client[pgx.Tx]
}

func NewQueue(client *river.Client[pgx.Tx]) *Queue { return &Queue{client: client} }

// EnqueueTx queues msg inside tx: it is sent only if tx commits.
func (q *Queue) EnqueueTx(ctx context.Context, tx pgx.Tx, msg Message) error {
	if _, err := q.client.InsertTx(ctx, tx, SendEmailArgs{Message: msg}, nil); err != nil {
		return fmt.Errorf("enqueue email: %w", err)
	}
	return nil
}
