package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"eldercare-coordination/internal/repository"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestTransactionRetryStopsDuringBackoff(t *testing.T) {
	pool, _ := openDatabase(t)
	defer pool.Close()
	ctx, cancel := context.WithCancel(context.Background())
	started := time.Now()
	err := repository.NewPostgres(pool).RunWithPolicy(ctx, repository.TransactionPolicy{Timeout: time.Second, RetryAttempts: 3}, func(repository.Repository) error {
		cancel()
		return &pgconn.PgError{Code: "40001"}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error=%v", err)
	}
	if elapsed := time.Since(started); elapsed > 250*time.Millisecond {
		t.Fatalf("cancellation took %s", elapsed)
	}
}
