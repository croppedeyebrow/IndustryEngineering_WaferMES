// 파일: internal/masterdata/load_test.go
// 목적: 라우팅 로더가 단계·이동·규격·샘플·Q-time·자격 장비를 한 덩어리로 읽고, 승인 개정만 캐시하는지 확인한다.
// 기능:
//   - TestService_ActiveRoute_LoadsWholeRoute: 활성 라우팅을 색인까지 채워 읽는다
//   - TestService_Route_SecondCallHitsCache: 두 번째 호출은 캐시 적중
//   - TestService_Route_DoesNotCacheDraft: 승인되지 않은 개정은 캐시하지 않는다
//   - TestService_Route_NotFound: 없는 개정은 404
//   - TestService_Equipment_ListsWithProcesses: 장비와 자격 공정
// 연관:
//   - internal/masterdata/load.go — 검사 대상 (Service, Route, ActiveRoute, Equipment)
//   - internal/masterdata/model.go — Route·Step·Transition 모델
//   - internal/masterdata/validate_test.go — 같은 모델을 쓰는 검사기 시험
//   - db/queries/masterdata.sql — 로더가 쓰는 쿼리
//   - db/migrations/0003_masterdata.up.sql — 읽는 표
//   - internal/seed/apply.go — 시험 자료를 넣는 쪽
//   - internal/platform/cache/cache.go — route 캐시 (ttl 0, 만료 없음)
//   - internal/platform/testkit/db.go — 시험용 데이터베이스
//   - docs/ai-tasks/01-아키텍처.md — 3장 서버 캐시 표 (route:{id})
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-01, FR-MD-02

package masterdata_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/masterdata"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/clock"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/testkit"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/seed"
	seeddata "github.com/croppedeyebrow/IndustryEngineering_WaferMES/seed"
)

// newSeededService 는 시드를 넣은 DB 와 기준정보 서비스를 만든다.
func newSeededService(t *testing.T) (*masterdata.Service, *pgxpool.Pool) {
	t.Helper()

	pool := testkit.NewDB(t)
	clk := clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))

	_, err := seed.Apply(context.Background(), pool, clk, seeddata.Master, seed.Options{Password: "seedpass"})
	require.NoError(t, err)

	return masterdata.NewService(pool, clk, logger), pool
}

// TestService_ActiveRoute_LoadsWholeRoute 는 활성 라우팅 한 번 읽기로 판정에 필요한 전부가 오는지 본다.
// 단계마다 따로 질의하면 Track-out 한 번에 열 번 왕복하게 된다.
func TestService_ActiveRoute_LoadsWholeRoute(t *testing.T) {
	service, _ := newSeededService(t)

	route, err := service.ActiveRoute(context.Background())
	require.NoError(t, err)

	require.Equal(t, "R-WAFER-DEMO", route.Code)
	require.Equal(t, 1, route.Rev)
	require.Equal(t, masterdata.StatusApproved, route.Status)
	require.Equal(t, "WAFER-DEMO", route.ProductCode)
	require.Equal(t, 2, route.ReworkLimit)

	require.Len(t, route.Steps, 8)
	require.Equal(t, []string{"S10", "S20", "S30", "S40", "R45", "S50", "S60", "S70"},
		stepCodes(route), "seq 순서대로 와야 화면이 그대로 그린다")

	s30 := route.ByCode["S30"]
	require.NotNil(t, s30)
	require.Equal(t, "THK", s30.ProcessCode)
	require.Equal(t, "두께 계측", s30.Name)
	require.Equal(t, masterdata.EvidenceOperator, s30.Evidence)
	require.Equal(t, "thk", s30.RecipeCode)
	require.Equal(t, 1, s30.RecipeRev)
	require.False(t, s30.NeedsMaterial)
	require.Equal(t, []masterdata.Spec{{Item: "THK_NM", LSL: 95, USL: 105, Unit: "nm"}}, s30.Specs)
	require.NotNil(t, s30.Sampling)
	require.Equal(t, []int32{1, 7, 13, 19, 25}, s30.Sampling.Slots)
	require.False(t, s30.Sampling.All(), "슬롯을 적었으면 전수가 아니다")
	require.Equal(t, []string{"MET-01"}, s30.QualifiedEquipment)

	s70 := route.ByCode["S70"]
	require.NotNil(t, s70.Sampling)
	require.True(t, s70.Sampling.All(), "빈 슬롯은 전수를 뜻한다")

	s40 := route.ByCode["S40"]
	require.True(t, s40.NeedsMaterial, "포토는 자재를 쓴다")
	require.Equal(t, []string{"LIT-01", "LIT-02"}, s40.QualifiedEquipment)

	require.True(t, route.ByCode["R45"].ReworkOnly, "R45 는 재작업 전용")
	require.Nil(t, route.ByCode["S10"].Sampling, "계측이 없는 단계는 샘플 계획이 없다")

	require.Len(t, route.TransitionList, 12)
	normal, ok := route.Transitions[masterdata.TransitionKey{
		FromStepCode: "S30", Judgement: masterdata.JudgementPass, Condition: masterdata.ConditionAlways,
	}]
	require.True(t, ok)
	require.Equal(t, masterdata.KindNormal, normal.Kind)
	require.Equal(t, "S40", normal.ToStepCode)

	atLimit, ok := route.Transitions[masterdata.TransitionKey{
		FromStepCode: "S50", Judgement: masterdata.JudgementFail, Condition: masterdata.ConditionReworkAtLimit,
	}]
	require.True(t, ok)
	require.Equal(t, masterdata.KindHold, atLimit.Kind)
	require.Equal(t, "REWORK_LIMIT", atLimit.HoldReason)

	require.Len(t, route.QTimeRules, 1)
	require.Equal(t, "S10", route.QTimeRules[0].FromStepCode)
	require.Equal(t, "S20", route.QTimeRules[0].ToStepCode)
	require.Equal(t, 240, route.QTimeRules[0].LimitMinutes)
	require.InDelta(t, 0.8, route.QTimeRules[0].WarnRatio, 0.001)
	require.Equal(t, 1, route.QTimeRules[0].RecleanLimit)

	require.Empty(t, masterdata.ValidateRoute(route), "시드 라우팅은 검사기를 통과한다")
}

