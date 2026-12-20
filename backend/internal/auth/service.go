package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"react-golang/internal/platform/database"
	"react-golang/internal/platform/httpx"
	"react-golang/internal/platform/mail"
	"react-golang/internal/platform/metrics"
)

// BcryptCost is ~250 ms per hash on a modern CPU. Tests lower it.
var BcryptCost = 12

const (
	// Failed logins in a row before the account is locked.
	maxFailedLogins = 5
	// Short on purpose: an attacker can trigger it, so it must not become a DoS.
	lockDuration = 15 * time.Minute

	passwordResetTTL     = 30 * time.Minute
	emailVerificationTTL = 24 * time.Hour
)

var errInvalidCredentials = httpx.Unauthorized("Email atau password tidak valid")

// UserProfileResponse is the caller's own profile.
type UserProfileResponse struct {
	ID              string     `json:"id" format:"uuid"`
	Email           string     `json:"email" example:"editor@example.com"`
	Name            string     `json:"name" example:"Jane Editor"`
	Role            string     `json:"role" enum:"USER,ADMIN"`
	EmailVerifiedAt *time.Time `json:"emailVerifiedAt" nullable:"true" doc:"null until the user opens the verification email link"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

// AuthSuccessResponse starts or renews a session.
type AuthSuccessResponse struct {
	AccessToken string              `json:"accessToken" doc:"Short-lived JWT. Keep it in memory only; the refresh token is set as an httpOnly cookie."`
	ExpiresIn   int                 `json:"expiresIn" example:"900" doc:"Access token lifetime in seconds."`
	User        UserProfileResponse `json:"user"`
}

// ProfileColumns selects a UserProfileResponse (scan with ScanProfile).
const ProfileColumns = `id, email, name, role, email_verified_at, created_at, updated_at`

// ScanProfile scans the ProfileColumns, followed by any extra destinations.
func ScanProfile(row pgx.Row, p *UserProfileResponse, extra ...any) error {
	return row.Scan(append([]any{&p.ID, &p.Email, &p.Name, &p.Role, &p.EmailVerifiedAt, &p.CreatedAt, &p.UpdatedAt}, extra...)...)
}

// Service holds the account rules: registration, login with lockout,
// password reset and email verification.
type Service struct {
	pool    *pgxpool.Pool
	jwt     *JWT
	mail    *mail.Queue
	metrics *metrics.Metrics
	logger  *slog.Logger
	appURL  string
	now     func() time.Time

	// Compared against when the email is unknown, so login takes the same
	// time whether or not the account exists (no user enumeration by timing).
	dummyHash []byte
}

func NewService(pool *pgxpool.Pool, jwt *JWT, queue *mail.Queue, m *metrics.Metrics, logger *slog.Logger, appURL string) (*Service, error) {
	dummy, err := bcrypt.GenerateFromPassword([]byte("timing-safe-dummy-password"), BcryptCost)
	if err != nil {
		return nil, err
	}
	return &Service{pool: pool, jwt: jwt, mail: queue, metrics: m, logger: logger, appURL: appURL, now: time.Now, dummyHash: dummy}, nil
}

// NormalizeEmail is applied before every lookup and insert.
func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// HashPassword hashes with bcrypt. Inputs are limited to 72 bytes by validation.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), BcryptCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// Register creates the account and queues the verification email in the
// same transaction. The email stays reserved by a soft-deleted account.
func (s *Service) Register(ctx context.Context, email, password, name string) (UserProfileResponse, error) {
	email = NormalizeEmail(email)
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE email = $1)`, email).Scan(&exists); err != nil {
		return UserProfileResponse{}, fmt.Errorf("check email: %w", err)
	}
	if exists {
		return UserProfileResponse{}, httpx.Conflict("Email sudah terdaftar pada sistem")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return UserProfileResponse{}, err
	}

	var profile UserProfileResponse
	err = database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx,
			`INSERT INTO users (email, password_hash, name) VALUES ($1, $2, $3) RETURNING `+ProfileColumns,
			email, hash, strings.TrimSpace(name))
		if err := ScanProfile(row, &profile); err != nil {
			// A concurrent registration with the same email hits the unique index.
			if database.IsUniqueViolation(err) {
				return httpx.Conflict("Email sudah terdaftar pada sistem")
			}
			return fmt.Errorf("insert user: %w", err)
		}
		return s.queueVerification(ctx, tx, profile.ID, profile.Email, profile.Name)
	})
	return profile, err
}

