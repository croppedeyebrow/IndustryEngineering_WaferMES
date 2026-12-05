// 파일: internal/platform/db/tx_test.go
// 목적: InTx 의 네 가지 종료 경로와 잠금 대기 3초 초과 매핑을 실제 PostgreSQL 로 증명한다.
// 기능:
//   - TestInTx_CommitsOnNil: fn 이 nil 이면 커밋
//   - TestInTx_RollsBackOnError: fn 이 오류면 롤백하고 그 오류를 돌려준다
//   - TestInTx_CommitWithKeepsWriteAndReturnsError: CommitWith 는 커밋하고 오류를 돌려준다
//   - TestInTx_PanicRollsBackAndRepanics: 패닉은 롤백 후 다시 패닉
//   - TestInTx_LockTimeoutBecomesLockTimeoutError: 3초 잠금 대기 → 503 LOCK_TIMEOUT
// 연관:
//   - internal/platform/db/tx.go — 검사 대상 (InTx, CommitWith)
//   - internal/platform/db/errors.go — 잠금 오류를 apperr 로 바꾸는 매핑
//   - internal/platform/apperr/apperr.go — 기대하는 오류 모양
//   - internal/platform/testkit/db.go — 시험 데이터베이스
//   - db/migrations/0001_platform.up.sql — 쓰기 대상 테이블(event_outbox)
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package db_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
	platformdb "github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/db"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/testkit"
)

var errBusiness = errors.New("업무 규칙 위반")

// TestInTx_CommitsOnNil 은 fn 이 nil 을 돌려주면 쓰기가 남는지 본다.
func TestInTx_CommitsOnNil(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()

	err := platformdb.InTx(ctx, pool, func(ctx context.Context, tx pgx.Tx) error {
		return insertOutbox(ctx, tx, "commit-on-nil")
	})
	require.NoError(t, err)
	require.Equal(t, 1, countOutbox(t, pool, "commit-on-nil"))
}

// TestInTx_RollsBackOnError 는 fn 이 오류를 돌려주면 쓰기가 사라지는지 본다.
func TestInTx_RollsBackOnError(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()

	err := platformdb.InTx(ctx, pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := insertOutbox(ctx, tx, "rollback"); err != nil {
			return err
		}
		return errBusiness
	})
	require.ErrorIs(t, err, errBusiness, "fn 의 오류가 그대로 올라온다")
	require.Equal(t, 0, countOutbox(t, pool, "rollback"), "롤백되어 행이 없다")
}

// TestInTx_CommitWithKeepsWriteAndReturnsError 는 CommitWith 가 커밋과 오류 반환을 함께 하는지 본다.
// 멱등키의 "처리 중" 기록처럼, 업무는 거절하면서 흔적은 남겨야 하는 경우에 쓴다.
func TestInTx_CommitWithKeepsWriteAndReturnsError(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()

	err := platformdb.InTx(ctx, pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := insertOutbox(ctx, tx, "commit-with"); err != nil {
			return err
		}
		return platformdb.CommitWith(errBusiness)
	})
	require.ErrorIs(t, err, errBusiness, "업무 오류가 돌아온다")
	require.Equal(t, 1, countOutbox(t, pool, "commit-with"), "쓰기는 커밋되어 남는다")
}

// TestInTx_PanicRollsBackAndRepanics 는 패닉이 롤백 후 다시 던져지는지 본다.
func TestInTx_PanicRollsBackAndRepanics(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()

	require.Panics(t, func() {
		_ = platformdb.InTx(ctx, pool, func(ctx context.Context, tx pgx.Tx) error {
			if err := insertOutbox(ctx, tx, "panic"); err != nil {
				return err
			}
			panic("일부러 터뜨린다")
		})
	})
	require.Equal(t, 0, countOutbox(t, pool, "panic"), "패닉이면 롤백된다")
}

// TestInTx_LockTimeoutBecomesLockTimeoutError 는 lock_timeout 3초 초과가 503 LOCK_TIMEOUT 으로 바뀌는지 본다.
// 00-공통규칙 3장: 트랜잭션마다 SET LOCAL lock_timeout = '3s'.
func TestInTx_LockTimeoutBecomesLockTimeoutError(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()

	var id int64
	require.NoError(t, pool.QueryRow(ctx, `
		INSERT INTO event_outbox (event_type, aggregate_id, payload)
		VALUES ('lock.test', 'lock', '{}') RETURNING id`).Scan(&id))

	// 다른 트랜잭션이 같은 행을 잠근 채로 붙잡아 둔다.
	holder, err := pool.Begin(ctx)
	require.NoError(t, err)
	defer func() { _ = holder.Rollback(ctx) }()
	_, err = holder.Exec(ctx, `SELECT id FROM event_outbox WHERE id = $1 FOR UPDATE`, id)
	require.NoError(t, err)

	started := time.Now()
	err = platformdb.InTx(ctx, pool, func(ctx context.Context, tx pgx.Tx) error {
		_, execErr := tx.Exec(ctx, `SELECT id FROM event_outbox WHERE id = $1 FOR UPDATE`, id)
		return execErr
	})
	elapsed := time.Since(started)

	require.Error(t, err)
	var appErr *apperr.Error
	require.ErrorAs(t, err, &appErr, "apperr.Error 로 매핑되어야 한다")
	require.Equal(t, 503, appErr.Status)
	require.Equal(t, apperr.CodeLockTimeout, appErr.Code)
	require.GreaterOrEqual(t, elapsed, 2500*time.Millisecond, "약 3초 기다린 뒤 포기한다")
	require.Less(t, elapsed, 10*time.Second, "무한정 기다리지 않는다")
}

// insertOutbox 는 시험용 outbox 행 하나를 넣는다.
func insertOutbox(ctx context.Context, tx pgx.Tx, aggregateID string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO event_outbox (event_type, aggregate_id, payload)
		VALUES ('test.event', $1, '{}')`, aggregateID)
	return err
}

// countOutbox 는 aggregate_id 로 outbox 행 수를 센다.
func countOutbox(t *testing.T, pool *pgxpool.Pool, aggregateID string) int {
	t.Helper()
	var n int
	require.NoError(t, pool.QueryRow(context.Background(),
		`SELECT count(*) FROM event_outbox WHERE aggregate_id = $1`, aggregateID).Scan(&n))
	return n
}