// TestService_Route_SecondCallHitsCache 는 수용 기준 "두 번째 호출은 캐시 적중"을 고정한다.
// 승인 개정은 바뀌지 않으므로 만료 없이 캐시한다 (01-아키텍처 3장).
func TestService_Route_SecondCallHitsCache(t *testing.T) {
	service, _ := newSeededService(t)
	ctx := context.Background()

	first, err := service.ActiveRoute(ctx)
	require.NoError(t, err)

	before := service.CacheStat()
	second, err := service.Route(ctx, first.ID)
	require.NoError(t, err)
	after := service.CacheStat()

	require.Same(t, first, second, "같은 개정이면 같은 값을 준다")
	require.Equal(t, before.Hits+1, after.Hits, "두 번째 호출은 적중")
	require.Equal(t, before.Misses, after.Misses, "미스는 늘지 않는다")
}

// TestService_Route_DoesNotCacheDraft 는 승인되지 않은 개정을 캐시하지 않는지 본다.
// DRAFT 는 계속 바뀌므로 캐시에 굳으면 고친 내용이 반영되지 않는다.
func TestService_Route_DoesNotCacheDraft(t *testing.T) {
	service, pool := newSeededService(t)
	ctx := context.Background()

	var productRevID, draftID int64
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT id FROM product_revision WHERE product_code = 'WAFER-DEMO'`).Scan(&productRevID))
	require.NoError(t, pool.QueryRow(ctx, `
		INSERT INTO route_revision (product_rev_id, code, rev, status, rework_limit, created_by)
		VALUES ($1, 'R-WAFER-DEMO', 2, 'DRAFT', 2, 'test') RETURNING id`, productRevID).Scan(&draftID))
	_, err := pool.Exec(ctx, `
		INSERT INTO route_step (route_rev_id, step_code, seq, process_code, name, completion_evidence)
		VALUES ($1, 'S10', 10, 'CLN', '세정', 'SIMULATOR')`, draftID)
	require.NoError(t, err)

	_, err = service.Route(ctx, draftID)
	require.NoError(t, err)

	before := service.CacheStat()
	_, err = service.Route(ctx, draftID)
	require.NoError(t, err)
	after := service.CacheStat()

	require.Equal(t, before.Hits, after.Hits, "DRAFT 는 적중하지 않는다 (캐시에 없다)")
}

// TestService_Route_NotFound 는 없는 개정이 404 로 오는지 본다.
func TestService_Route_NotFound(t *testing.T) {
	service, _ := newSeededService(t)

	_, err := service.Route(context.Background(), 999999)
	require.Error(t, err)

	appErr, ok := apperr.As(err)
	require.True(t, ok, "apperr.Error 여야 핸들러가 404 로 쓸 수 있다")
	require.Equal(t, apperr.CodeNotFound, appErr.Code)
}

// TestService_Equipment_ListsWithProcesses 는 장비 목록과 자격 공정을 읽는지 본다.
// 자격 없는 장비(FUR-02)도 목록에 나와야 한다 — 화면에서 "왜 못 쓰는지"를 보여주기 때문이다.
func TestService_Equipment_ListsWithProcesses(t *testing.T) {
	service, _ := newSeededService(t)

	list, err := service.Equipment(context.Background())
	require.NoError(t, err)
	require.Len(t, list, 10)

	byID := make(map[string]masterdata.Equipment, len(list))
	for _, e := range list {
		byID[e.ID] = e
	}

	require.Equal(t, "세정기", byID["CLN-01"].Name)
	require.Equal(t, "STANDBY", byID["CLN-01"].State)
	require.Equal(t, []string{"CLN"}, byID["CLN-01"].Processes)
	require.Empty(t, byID["FUR-02"].Processes, "자격 없는 장비 (시연용)")
	require.Equal(t, []string{"PHO"}, byID["LIT-02"].Processes)
}

// stepCodes 는 단계 코드를 순서대로 뽑는다.
func stepCodes(route *masterdata.Route) []string {
	out := make([]string, 0, len(route.Steps))
	for _, s := range route.Steps {
		out = append(out, s.StepCode)
	}
	return out
}