// Login answers the same way, in about the same time, for an unknown email, a
// wrong password and a locked account, so none of them reveals that the
// account exists. A password reset unlocks the account.
func (s *Service) Login(ctx context.Context, email, password string) (UserProfileResponse, error) {
	now := s.now()
	var (
		profile     UserProfileResponse
		hash        string
		failed      int
		lockedUntil *time.Time
	)
	row := s.pool.QueryRow(ctx,
		`SELECT `+ProfileColumns+`, password_hash, failed_login_count, locked_until
		 FROM users WHERE email = $1 AND deleted_at IS NULL`, NormalizeEmail(email))
	err := ScanProfile(row, &profile, &hash, &failed, &lockedUntil)
	found := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return UserProfileResponse{}, fmt.Errorf("load user: %w", err)
	}
	locked := found && lockedUntil != nil && lockedUntil.After(now)

	compareWith := s.dummyHash
	if found && !locked {
		compareWith = []byte(hash)
	}
	passwordOK := bcrypt.CompareHashAndPassword(compareWith, []byte(password)) == nil

	if !found || locked || !passwordOK {
		if found && !locked {
			if err := s.registerFailedLogin(ctx, profile.ID, now); err != nil {
				return UserProfileResponse{}, err
			}
		}
		s.metrics.AuthEvent(metrics.LoginFailure)
		return UserProfileResponse{}, errInvalidCredentials
	}

	if failed > 0 || lockedUntil != nil {
		if _, err := s.pool.Exec(ctx,
			`UPDATE users SET failed_login_count = 0, locked_until = NULL WHERE id = $1`, profile.ID); err != nil {
			return UserProfileResponse{}, fmt.Errorf("reset failed logins: %w", err)
		}
	}
	s.metrics.AuthEvent(metrics.LoginSuccess)
	return profile, nil
}

// registerFailedLogin counts and locks in one statement, so parallel guesses
// cannot slip past the threshold.
func (s *Service) registerFailedLogin(ctx context.Context, userID string, now time.Time) error {
	var lockedNow bool
	err := s.pool.QueryRow(ctx, `
		UPDATE users SET
		  failed_login_count = CASE WHEN failed_login_count + 1 >= $2 THEN 0 ELSE failed_login_count + 1 END,
		  locked_until       = CASE WHEN failed_login_count + 1 >= $2 THEN $3 ELSE locked_until END
		WHERE id = $1
		RETURNING failed_login_count = 0`, userID, maxFailedLogins, now.Add(lockDuration),
	).Scan(&lockedNow)
	if err != nil {
		return fmt.Errorf("count failed login: %w", err)
	}
	if lockedNow {
		s.metrics.AuthEvent(metrics.AccountLocked)
		s.logger.WarnContext(ctx, "account locked after repeated failed logins", "userId", userID)
	}
	return nil
}

// Profile returns a live user's profile.
func (s *Service) Profile(ctx context.Context, userID string) (UserProfileResponse, error) {
	var p UserProfileResponse
	err := ScanProfile(s.pool.QueryRow(ctx,
		`SELECT `+ProfileColumns+` FROM users WHERE id = $1 AND deleted_at IS NULL`, userID), &p)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, httpx.NotFound("Profil pengguna tidak ditemukan")
	}
	if err != nil {
		return p, fmt.Errorf("load profile: %w", err)
	}
	return p, nil
}

// AuthResponse wraps a profile with a fresh access token.
func (s *Service) AuthResponse(p UserProfileResponse) (AuthSuccessResponse, error) {
	token, err := s.jwt.Issue(User{ID: p.ID, Email: p.Email, Role: p.Role}, s.now())
	if err != nil {
		return AuthSuccessResponse{}, err
	}
	return AuthSuccessResponse{AccessToken: token, ExpiresIn: int(s.jwt.TTL().Seconds()), User: p}, nil
}
