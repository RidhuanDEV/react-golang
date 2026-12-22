package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"react-golang/internal/platform/database"
	"react-golang/internal/platform/httpx"
	"react-golang/internal/platform/metrics"
)

const (
	// Two tabs refreshing at the same moment is normal, not an attack.
	reuseGrace         = 10 * time.Second
	maxUserAgentLength = 255
)

var (
	errSessionInvalid = httpx.Unauthorized("Sesi tidak valid, silakan login kembali")
	errSessionExpired = httpx.Unauthorized("Sesi sudah berakhir, silakan login kembali")
)

// Sessions are opaque refresh tokens with rotation and reuse detection
// (OAuth 2.0 Security BCP):
//   - each refresh revokes the presented token and issues a new one in the same family;
//   - presenting an already rotated token outside the grace window revokes the
//     whole family, so a stolen token stops working for thief and victim alike;
//   - only SHA-256 hashes are stored, so a database leak does not leak sessions.
type Sessions struct {
	pool    *pgxpool.Pool
	ttl     time.Duration
	metrics *metrics.Metrics
	logger  *slog.Logger
	now     func() time.Time
}

func NewSessions(pool *pgxpool.Pool, ttl time.Duration, m *metrics.Metrics, logger *slog.Logger) *Sessions {
	return &Sessions{pool: pool, ttl: ttl, metrics: m, logger: logger, now: time.Now}
}

// IssuedToken is a refresh token for the cookie.
type IssuedToken struct {
	Token     string
	ExpiresAt time.Time
}

// Issue starts a new session family (login, register).
func (s *Sessions) Issue(ctx context.Context, userID string) (IssuedToken, error) {
	issued, _, err := s.insert(ctx, s.pool, userID, "")
	return issued, err
}

// Rotate exchanges a refresh token for a new one and returns the user id.
func (s *Sessions) Rotate(ctx context.Context, presented string) (IssuedToken, string, error) {
	now := s.now()
	var (
		id, familyID, userID string
		expiresAt            time.Time
		revokedAt, deletedAt *time.Time
	)
	err := s.pool.QueryRow(ctx, `
		SELECT rt.id, rt.family_id, rt.user_id, rt.expires_at, rt.revoked_at, u.deleted_at
		FROM refresh_tokens rt JOIN users u ON u.id = rt.user_id
		WHERE rt.token_hash = $1`, HashToken(presented),
	).Scan(&id, &familyID, &userID, &expiresAt, &revokedAt, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return IssuedToken{}, "", errSessionInvalid
	}
	if err != nil {
		return IssuedToken{}, "", fmt.Errorf("load refresh token: %w", err)
	}

	if revokedAt != nil {
		if now.Sub(*revokedAt) > reuseGrace {
			if err := s.revokeFamily(ctx, familyID, now); err != nil {
				return IssuedToken{}, "", err
			}
			s.metrics.AuthEvent(metrics.RefreshReuseDetected)
			s.logger.WarnContext(ctx, "refresh token reuse detected, session family revoked", "familyId", familyID, "userId", userID)
		}
		return IssuedToken{}, "", errSessionInvalid
	}
	if !expiresAt.After(now) || deletedAt != nil {
		if err := s.revokeFamily(ctx, familyID, now); err != nil {
			return IssuedToken{}, "", err
		}
		return IssuedToken{}, "", errSessionExpired
	}

	var issued IssuedToken
	err = database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		next, nextID, err := s.insert(ctx, tx, userID, familyID)
		if err != nil {
			return err
		}
		// Conditional update = optimistic lock: of two concurrent refreshes with
		// the same token only one wins; the loser's new token rolls back.
		tag, err := tx.Exec(ctx, `
			UPDATE refresh_tokens SET revoked_at = $2, replaced_by_id = $3
			WHERE id = $1 AND revoked_at IS NULL`, id, now, nextID)
		if err != nil {
			return fmt.Errorf("revoke rotated token: %w", err)
		}
		if tag.RowsAffected() != 1 {
			return errSessionInvalid
		}
		issued = next
		return nil
	})
	if err != nil {
		return IssuedToken{}, "", err
	}
	return issued, userID, nil
}

