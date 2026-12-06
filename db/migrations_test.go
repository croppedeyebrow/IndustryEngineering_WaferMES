// 파일: db/migrations_test.go
// 목적: 마이그레이션이 up → down → up 으로 되돌아가는지, 감사 기록이 추가 전용인지 실제 PostgreSQL 로 확인한다.
// 기능:
//   - TestMigrations_UpDownUp: 빈 DB에 up → down → up, 테이블 생성·삭제 확인
//   - TestUsers_RejectsUnknownRole: 역할 이름 오타·빈 역할 거부 (검사 제약)
//   - TestSessions_RequireExistingUser: 세션의 외래 키
//   - TestAuditEntry_UpdateDeleteForbidden: audit_entry UPDATE·DELETE 거부 (forbid_mutation 트리거)
//   - TestEventOutbox_InsertDefaults: event_outbox 기본값(created_at 채움, published_at NULL)
// 연관:
//   - db/migrations.go — 검사 대상 (embed·Up·Down·Version)
//   - db/migrations/0001_platform.up.sql — 적용되는 스키마 (감사 기록·outbox)
//   - db/migrations/0001_platform.down.sql — 되돌리기
//   - db/migrations/0002_auth.up.sql — 적용되는 스키마 (사용자·세션·서비스 토큰)
//   - db/migrations/0002_auth.down.sql — 되돌리기
//   - db/migrations/0003_masterdata.up.sql — 적용되는 스키마 (기준정보·장비)
//   - db/migrations/0003_masterdata.down.sql — 되돌리기
//   - db/masterdata_test.go — 0003 의 제약·트리거 시험
//   - internal/platform/testkit/db.go — NewDB·NewEmptyDB 로 시험용 데이터베이스 준비
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-SEC-02, FR-MD-01

package db_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	dbmigrations "github.com/croppedeyebrow/IndustryEngineering_WaferMES/db"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/testkit"
)

// migrationCount 는 지금까지 만든 마이그레이션 수다 (Version 이 돌려주는 번호).
// 마이그레이션을 추가하면 이 값을 함께 올린다 — 올리는 것을 잊으면 이 시험이 알려준다.
const migrationCount = uint(3)

// 모든 마이그레이션이 만드는 표. down 뒤에는 하나도 남지 않아야 한다.
var migratedTables = []string{
	"audit_entry",   // 0001_platform
	"event_outbox",  // 0001_platform
	"users",         // 0002_auth
	"sessions",      // 0002_auth
	"service_token", // 0002_auth

	"product_revision",     // 0003_masterdata
	"recipe_revision",      // 0003_masterdata
	"route_revision",       // 0003_masterdata
	"route_step",           // 0003_masterdata
	"route_transition",     // 0003_masterdata
	"spec_limit",           // 0003_masterdata
	"sampling_plan",        // 0003_masterdata
	"q_time_rule",          // 0003_masterdata
	"equipment",            // 0003_masterdata
	"equipment_capability", // 0003_masterdata
}

// TestMigrations_UpDownUp 는 마이그레이션이 적용·되돌리기·재적용되는지 증명한다.
// 대상: db/migrations.go, db/migrations/*.{up,down}.sql.
func TestMigrations_UpDownUp(t *testing.T) {
	url := testkit.NewEmptyDB(t)

	require.NoError(t, dbmigrations.Up(url), "첫 up")
	for _, table := range migratedTables {
		require.True(t, tableExists(t, url, table), "up 뒤 %s 존재", table)
	}

	version, dirty, err := dbmigrations.Version(url)
	require.NoError(t, err)
	require.False(t, dirty, "dirty 상태가 아니어야 한다")
	require.Equal(t, migrationCount, version)

	require.NoError(t, dbmigrations.Down(url), "down")
	for _, table := range migratedTables {
		require.False(t, tableExists(t, url, table), "down 뒤 %s 없음", table)
	}

	require.NoError(t, dbmigrations.Up(url), "두 번째 up")
	for _, table := range migratedTables {
		require.True(t, tableExists(t, url, table), "재적용 뒤 %s 존재", table)
	}
}

// TestUsers_RejectsUnknownRole 는 역할 이름 오타가 DB 에서 막히는지 본다.
// 응용 코드에만 목록을 두면 오타가 그대로 저장돼 권한 검사가 조용히 빗나간다.
func TestUsers_RejectsUnknownRole(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()

	_, err := pool.Exec(ctx, `
		INSERT INTO users (id, display_name, password_hash, roles)
		VALUES ('op01', '작업자1', 'x', ARRAY['OPERATOR']::text[])`)
	require.NoError(t, err, "목록에 있는 역할은 허용된다")

	_, err = pool.Exec(ctx, `
		INSERT INTO users (id, display_name, password_hash, roles)
		VALUES ('op02', '작업자2', 'x', ARRAY['OPERATER']::text[])`)
	require.Error(t, err, "오타 난 역할은 검사 제약이 막아야 한다")

	_, err = pool.Exec(ctx, `
		INSERT INTO users (id, display_name, password_hash, roles)
		VALUES ('op03', '작업자3', 'x', ARRAY[]::text[])`)
	require.Error(t, err, "역할이 없는 사용자는 만들 수 없다")
}

// TestSessions_RequireExistingUser 는 세션이 없는 사용자를 가리킬 수 없는지 본다.
func TestSessions_RequireExistingUser(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()

	_, err := pool.Exec(ctx, `
		INSERT INTO sessions (token_hash, user_id, expires_at)
		VALUES (decode('00', 'hex'), '없는사람', now())`)
	require.Error(t, err, "외래 키가 막아야 한다")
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
