// 파일: db/migrations_test.go
// 목적: 마이그레이션이 up → down → up 으로 되돌아가는지, 감사 기록이 추가 전용인지 실제 PostgreSQL 로 확인한다.
// 기능:
//   - TestMigrations_UpDownUp: 빈 DB에 up → down → up, 테이블 생성·삭제 확인
//   - TestAuditEntry_UpdateDeleteForbidden: audit_entry UPDATE·DELETE 거부 (forbid_mutation 트리거)
//   - TestEventOutbox_InsertDefaults: event_outbox 기본값(created_at 채움, published_at NULL)
// 연관:
//   - db/migrations.go — 검사 대상 (embed·Up·Down·Version)
//   - db/migrations/0001_platform.up.sql — 적용되는 스키마
//   - db/migrations/0001_platform.down.sql — 되돌리기
//   - internal/platform/testkit/db.go — NewDB·NewEmptyDB 로 시험용 데이터베이스 준비
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package db_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	dbmigrations "github.com/croppedeyebrow/IndustryEngineering_WaferMES/db"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/testkit"
)

// TestMigrations_UpDownUp 는 0001_platform 이 적용·되돌리기·재적용되는지 증명한다.
// 대상: db/migrations.go, db/migrations/0001_platform.{up,down}.sql.
func TestMigrations_UpDownUp(t *testing.T) {
	url := testkit.NewEmptyDB(t)

	require.NoError(t, dbmigrations.Up(url), "첫 up")
	require.True(t, tableExists(t, url, "audit_entry"), "up 뒤 audit_entry 존재")
	require.True(t, tableExists(t, url, "event_outbox"), "up 뒤 event_outbox 존재")

	version, dirty, err := dbmigrations.Version(url)
	require.NoError(t, err)
	require.False(t, dirty, "dirty 상태가 아니어야 한다")
	require.Equal(t, uint(1), version)

	require.NoError(t, dbmigrations.Down(url), "down")
	require.False(t, tableExists(t, url, "audit_entry"), "down 뒤 audit_entry 없음")
	require.False(t, tableExists(t, url, "event_outbox"), "down 뒤 event_outbox 없음")

	require.NoError(t, dbmigrations.Up(url), "두 번째 up")
	require.True(t, tableExists(t, url, "audit_entry"), "재적용 뒤 audit_entry 존재")
}

// TestAuditEntry_UpdateDeleteForbidden 은 감사 기록이 추가 전용임을 증명한다 (CLAUDE.md 절대 규칙).
// 대상: db/migrations/0001_platform.up.sql 의 forbid_mutation() 트리거.
func TestAuditEntry_UpdateDeleteForbidden(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()

	var id int64
	err := pool.QueryRow(ctx, `
		INSERT INTO audit_entry (actor, request_id, action, entity_type, entity_id, after)
		VALUES ('tester', 'req-1', 'TEST', 'thing', '1', '{"a":1}')
		RETURNING id`).Scan(&id)
	require.NoError(t, err, "삽입은 허용된다")

	_, err = pool.Exec(ctx, `UPDATE audit_entry SET actor = 'hacker' WHERE id = $1`, id)
	require.Error(t, err, "UPDATE 는 트리거가 막아야 한다")

	_, err = pool.Exec(ctx, `DELETE FROM audit_entry WHERE id = $1`, id)
	require.Error(t, err, "DELETE 는 트리거가 막아야 한다")

	var count int
	require.NoError(t, pool.QueryRow(ctx, `SELECT count(*) FROM audit_entry WHERE id = $1`, id).Scan(&count))
	require.Equal(t, 1, count, "행이 그대로 남아 있어야 한다")
}

// TestEventOutbox_InsertDefaults 는 outbox 행의 기본값을 확인한다.
// 대상: db/migrations/0001_platform.up.sql 의 event_outbox.
func TestEventOutbox_InsertDefaults(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()

	var createdAtIsSet bool
	var publishedAtIsNull bool
	err := pool.QueryRow(ctx, `
		INSERT INTO event_outbox (event_type, aggregate_id, payload)
		VALUES ('lot.changed', 'LOT-1', '{"lot_id":"LOT-1"}')
		RETURNING created_at IS NOT NULL, published_at IS NULL`).Scan(&createdAtIsSet, &publishedAtIsNull)
	require.NoError(t, err)
	require.True(t, createdAtIsSet, "created_at 기본값")
	require.True(t, publishedAtIsNull, "published_at 은 아직 비어 있다 (발행은 V1)")
}

// tableExists 는 주어진 데이터베이스에 그 이름의 테이블이 있는지 본다.
func tableExists(t *testing.T, url, name string) bool {
	t.Helper()
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, url)
	require.NoError(t, err)
	defer pool.Close()

	var exists bool
	err = pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.tables
			WHERE table_schema = 'public' AND table_name = $1
		)`, name).Scan(&exists)
	require.NoError(t, err)
	return exists
}