// Revoke ends the session of the presented token (logout). Unknown or already
// revoked tokens are ignored.
func (s *Sessions) Revoke(ctx context.Context, presented string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = $2 WHERE token_hash = $1 AND revoked_at IS NULL`,
		HashToken(presented), s.now())
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

// RevokeAllForUser ends every session of a user (account deleted, password reset).
func RevokeAllForUser(ctx context.Context, db database.DBTX, userID string, now time.Time) error {
	if _, err := db.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = $2 WHERE user_id = $1 AND revoked_at IS NULL`, userID, now,
	); err != nil {
		return fmt.Errorf("revoke sessions: %w", err)
	}
	return nil
}

func (s *Sessions) revokeFamily(ctx context.Context, familyID string, at time.Time) error {
	if _, err := s.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = $2 WHERE family_id = $1 AND revoked_at IS NULL`, familyID, at,
	); err != nil {
		return fmt.Errorf("revoke session family: %w", err)
	}
	return nil
}

// insert stores a new token; an empty familyID starts a new family.
func (s *Sessions) insert(ctx context.Context, db database.DBTX, userID, familyID string) (IssuedToken, string, error) {
	client := httpx.ClientFrom(ctx)
	userAgent := client.UserAgent
	if len(userAgent) > maxUserAgentLength {
		// Cutting at a byte offset can split a multi-byte character.
		userAgent = strings.ToValidUTF8(userAgent[:maxUserAgentLength], "")
	}
	token := GenerateOpaqueToken()
	expiresAt := s.now().Add(s.ttl)
	var id string
	err := db.QueryRow(ctx, `
		INSERT INTO refresh_tokens (token_hash, family_id, user_id, expires_at, user_agent, ip)
		VALUES ($1, COALESCE(NULLIF($2, '')::uuid, uuidv7()), $3, $4, NULLIF($5, ''), NULLIF($6, ''))
		RETURNING id`,
		HashToken(token), familyID, userID, expiresAt, userAgent, client.IP,
	).Scan(&id)
	if err != nil {
		return IssuedToken{}, "", fmt.Errorf("insert refresh token: %w", err)
	}
	return IssuedToken{Token: token, ExpiresAt: expiresAt}, id, nil
}

// CookieName is the refresh-token cookie.
const CookieName = "refresh_token"

// Scoped to the auth routes: the cookie is never sent with other API calls.
const cookiePath = "/api/auth"

// CookieConfig holds the refresh cookie flags.
type CookieConfig struct {
	Secure   bool
	SameSite http.SameSite
}

// Set returns the Set-Cookie value of the refresh cookie. httpOnly: not readable from JavaScript, so
// XSS cannot steal it.
func (c CookieConfig) Set(token string, expiresAt time.Time) string {
	//nolint:gosec // Secure comes from COOKIE_SECURE (true by default in production; browsers drop Secure cookies on plain-http localhost)
	return (&http.Cookie{
		Name: CookieName, Value: token, Path: cookiePath,
		Expires: expiresAt, MaxAge: int(time.Until(expiresAt).Seconds()),
		HttpOnly: true, Secure: c.Secure, SameSite: c.SameSite,
	}).String()
}

// Clear returns a Set-Cookie value that deletes the refresh cookie.
func (c CookieConfig) Clear() string {
	//nolint:gosec // Secure comes from COOKIE_SECURE (true by default in production; browsers drop Secure cookies on plain-http localhost)
	return (&http.Cookie{
		Name: CookieName, Value: "", Path: cookiePath, MaxAge: -1,
		HttpOnly: true, Secure: c.Secure, SameSite: c.SameSite,
	}).String()
}
