// 파일: internal/seed/apply_test.go
// 목적: 시드를 두 번 돌려도 행이 늘지 않고, 검사기가 잡은 라우팅은 아무것도 넣지 않는지 확인한다.
// 기능:
//   - TestApply_TwiceLeavesSameRowCounts: 두 번 실행 → 단계 8·이동 12·Q-time 1·장비 10 그대로
//   - TestApply_CreatesUsersAndServiceToken: 사용자·서비스 토큰 생성, 처음에만 비밀번호 출력
//   - TestApply_SecondRunReportsNoNewSecret: 두 번째 실행은 비밀번호·토큰을 다시 주지 않는다
//   - TestApply_RollsBackWhenRouteInvalid: 검사기 Issue 가 있으면 전체 롤백
//   - TestApply_WarnsOnChangedContent: 자연키가 같고 내용이 다르면 경고만
// 연관:
//   - internal/seed/apply.go — 검사 대상 (Apply, Options, Result)
//   - internal/seed/model.go — YAML 구조체
//   - seed/master.yaml — 실제 시드 자료
//   - seed/embed.go — master.yaml 을 embed 로 안고 있는 쪽
//   - internal/masterdata/validate.go — 롤백 판단에 쓰는 검사기
//   - internal/platform/auth/password.go — 사용자 비밀번호 해시
//   - cmd/wafermes/seed.go — 이 함수를 부르는 명령
//   - internal/platform/testkit/db.go — 시험용 데이터베이스
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-01 / TC-MD-001, TC-MD-002, TC-MD-005

package seed_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/clock"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/testkit"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/seed"
	seeddata "github.com/croppedeyebrow/IndustryEngineering_WaferMES/seed"
)

// 시드가 넣어야 하는 행 수. 두 번 돌려도 이 값이어야 한다 (지시문서 수용 기준).
const (
	wantSteps       = 8
	wantTransitions = 12
	wantQTimeRules  = 1
	wantEquipment   = 10
	wantRecipes     = 8
)

// newSeedTest 는 빈 스키마의 DB 와 고정 시계를 준다.
func newSeedTest(t *testing.T) (*pgxpool.Pool, clock.Clock) {
	t.Helper()
	return testkit.NewDB(t), clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
}

// count 는 표의 행 수를 센다.
func count(t *testing.T, pool *pgxpool.Pool, table string) int {
	t.Helper()
	var n int
	require.NoError(t, pool.QueryRow(context.Background(), `SELECT count(*) FROM `+table).Scan(&n))
	return n
}

// TestApply_TwiceLeavesSameRowCounts 는 수용 기준 "seed 두 번 → 행 수 동일"을 고정한다.
// 시드를 다시 돌리는 일은 흔하다 — 두 번째 실행이 행을 늘리면 라우팅이 조용히 망가진다.
func TestApply_TwiceLeavesSameRowCounts(t *testing.T) {
	pool, clk := newSeedTest(t)
	ctx := context.Background()

	first, err := seed.Apply(ctx, pool, clk, seeddata.Master, seed.Options{Password: "seedpass"})
	require.NoError(t, err)
	require.NotEmpty(t, first.Created, "첫 실행은 무엇을 만들었는지 알려준다")

	assertSeedCounts := func(when string) {
		require.Equal(t, wantSteps, count(t, pool, "route_step"), "%s 단계", when)
		require.Equal(t, wantTransitions, count(t, pool, "route_transition"), "%s 이동", when)
		require.Equal(t, wantQTimeRules, count(t, pool, "q_time_rule"), "%s Q-time", when)
		require.Equal(t, wantEquipment, count(t, pool, "equipment"), "%s 장비", when)
		require.Equal(t, wantRecipes, count(t, pool, "recipe_revision"), "%s 레시피", when)
		require.Equal(t, 1, count(t, pool, "route_revision"), "%s 라우팅", when)
		require.Equal(t, 1, count(t, pool, "product_revision"), "%s 제품", when)
	}
	assertSeedCounts("첫 실행 뒤")

	second, err := seed.Apply(ctx, pool, clk, seeddata.Master, seed.Options{Password: "seedpass"})
	require.NoError(t, err)
	assertSeedCounts("두 번째 실행 뒤")
	require.Empty(t, second.Created, "두 번째 실행은 아무것도 만들지 않는다")
}

// TestApply_CreatesUsersAndServiceToken 은 시드가 로그인할 수 있는 사용자를 만드는지 본다.
func TestApply_CreatesUsersAndServiceToken(t *testing.T) {
	pool, clk := newSeedTest(t)
	ctx := context.Background()

	result, err := seed.Apply(ctx, pool, clk, seeddata.Master, seed.Options{Password: "seedpass"})
	require.NoError(t, err)

	var roles []string
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT roles FROM users WHERE id = 'op01'`).Scan(&roles))
	require.Equal(t, []string{"OPERATOR"}, roles)

	var pmRoles []string
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT roles FROM users WHERE id = 'pm01'`).Scan(&pmRoles))
	require.Equal(t, []string{"PRODUCTION_MANAGER"}, pmRoles)

	require.Equal(t, 1, count(t, pool, "service_token"))
	require.Contains(t, result.ServiceTokens, "sim-01", "처음 만들 때는 평문 토큰을 알려준다")
	require.NotEmpty(t, result.ServiceTokens["sim-01"])

	require.Equal(t, "seedpass", result.Password, "지정한 비밀번호를 그대로 쓴다")
}

