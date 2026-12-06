// 파일: db/masterdata_test.go
// 목적: 승인된 기준정보가 바뀌지 않는지, 활성 레시피가 공정당 하나인지 실제 PostgreSQL 로 확인한다.
// 기능:
//   - TestApprovedRecipe_UpdateRejected: TC-MD-001 승인 레시피 수정 거부
//   - TestApprovedRecipe_RetireAllowed: 승인 개정은 RETIRED 로만 바꿀 수 있다
//   - TestActiveRecipe_OnePerProcess: TC-MD-002 공정당 활성 레시피 1개
//   - TestApprovedRoute_ChildrenImmutable: 승인 라우팅의 단계·이동·규격·샘플·Q-time 변경 거부
//   - TestRouteTransition_ShapeConstraints: kind 와 to_step_id·hold_reason 의 짝
//   - TestSamplingPlan_EmptySlotsMeansAll: 빈 배열이 전수를 뜻한다
//   - TestEquipment_StateCheck: E10 6개 상태만 허용
// 연관:
//   - db/migrations/0003_masterdata.up.sql — 검사 대상 (표·제약·불변 트리거)
//   - db/migrations/0003_masterdata.down.sql — 되돌리기
//   - db/migrations_test.go — 마이그레이션 up/down/up 과 표 목록
//   - internal/masterdata/load.go — 이 표를 읽는 쪽
//   - internal/seed/apply.go — 이 표에 넣는 쪽
//   - internal/platform/testkit/db.go — 시험용 데이터베이스
//   - docs/ai-tasks/01-아키텍처.md — 4장 ERD (기준정보)
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-01, FR-MD-02 / TC-MD-001, TC-MD-002

package db_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/testkit"
)

// routeFixture 는 시험이 쓰는 최소 라우팅의 식별자 묶음이다.
type routeFixture struct {
	productRevID int64
	routeRevID   int64
	recipeID     int64
	stepS10      int64
	stepS20      int64
}

// insertRoute 는 승인 전(DRAFT) 최소 라우팅을 넣는다.
// 승인 뒤에는 바꿀 수 없으므로, 불변 트리거를 시험하려면 먼저 DRAFT 로 만들고 나중에 승인한다.
func insertRoute(t *testing.T, pool *pgxpool.Pool) routeFixture {
	t.Helper()
	ctx := context.Background()
	var f routeFixture

	require.NoError(t, pool.QueryRow(ctx, `
		INSERT INTO product_revision (product_code, rev, status, created_by)
		VALUES ('WAFER-TEST', 1, 'DRAFT', 'test') RETURNING id`).Scan(&f.productRevID))

	require.NoError(t, pool.QueryRow(ctx, `
		INSERT INTO recipe_revision (process_code, code, rev, status, params, created_by)
		VALUES ('CLN', 'clean', 1, 'DRAFT', '{}', 'test') RETURNING id`).Scan(&f.recipeID))

	require.NoError(t, pool.QueryRow(ctx, `
		INSERT INTO route_revision (product_rev_id, code, rev, status, rework_limit, created_by)
		VALUES ($1, 'R-TEST', 1, 'DRAFT', 2, 'test') RETURNING id`, f.productRevID).Scan(&f.routeRevID))

	require.NoError(t, pool.QueryRow(ctx, `
		INSERT INTO route_step (route_rev_id, step_code, seq, process_code, name, completion_evidence, recipe_rev_id)
		VALUES ($1, 'S10', 10, 'CLN', '세정', 'SIMULATOR', $2) RETURNING id`,
		f.routeRevID, f.recipeID).Scan(&f.stepS10))

	require.NoError(t, pool.QueryRow(ctx, `
		INSERT INTO route_step (route_rev_id, step_code, seq, process_code, name, completion_evidence)
		VALUES ($1, 'S20', 20, 'OXD', '열산화', 'OPERATOR') RETURNING id`, f.routeRevID).Scan(&f.stepS20))

	_, err := pool.Exec(ctx, `
		INSERT INTO route_transition (route_rev_id, from_step_id, judgement, condition, kind, to_step_id)
		VALUES ($1, $2, 'PASS', 'ALWAYS', 'NORMAL', $3)`, f.routeRevID, f.stepS10, f.stepS20)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `
		INSERT INTO spec_limit (step_id, item, lsl, usl, unit)
		VALUES ($1, 'THK_NM', 95.0, 105.0, 'nm')`, f.stepS20)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `INSERT INTO sampling_plan (step_id, slots) VALUES ($1, '{1,7}')`, f.stepS20)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `
		INSERT INTO q_time_rule (route_rev_id, from_step_id, to_step_id, limit_minutes, warn_ratio, reclean_limit)
		VALUES ($1, $2, $3, 240, 0.8, 1)`, f.routeRevID, f.stepS10, f.stepS20)
	require.NoError(t, err)

	return f
}

// approve 는 개정 상태를 APPROVED 로 올린다.
func approve(t *testing.T, pool *pgxpool.Pool, table string, id int64) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		`UPDATE `+table+` SET status = 'APPROVED', approved_by = 'test' WHERE id = $1`, id)
	require.NoError(t, err, "%s %d 승인", table, id)
}

