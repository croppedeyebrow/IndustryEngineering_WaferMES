// 파일: internal/platform/db/errors_test.go
// 목적: PostgreSQL 오류를 업무 오류로 바꾸는 매핑이 제약 이름까지 구분하는지 확인한다.
// 기능:
//   - TestIsUniqueViolation_MatchesConstraintName: 23505 를 제약 이름으로 구분
//   - TestMapError_PassesThroughOrdinaryErrors: 평범한 오류는 그대로 둔다
// 연관:
//   - internal/platform/db/errors.go — 검사 대상 (IsUniqueViolation, MapError)
//   - internal/platform/apperr/apperr.go — 매핑 결과 타입
//   - internal/platform/testkit/db.go — 시험 데이터베이스
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	platformdb "github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/db"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/testkit"
)

// TestIsUniqueViolation_MatchesConstraintName 은 고유 제약 위반을 제약 이름으로 가려내는지 본다.
func TestIsUniqueViolation_MatchesConstraintName(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()

	_, err := pool.Exec(ctx, `
		CREATE TABLE tmp_uniq (
			k text CONSTRAINT tmp_uniq_k_key UNIQUE
		)`)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `INSERT INTO tmp_uniq (k) VALUES ('a')`)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `INSERT INTO tmp_uniq (k) VALUES ('a')`)
	require.Error(t, err)
	require.True(t, platformdb.IsUniqueViolation(err, "tmp_uniq_k_key"), "제약 이름이 맞으면 true")
	require.False(t, platformdb.IsUniqueViolation(err, "다른_제약"), "제약 이름이 다르면 false")
}

// TestMapError_PassesThroughOrdinaryErrors 는 잠금·고유 오류가 아닌 오류를 그대로 두는지 본다.
func TestMapError_PassesThroughOrdinaryErrors(t *testing.T) {
	plain := errors.New("그냥 오류")
	require.ErrorIs(t, platformdb.MapError(plain), plain)
	require.NoError(t, platformdb.MapError(nil))
}