// TestApply_GeneratesPasswordWhenNotGiven 은 비밀번호를 주지 않으면 무작위로 만드는지 본다.
// 모든 환경에 같은 기본 비밀번호를 박아 두면 그것이 사실상 공개 비밀번호가 된다.
func TestApply_GeneratesPasswordWhenNotGiven(t *testing.T) {
	pool, clk := newSeedTest(t)

	result, err := seed.Apply(context.Background(), pool, clk, seeddata.Master, seed.Options{})
	require.NoError(t, err)
	require.NotEmpty(t, result.Password)
	require.GreaterOrEqual(t, len(result.Password), 16, "짧은 비밀번호는 쓰지 않는다")
}

// TestApply_SecondRunReportsNoNewSecret 은 두 번째 실행이 비밀번호·토큰을 다시 주지 않는지 본다.
// 이미 있는 사용자의 비밀번호를 덮어쓰면, 시드를 돌릴 때마다 현장 단말이 로그인에서 막힌다.
func TestApply_SecondRunReportsNoNewSecret(t *testing.T) {
	pool, clk := newSeedTest(t)
	ctx := context.Background()

	_, err := seed.Apply(ctx, pool, clk, seeddata.Master, seed.Options{Password: "seedpass"})
	require.NoError(t, err)

	var firstHash string
	require.NoError(t, pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = 'op01'`).Scan(&firstHash))

	second, err := seed.Apply(ctx, pool, clk, seeddata.Master, seed.Options{Password: "다른비밀번호"})
	require.NoError(t, err)
	require.Empty(t, second.Password, "두 번째 실행은 비밀번호를 알려줄 것이 없다")
	require.Empty(t, second.ServiceTokens)

	var secondHash string
	require.NoError(t, pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = 'op01'`).Scan(&secondHash))
	require.Equal(t, firstHash, secondHash, "이미 있는 사용자의 비밀번호는 건드리지 않는다")
}

// TestApply_RollsBackWhenRouteInvalid 는 검사기가 잡은 라우팅이 하나도 들어가지 않는지 본다.
// 절반만 들어간 기준정보는 아무 LOT 도 돌릴 수 없으면서 고치기는 더 어렵다.
func TestApply_RollsBackWhenRouteInvalid(t *testing.T) {
	pool, clk := newSeedTest(t)
	ctx := context.Background()

	// S70 의 완료 이동을 지워 NO_END 를 만든다.
	broken := strings.Replace(string(seeddata.Master),
		"    - { from: S70, judgement: PASS, kind: END }\n", "", 1)
	require.NotEqual(t, string(seeddata.Master), broken, "시드에서 완료 이동 줄을 찾아야 한다")

	_, err := seed.Apply(ctx, pool, clk, []byte(broken), seed.Options{Password: "seedpass"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "NO_END")

	require.Zero(t, count(t, pool, "route_step"), "롤백됐으면 단계가 없다")
	require.Zero(t, count(t, pool, "route_revision"))
	require.Zero(t, count(t, pool, "product_revision"))
	require.Zero(t, count(t, pool, "users"), "사용자도 같은 트랜잭션이므로 함께 롤백된다")
}

// TestApply_WarnsOnChangedContent 는 자연키가 같고 내용이 다를 때 경고만 하는지 본다.
// 승인된 기준정보는 덮어쓸 수 없으므로(DB 트리거), 시드는 멈추지 않고 사람에게 알린다.
func TestApply_WarnsOnChangedContent(t *testing.T) {
	pool, clk := newSeedTest(t)
	ctx := context.Background()

	_, err := seed.Apply(ctx, pool, clk, seeddata.Master, seed.Options{Password: "seedpass"})
	require.NoError(t, err)

	changed := strings.Replace(string(seeddata.Master), "rework_limit: 2", "rework_limit: 3", 1)
	require.NotEqual(t, string(seeddata.Master), changed, "시드에서 rework_limit 을 찾아야 한다")

	result, err := seed.Apply(ctx, pool, clk, []byte(changed), seed.Options{Password: "seedpass"})
	require.NoError(t, err, "경고일 뿐 실패가 아니다")
	require.NotEmpty(t, result.Warnings)
	require.Contains(t, strings.Join(result.Warnings, "\n"), "R-WAFER-DEMO")

	var limit int
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT rework_limit FROM route_revision WHERE code = 'R-WAFER-DEMO'`).Scan(&limit))
	require.Equal(t, 2, limit, "이미 승인된 값은 바뀌지 않는다")
}
