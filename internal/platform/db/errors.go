// 파일: internal/platform/db/errors.go
// 목적: PostgreSQL 오류 코드를 업무 오류(apperr)로 바꿔, 상위 계층이 SQLSTATE 를 몰라도 되게 한다.
// 기능:
//   - MapError: 55P03·40P01·40001 → 503 LOCK_TIMEOUT, 나머지는 그대로
//   - IsUniqueViolation: 23505 를 제약 이름으로 구분
// 연관:
//   - internal/platform/db/doc.go — 패키지 문서 주석
//   - internal/platform/db/tx.go — InTx 가 이 매핑을 거쳐 오류를 올린다
//   - internal/platform/apperr/apperr.go — 매핑 결과 타입
//   - internal/platform/db/errors_test.go — 제약 이름 구분 시험
//   - internal/platform/db/tx_test.go — 잠금 대기 초과 매핑 시험
//   - docs/ai-tasks/00-공통규칙.md — 3장 사유 코드 표 (LOCK_TIMEOUT 503)
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package db

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
)

// PostgreSQL SQLSTATE 중 "지금은 못 한다, 다시 시도해도 된다"로 볼 것들.
const (
	sqlStateLockNotAvailable     = "55P03" // lock_timeout 초과
	sqlStateDeadlockDetected     = "40P01"
	sqlStateSerializationFailure = "40001"
	sqlStateUniqueViolation      = "23505"
)

// MapError 는 PostgreSQL 오류를 업무 오류로 바꾼다.
// 호출: InTx, Ping, 그리고 직접 쿼리를 돌리는 저장소 함수.
// 잠금 대기 초과·교착·직렬화 실패는 503 LOCK_TIMEOUT 으로 묶는다 — 화면은 모두 "잠시 뒤 다시"로 처리한다.
// 이미 apperr.Error 인 오류와 nil 은 그대로 돌려준다.
func MapError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := apperr.As(err); ok {
		return err
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case sqlStateLockNotAvailable, sqlStateDeadlockDetected, sqlStateSerializationFailure:
			return apperr.LockTimeout().Wrap(err)
		}
	}
	return err
}

// IsUniqueViolation 은 오류가 그 이름의 고유 제약 위반인지 본다.
// 호출: 중복 삽입을 업무 사유로 바꿔야 하는 서비스 (예: 장비당 활성 run 1개).
// 제약 이름을 함께 받는 이유는, 한 트랜잭션에 제약이 여러 개일 때 어느 것이 터졌는지 구분해야 하기 때문이다.
func IsUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	return pgErr.Code == sqlStateUniqueViolation && pgErr.ConstraintName == constraint
}
