package auth

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"react-golang/internal/audit"
	"react-golang/internal/platform/database"
	"react-golang/internal/platform/httpx"
	"react-golang/internal/platform/mail"
)

const (
	tokenPasswordReset     = "PASSWORD_RESET"
	tokenEmailVerification = "EMAIL_VERIFICATION" //nolint:gosec // a token type name, not a credential
)

var errInvalidLink = httpx.BadRequest("Link tidak valid atau sudah kedaluwarsa. Silakan minta link baru.")

// RequestPasswordReset always succeeds the same way; an email is queued only
// for a live account, so the answer never reveals whether one exists.
func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	var id, address, name string
	err := s.pool.QueryRow(ctx,
		`SELECT id, email, name FROM users WHERE email = $1 AND deleted_at IS NULL`, NormalizeEmail(email),
	).Scan(&id, &address, &name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("load user: %w", err)
	}
	return database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		token, err := s.issueToken(ctx, tx, id, tokenPasswordReset, passwordResetTTL)
		if err != nil {
			return err
		}
		return s.mail.EnqueueTx(ctx, tx, mail.Message{
			To:      address,
			Subject: "Reset password akun Anda",
			Text: strings.Join([]string{
				"Halo " + name + ",",
				"",
				"Buka link berikut untuk membuat password baru (berlaku 30 menit):",
				s.link("/reset-password", token),
				"",
				"Abaikan email ini jika Anda tidak memintanya; password Anda tidak berubah.",
			}, "\n"),
		})
	})
}

// ResetPassword sets the new password, unlocks the account and signs out
// every session: whoever had the old password (or a stolen refresh token) is
// cut off. Opening the emailed link also proves the address, so it verifies it.
func (s *Service) ResetPassword(ctx context.Context, token, password string) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	now := s.now()
	return database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		userID, err := consumeToken(ctx, tx, token, tokenPasswordReset, now)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE users SET password_hash = $2, failed_login_count = 0, locked_until = NULL,
			  email_verified_at = COALESCE(email_verified_at, $3)
			WHERE id = $1`, userID, hash, now); err != nil {
			return fmt.Errorf("update password: %w", err)
		}
		if err := RevokeAllForUser(ctx, tx, userID, now); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: audit.PasswordReset, ActorID: userID, TargetID: userID})
	})
}

// SendVerificationEmail queues a new verification link for a live, unverified user.
func (s *Service) SendVerificationEmail(ctx context.Context, userID string) error {
	var (
		address, name string
		verifiedAt    *time.Time
	)
	err := s.pool.QueryRow(ctx,
		`SELECT email, name, email_verified_at FROM users WHERE id = $1 AND deleted_at IS NULL`, userID,
	).Scan(&address, &name, &verifiedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.NotFound("Profil pengguna tidak ditemukan")
	}
	if err != nil {
		return fmt.Errorf("load user: %w", err)
	}
	if verifiedAt != nil {
		return httpx.BadRequest("Email sudah terverifikasi")
	}
	return database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		return s.queueVerification(ctx, tx, userID, address, name)
	})
}

// VerifyEmail redeems a verification token.
func (s *Service) VerifyEmail(ctx context.Context, token string) error {
	now := s.now()
	return database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		userID, err := consumeToken(ctx, tx, token, tokenEmailVerification, now)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx,
			`UPDATE users SET email_verified_at = $2 WHERE id = $1 AND email_verified_at IS NULL`, userID, now)
		if err != nil {
			return fmt.Errorf("verify email: %w", err)
		}
		return nil
	})
}

func (s *Service) queueVerification(ctx context.Context, tx pgx.Tx, userID, address, name string) error {
	token, err := s.issueToken(ctx, tx, userID, tokenEmailVerification, emailVerificationTTL)
	if err != nil {
		return err
	}
	return s.mail.EnqueueTx(ctx, tx, mail.Message{
		To:      address,
		Subject: "Verifikasi email Anda",
		Text: strings.Join([]string{
			"Halo " + name + ",",
			"",
			"Buka link berikut untuk memverifikasi email Anda (berlaku 24 jam):",
			s.link("/verify-email", token),
		}, "\n"),
	})
}

// issueToken stores a new single-use token; older unused ones of the same
// type are retired, so only the latest link works.
func (s *Service) issueToken(ctx context.Context, tx pgx.Tx, userID, kind string, ttl time.Duration) (string, error) {
	now := s.now()
	if _, err := tx.Exec(ctx,
		`UPDATE user_tokens SET used_at = $3 WHERE user_id = $1 AND type = $2 AND used_at IS NULL`,
		userID, kind, now); err != nil {
		return "", fmt.Errorf("retire old tokens: %w", err)
	}
	token := GenerateOpaqueToken()
	if _, err := tx.Exec(ctx,
		`INSERT INTO user_tokens (user_id, type, token_hash, expires_at) VALUES ($1, $2, $3, $4)`,
		userID, kind, HashToken(token), now.Add(ttl)); err != nil {
		return "", fmt.Errorf("insert token: %w", err)
	}
	return token, nil
}

// consumeToken marks the token used in one conditional UPDATE, so two
// concurrent requests with the same link cannot both succeed. Tokens of
// deleted accounts cannot be redeemed.
func consumeToken(ctx context.Context, tx pgx.Tx, token, kind string, now time.Time) (string, error) {
	var userID string
	err := tx.QueryRow(ctx, `
		UPDATE user_tokens t SET used_at = $3
		FROM users u
		WHERE t.token_hash = $1 AND t.type = $2 AND t.used_at IS NULL AND t.expires_at > $3
		  AND u.id = t.user_id AND u.deleted_at IS NULL
		RETURNING t.user_id`, HashToken(token), kind, now,
	).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errInvalidLink
	}
	if err != nil {
		return "", fmt.Errorf("consume token: %w", err)
	}
	return userID, nil
}

func (s *Service) link(path, token string) string {
	return s.appURL + path + "?token=" + url.QueryEscape(token)
}
