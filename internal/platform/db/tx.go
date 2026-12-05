// 파일: internal/platform/db/tx.go
// 목적: 트랜잭션 경계를 한 함수로 묶어, 서비스 계층 밖에서 트랜잭션이 열리지 않게 한다.
// 기능:
//   - InTx: lock_timeout 설정 → fn 실행 → 커밋·롤백·재패닉
//   - CommitWith: 커밋은 하고 오류는 돌려주라는 표시
// 연관:
//   - internal/platform/db/doc.go — 패키지 문서 주석
//   - internal/platform/db/db.go — 트랜잭션을 여는 연결 풀
//   - internal/platform/db/errors.go — 올라온 오류를 apperr 로 매핑
//   - internal/platform/db/tx_test.go — 네 가지 종료 경로와 잠금 초과 시험
//   - (예정 W02-02) internal/platform/idempotency/complete.go — CommitWith 를 쓰는 대표 사례
//   - docs/ai-tasks/00-공통규칙.md — 3장 잠금 순서·격리 수준
//   - CLAUDE.md — 트랜잭션은 서비스 계층에서 InTx 로만 연다
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// lockTimeout 은 모든 트랜잭션이 잠금을 기다리는 한도다 (00-공통규칙 3장).
// 이 시간을 넘기면 55P03 이 올라오고 MapError 가 503 LOCK_TIMEOUT 으로 바꾼다.
const lockTimeout = "3s"

// commitWithError 는 "커밋하고 이 오류를 돌려줘"라는 표시다. CommitWith 로만 만든다.
type commitWithError struct{ err error }

func (c commitWithError) Error() string { return c.err.Error() }
func (c commitWithError) Unwrap() error { return c.err }

// CommitWith 는 업무를 거절하면서도 지금까지의 쓰기는 남겨야 할 때 쓴다.
// 호출: 서비스가 InTx 의 fn 안에서 `return db.CommitWith(appErr)` 형태로.
// 대표 사례는 멱등키 기록 — 요청을 거절하더라도 "이 키는 이 응답으로 끝났다"는 사실은 남겨야 한다.
// nil 을 넣으면 nil 을 돌려준다 (평범한 성공과 같다).
func CommitWith(err error) error {
	if err == nil {
		return nil
	}
	return commitWithError{err: err}
}

// InTx 는 트랜잭션 하나를 열어 fn 에 넘기고, 끝나는 방식에 따라 커밋하거나 롤백한다.
// 호출: 서비스 계층만. HTTP 핸들러·저장소 함수에서 부르지 않는다 (CLAUDE.md 절대 규칙).
// 트랜잭션: READ COMMITTED, 시작과 동시에 SET LOCAL lock_timeout = '3s'.
// 종료 방식 네 가지 —
//   - fn 이 nil: 커밋하고 nil
//   - fn 이 오류: 롤백하고 그 오류 (잠금 오류는 503 LOCK_TIMEOUT 으로 매핑)
//   - fn 이 CommitWith(err): 커밋하고 err
//   - fn 이 패닉: 롤백하고 다시 패닉
//
// fn 안에서는 네트워크 호출을 하지 않는다 — 잠금을 쥔 채 외부를 기다리면 전체가 막힌다.
func InTx(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context, tx pgx.Tx) error) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return MapError(fmt.Errorf("트랜잭션을 시작할 수 없다: %w", err))
	}

	committed := false
	defer func() {
		if recovered := recover(); recovered != nil {
			// 롤백은 취소된 context 에서도 돌아야 한다.
			_ = tx.Rollback(context.WithoutCancel(ctx))
			panic(recovered)
		}
		if !committed {
			_ = tx.Rollback(context.WithoutCancel(ctx))
		}
	}()

	if _, err := tx.Exec(ctx, "SET LOCAL lock_timeout = '"+lockTimeout+"'"); err != nil {
		return MapError(fmt.Errorf("lock_timeout 을 설정할 수 없다: %w", err))
	}

	fnErr := fn(ctx, tx)

	var commitWith commitWithError
	wantsCommit := fnErr == nil || errors.As(fnErr, &commitWith)
	if !wantsCommit {
		return MapError(fnErr)
	}

	if err := tx.Commit(ctx); err != nil {
		return MapError(fmt.Errorf("커밋할 수 없다: %w", err))
	}
	committed = true

	if commitWith.err != nil {
		return commitWith.err
	}
	return nil
}
