package auth

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
)

// ExpiredTokenRetention: expired sessions and email tokens are kept this long
// as a recent trail for investigating incidents, then purged.
const ExpiredTokenRetention = 30 * 24 * time.Hour

// CleanupInterval is how often the purge runs (on one instance: the queue's leader).
const CleanupInterval = 6 * time.Hour

// PurgeResult counts deleted rows.
type PurgeResult struct {
	RefreshTokens int64
	UserTokens    int64
}

// PurgeExpired deletes refresh sessions and reset/verification tokens that
// expired more than ExpiredTokenRetention before now. They are dead
// credentials, not business data, so this is the one place rows are hard
// deleted: users, content and the audit log are never touched.
func PurgeExpired(ctx context.Context, pool *pgxpool.Pool, now time.Time) (PurgeResult, error) {
	cutoff := now.Add(-ExpiredTokenRetention)
	var res PurgeResult
	tag, err := pool.Exec(ctx, `DELETE FROM refresh_tokens WHERE expires_at < $1`, cutoff)
	if err != nil {
		return res, fmt.Errorf("purge refresh tokens: %w", err)
	}
	res.RefreshTokens = tag.RowsAffected()
	tag, err = pool.Exec(ctx, `DELETE FROM user_tokens WHERE expires_at < $1`, cutoff)
	if err != nil {
		return res, fmt.Errorf("purge user tokens: %w", err)
	}
	res.UserTokens = tag.RowsAffected()
	return res, nil
}

// CleanupArgs is the periodic purge job. River runs periodic jobs on the
// elected leader only, so replicas never purge at the same time.
type CleanupArgs struct{}

func (CleanupArgs) Kind() string { return "token_cleanup" }

type CleanupWorker struct {
	river.WorkerDefaults[CleanupArgs]
	pool   *pgxpool.Pool
	logger *slog.Logger
}

func NewCleanupWorker(pool *pgxpool.Pool, logger *slog.Logger) *CleanupWorker {
	return &CleanupWorker{pool: pool, logger: logger}
}

func (w *CleanupWorker) Work(ctx context.Context, _ *river.Job[CleanupArgs]) error {
	res, err := PurgeExpired(ctx, w.pool, time.Now())
	if err != nil {
		return err
	}
	w.logger.InfoContext(ctx, "purged expired tokens", "refreshSessions", res.RefreshTokens, "emailTokens", res.UserTokens)
	return nil
}

// CleanupJob schedules the purge. RunOnStart: frequent deploys must not keep
// postponing it.
func CleanupJob() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(CleanupInterval),
		func() (river.JobArgs, *river.InsertOpts) { return CleanupArgs{}, nil },
		&river.PeriodicJobOpts{RunOnStart: true})
}