// TestApprovedRecipe_UpdateRejected 는 TC-MD-001 을 고정한다: 승인된 레시피는 고칠 수 없다.
// 공정 조건이 소리 없이 바뀌면 지난 LOT 이 어떤 조건으로 돌았는지 영원히 알 수 없다.
func TestApprovedRecipe_UpdateRejected(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()
	f := insertRoute(t, pool)

	_, err := pool.Exec(ctx, `UPDATE recipe_revision SET params = '{"x":1}' WHERE id = $1`, f.recipeID)
	require.NoError(t, err, "DRAFT 일 때는 고칠 수 있다")

	approve(t, pool, "recipe_revision", f.recipeID)

	_, err = pool.Exec(ctx, `UPDATE recipe_revision SET params = '{"x":2}' WHERE id = $1`, f.recipeID)
	require.Error(t, err, "승인 뒤 params 변경은 트리거가 막아야 한다")

	_, err = pool.Exec(ctx, `UPDATE recipe_revision SET code = 'other' WHERE id = $1`, f.recipeID)
	require.Error(t, err, "승인 뒤 code 변경도 막아야 한다")

	_, err = pool.Exec(ctx, `DELETE FROM recipe_revision WHERE id = $1`, f.recipeID)
	require.Error(t, err, "승인 뒤 삭제도 막아야 한다")
}

// TestApprovedRecipe_RetireAllowed 는 승인 개정을 폐기할 수는 있는지 본다.
// 새 개정으로 갈아타려면 옛 개정을 RETIRED 로 내려야 하므로, 이 한 가지 변경만 열어 둔다.
func TestApprovedRecipe_RetireAllowed(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()
	f := insertRoute(t, pool)
	approve(t, pool, "recipe_revision", f.recipeID)

	_, err := pool.Exec(ctx, `UPDATE recipe_revision SET status = 'RETIRED' WHERE id = $1`, f.recipeID)
	require.NoError(t, err, "APPROVED → RETIRED 는 허용된다")

	_, err = pool.Exec(ctx, `UPDATE recipe_revision SET status = 'APPROVED' WHERE id = $1`, f.recipeID)
	require.Error(t, err, "RETIRED 를 되살릴 수는 없다")
}

// TestActiveRecipe_OnePerProcess 는 TC-MD-002 를 고정한다: 공정당 승인 레시피는 하나다.
// 둘이면 Track-in 이 어느 레시피로 돌아야 하는지 코드가 임의로 고르게 된다.
func TestActiveRecipe_OnePerProcess(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()
	f := insertRoute(t, pool)
	approve(t, pool, "recipe_revision", f.recipeID)

	_, err := pool.Exec(ctx, `
		INSERT INTO recipe_revision (process_code, code, rev, status, created_by)
		VALUES ('CLN', 'clean', 2, 'DRAFT', 'test')`)
	require.NoError(t, err, "같은 공정의 DRAFT 개정은 여러 개 둘 수 있다")

	_, err = pool.Exec(ctx, `
		INSERT INTO recipe_revision (process_code, code, rev, status, created_by)
		VALUES ('CLN', 'clean', 3, 'APPROVED', 'test')`)
	require.Error(t, err, "같은 공정에 승인 레시피가 둘이면 부분 고유 인덱스가 막아야 한다")

	_, err = pool.Exec(ctx, `UPDATE recipe_revision SET status = 'RETIRED' WHERE id = $1`, f.recipeID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `
		INSERT INTO recipe_revision (process_code, code, rev, status, created_by)
		VALUES ('CLN', 'clean', 4, 'APPROVED', 'test')`)
	require.NoError(t, err, "옛 개정을 폐기하면 새 개정을 승인할 수 있다")
}

// TestApprovedRoute_ChildrenImmutable 은 승인된 라우팅의 자식 행이 모두 잠기는지 본다.
// 라우팅 본체만 막고 단계·이동을 열어 두면, 승인 표시만 남고 내용은 바뀌는 최악의 상태가 된다.
func TestApprovedRoute_ChildrenImmutable(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()
	f := insertRoute(t, pool)
	approve(t, pool, "route_revision", f.routeRevID)

	cases := []struct {
		name string
		sql  string
		args []any
	}{
		{"단계 이름", `UPDATE route_step SET name = '바꿈' WHERE id = $1`, []any{f.stepS10}},
		{"단계 추가", `INSERT INTO route_step (route_rev_id, step_code, seq, process_code, name, completion_evidence)
			VALUES ($1, 'S30', 30, 'THK', '두께', 'OPERATOR')`, []any{f.routeRevID}},
		{"단계 삭제", `DELETE FROM route_step WHERE id = $1`, []any{f.stepS20}},
		{"이동 규칙", `UPDATE route_transition SET kind = 'HOLD' WHERE from_step_id = $1`, []any{f.stepS10}},
		{"규격", `UPDATE spec_limit SET usl = 999 WHERE step_id = $1`, []any{f.stepS20}},
		{"샘플", `UPDATE sampling_plan SET slots = '{1}' WHERE step_id = $1`, []any{f.stepS20}},
		{"Q-time", `UPDATE q_time_rule SET limit_minutes = 1 WHERE route_rev_id = $1`, []any{f.routeRevID}},
		{"라우팅 본체", `UPDATE route_revision SET rework_limit = 9 WHERE id = $1`, []any{f.routeRevID}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := pool.Exec(ctx, c.sql, c.args...)
			require.Error(t, err, "승인 뒤 %s 변경은 막아야 한다", c.name)
		})
	}
}

// TestRouteTransition_ShapeConstraints 는 이동 규칙의 모양 제약을 본다.
// kind 와 대상의 짝이 어긋나면 라우팅 해석이 런타임에 터진다 — 넣는 순간 막는다.
func TestRouteTransition_ShapeConstraints(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()
	f := insertRoute(t, pool)

	_, err := pool.Exec(ctx, `
		INSERT INTO route_transition (route_rev_id, from_step_id, judgement, condition, kind)
		VALUES ($1, $2, 'FAIL', 'ALWAYS', 'NORMAL')`, f.routeRevID, f.stepS10)
	require.Error(t, err, "NORMAL 인데 to_step_id 가 없다")

	_, err = pool.Exec(ctx, `
		INSERT INTO route_transition (route_rev_id, from_step_id, judgement, condition, kind)
		VALUES ($1, $2, 'FAIL', 'ALWAYS', 'HOLD')`, f.routeRevID, f.stepS10)
	require.Error(t, err, "HOLD 인데 hold_reason 이 없다")

	_, err = pool.Exec(ctx, `
		INSERT INTO route_transition (route_rev_id, from_step_id, judgement, condition, kind, hold_reason)
		VALUES ($1, $2, 'FAIL', 'ALWAYS', 'HOLD', 'THK_OOS')`, f.routeRevID, f.stepS10)
	require.NoError(t, err, "HOLD + hold_reason 은 허용된다")

	_, err = pool.Exec(ctx, `
		INSERT INTO route_transition (route_rev_id, from_step_id, judgement, condition, kind, hold_reason)
		VALUES ($1, $2, 'FAIL', 'ALWAYS', 'HOLD', 'DEFECT')`, f.routeRevID, f.stepS10)
	require.Error(t, err, "같은 (단계, 판정, 조건) 이동이 둘이면 어느 쪽을 쓸지 알 수 없다")

	_, err = pool.Exec(ctx, `
		INSERT INTO route_transition (route_rev_id, from_step_id, judgement, condition, kind, to_step_id)
		VALUES ($1, $2, 'PASS', 'ALWAYS', 'END', $3)`, f.routeRevID, f.stepS20, f.stepS10)
	require.Error(t, err, "END 인데 to_step_id 가 있다")
}

// TestSamplingPlan_EmptySlotsMeansAll 은 빈 배열이 전수를 뜻하도록 들어가는지 본다.
// '샘플 계획 없음'(행 자체가 없음)과 '전수'(빈 배열)를 구별해야 S70 검사를 표현할 수 있다.
func TestSamplingPlan_EmptySlotsMeansAll(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()
	f := insertRoute(t, pool)

	_, err := pool.Exec(ctx, `UPDATE sampling_plan SET slots = '{}' WHERE step_id = $1`, f.stepS20)
	require.NoError(t, err, "빈 배열은 허용된다 (전수)")

	_, err = pool.Exec(ctx, `UPDATE sampling_plan SET slots = NULL WHERE step_id = $1`, f.stepS20)
	require.Error(t, err, "NULL 은 뜻이 없으므로 막는다")

	_, err = pool.Exec(ctx, `UPDATE sampling_plan SET slots = '{0}' WHERE step_id = $1`, f.stepS20)
	require.Error(t, err, "슬롯 번호는 1부터다")
}

// TestEquipment_StateCheck 는 장비 상태가 E10 6개로 제한되는지 본다 (00-공통규칙 3장).
func TestEquipment_StateCheck(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()

	_, err := pool.Exec(ctx, `INSERT INTO equipment (id, name) VALUES ('CLN-01', '세정기')`)
	require.NoError(t, err)

	var state string
	var version int32
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT state, version FROM equipment WHERE id = 'CLN-01'`).Scan(&state, &version))
	require.Equal(t, "STANDBY", state, "기본 상태")
	require.Equal(t, int32(1), version, "낙관적 잠금 버전은 1부터")

	_, err = pool.Exec(ctx, `INSERT INTO equipment (id, name, state) VALUES ('X-01', 'x', 'BROKEN')`)
	require.Error(t, err, "E10 목록 밖 상태는 막아야 한다")

	_, err = pool.Exec(ctx, `
		INSERT INTO equipment_capability (equipment_id, process_code) VALUES ('CLN-01', 'CLN')`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `
		INSERT INTO equipment_capability (equipment_id, process_code) VALUES ('CLN-01', 'CLN')`)
	require.Error(t, err, "같은 자격을 두 번 넣을 수 없다")
}
