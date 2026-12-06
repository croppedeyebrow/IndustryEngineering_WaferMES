// 파일: internal/app/masterdata_handlers_test.go
// 목적: 기준정보 조회 API 의 응답 형식·권한·캐시 적중을 수용 기준대로 고정한다.
// 기능:
//   - TestActiveRoute_ResponseShape: /routes/active 응답에 화면이 그릴 전부가 담긴다
//   - TestActiveRoute_SecondCallHitsCache: 두 번째 호출이 상태 API 의 캐시 통계에 적중으로 잡힌다
//   - TestRouteByID_FoundAndNotFound: /routes/{id} 200·404
//   - TestEquipment_ResponseShape: /equipment 응답 형식
//   - TestMasterdataRoutes_RequireLogin: 미로그인 401
//   - TestMasterdataRoutes_AllRolesCanRead: 모든 역할이 조회할 수 있다
// 연관:
//   - internal/masterdata/handlers.go — 검사 대상 (조회 핸들러)
//   - internal/masterdata/load.go — 핸들러가 쓰는 서비스
//   - internal/app/app.go — 라우트 등록과 권한
//   - internal/app/permission_test.go — 라우트 × 역할 전수 시험
//   - internal/app/system_handlers.go — 캐시 통계를 보여주는 상태 API
//   - internal/seed/apply.go — 시험 자료를 넣는 쪽
//   - web/src/features/route/api.ts — 같은 응답을 읽는 화면 (형식이 바뀌면 둘 다 고친다)
//   - web/src/features/route/RoutePage.tsx — 이 응답을 그리는 화면
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-01, FR-MD-02

package app_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/auth"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/cache"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/testkit"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/seed"
	seeddata "github.com/croppedeyebrow/IndustryEngineering_WaferMES/seed"
)

// routeView 는 /routes/active·/routes/{id} 응답이다 (화면과 같은 형식).
type routeView struct {
	RouteRevID  int64  `json:"route_rev_id"`
	ProductCode string `json:"product_code"`
	Code        string `json:"code"`
	Rev         int    `json:"rev"`
	Status      string `json:"status"`
	ReworkLimit int    `json:"rework_limit"`
	Steps       []struct {
		StepCode      string `json:"step_code"`
		Name          string `json:"name"`
		ProcessCode   string `json:"process_code"`
		Recipe        string `json:"recipe"`
		Evidence      string `json:"evidence"`
		ReworkOnly    bool   `json:"rework_only"`
		NeedsMaterial bool   `json:"needs_material"`
		Specs         []struct {
			Item string  `json:"item"`
			LSL  float64 `json:"lsl"`
			USL  float64 `json:"usl"`
			Unit string  `json:"unit"`
		} `json:"specs"`
		SampleSlots        []int32  `json:"sample_slots"`
		SampleAll          bool     `json:"sample_all"`
		QualifiedEquipment []string `json:"qualified_equipment"`
	} `json:"steps"`
	Transitions []struct {
		From       string `json:"from"`
		Judgement  string `json:"judgement"`
		Condition  string `json:"condition"`
		Kind       string `json:"kind"`
		To         string `json:"to"`
		HoldReason string `json:"hold_reason"`
	} `json:"transitions"`
	QTime []struct {
		From         string  `json:"from"`
		To           string  `json:"to"`
		LimitMinutes int     `json:"limit_minutes"`
		WarnRatio    float64 `json:"warn_ratio"`
		RecleanLimit int     `json:"reclean_limit"`
	} `json:"q_time"`
}

// seedMasterdata 는 시험 서버의 DB 에 시드를 넣는다.
func seedMasterdata(t *testing.T, at authTest) {
	t.Helper()
	_, err := seed.Apply(context.Background(), at.pool, at.clk, seeddata.Master,
		seed.Options{Password: testkit.LoginPassword})
	require.NoError(t, err)
}

// decodeJSON 은 응답 본문을 읽어 담는다.
func decodeJSON[T any](t *testing.T, res *http.Response) T {
	t.Helper()
	defer func() { _ = res.Body.Close() }()
	var out T
	require.NoError(t, json.NewDecoder(res.Body).Decode(&out))
	return out
}

// TestActiveRoute_ResponseShape 는 화면이 흐름도와 단계 상세를 그릴 수 있는 형식인지 고정한다.
func TestActiveRoute_ResponseShape(t *testing.T) {
	at := newAuthTest(t)
	seedMasterdata(t, at)
	client, _ := testkit.LoginAs(t, at.pool, at.server, auth.RoleOperator)

	res := at.get(t, client, "/api/v1/routes/active")
	require.Equal(t, http.StatusOK, res.StatusCode)
	view := decodeJSON[routeView](t, res)

	require.Equal(t, "R-WAFER-DEMO", view.Code)
	require.Equal(t, "WAFER-DEMO", view.ProductCode)
	require.Equal(t, 1, view.Rev)
	require.Equal(t, "APPROVED", view.Status)
	require.Equal(t, 2, view.ReworkLimit)
	require.NotZero(t, view.RouteRevID)

	require.Len(t, view.Steps, 8)
	require.Equal(t, "S10", view.Steps[0].StepCode, "seq 순서")

	var s30 = view.Steps[2]
	require.Equal(t, "S30", s30.StepCode)
	require.Equal(t, "두께 계측", s30.Name)
	require.Equal(t, "THK", s30.ProcessCode)
	require.Equal(t, "thk-r1", s30.Recipe, "와이어프레임의 '레시피 thk-r1'")
	require.Equal(t, "OPERATOR", s30.Evidence)
	require.Len(t, s30.Specs, 1)
	require.Equal(t, "THK_NM", s30.Specs[0].Item)
	require.InDelta(t, 95.0, s30.Specs[0].LSL, 0.001)
	require.InDelta(t, 105.0, s30.Specs[0].USL, 0.001)
	require.Equal(t, []int32{1, 7, 13, 19, 25}, s30.SampleSlots)
	require.False(t, s30.SampleAll)
	require.Equal(t, []string{"MET-01"}, s30.QualifiedEquipment)

	for _, s := range view.Steps {
		if s.StepCode == "S70" {
			require.True(t, s.SampleAll, "검사는 전수")
			require.Empty(t, s.SampleSlots)
		}
		if s.StepCode == "R45" {
			require.True(t, s.ReworkOnly)
		}
		if s.StepCode == "S40" {
			require.True(t, s.NeedsMaterial)
		}
	}

	require.Len(t, view.Transitions, 12)
	require.Len(t, view.QTime, 1)
	require.Equal(t, "S10", view.QTime[0].From)
	require.Equal(t, 240, view.QTime[0].LimitMinutes)
	require.InDelta(t, 0.8, view.QTime[0].WarnRatio, 0.001)
}

// TestActiveRoute_SecondCallHitsCache 는 수용 기준 "두 번째 호출은 캐시 적중 (상태 API 통계로 확인)"을 고정한다.
func TestActiveRoute_SecondCallHitsCache(t *testing.T) {
	at := newAuthTest(t)
	seedMasterdata(t, at)
	client, _ := testkit.LoginAs(t, at.pool, at.server, auth.RoleOperator)

	routeStat := func() cache.Stat {
		t.Helper()
		res := at.get(t, client, "/api/v1/system/status")
		require.Equal(t, http.StatusOK, res.StatusCode)
		status := decodeJSON[struct {
			Cache []cache.Stat `json:"cache"`
		}](t, res)
		for _, stat := range status.Cache {
			if stat.Name == "route" {
				return stat
			}
		}
		t.Fatalf("상태 API 에 route 캐시 통계가 없다: %+v", status.Cache)
		return cache.Stat{}
	}

	first := at.get(t, client, "/api/v1/routes/active")
	require.Equal(t, http.StatusOK, first.StatusCode)
	_ = first.Body.Close()
	afterFirst := routeStat()
	require.Equal(t, int64(1), afterFirst.Misses, "첫 호출은 미스")
	require.Equal(t, 1, afterFirst.Size)

	second := at.get(t, client, "/api/v1/routes/active")
	require.Equal(t, http.StatusOK, second.StatusCode)
	_ = second.Body.Close()
	afterSecond := routeStat()
	require.Equal(t, int64(1), afterSecond.Misses, "미스는 늘지 않는다")
	require.Equal(t, afterFirst.Hits+1, afterSecond.Hits, "두 번째 호출은 적중")
}

// TestRouteByID_FoundAndNotFound 는 개정 지정 조회와 없는 개정의 404 를 본다.
func TestRouteByID_FoundAndNotFound(t *testing.T) {
	at := newAuthTest(t)
	seedMasterdata(t, at)
	client, _ := testkit.LoginAs(t, at.pool, at.server, auth.RoleAuditor)

	active := decodeJSON[routeView](t, at.get(t, client, "/api/v1/routes/active"))

	res := at.get(t, client, "/api/v1/routes/"+strconv.FormatInt(active.RouteRevID, 10))
	require.Equal(t, http.StatusOK, res.StatusCode)
	byID := decodeJSON[routeView](t, res)
	require.Equal(t, active.RouteRevID, byID.RouteRevID)
	require.Len(t, byID.Steps, 8)

	missing := at.get(t, client, "/api/v1/routes/999999")
	require.Equal(t, http.StatusNotFound, missing.StatusCode)
	require.Equal(t, apperr.CodeNotFound, problemCode(t, missing))

	bad := at.get(t, client, "/api/v1/routes/abc")
	require.Equal(t, http.StatusBadRequest, bad.StatusCode, "숫자가 아니면 형식 오류")
	require.Equal(t, apperr.CodeValidationFailed, problemCode(t, bad))
}

// TestEquipment_ResponseShape 는 장비 목록 응답 형식을 고정한다.
func TestEquipment_ResponseShape(t *testing.T) {
	at := newAuthTest(t)
	seedMasterdata(t, at)
	client, _ := testkit.LoginAs(t, at.pool, at.server, auth.RoleProductionManager)

	res := at.get(t, client, "/api/v1/equipment")
	require.Equal(t, http.StatusOK, res.StatusCode)
	list := decodeJSON[[]struct {
		ID        string   `json:"id"`
		Name      string   `json:"name"`
		State     string   `json:"state"`
		Processes []string `json:"processes"`
	}](t, res)

	require.Len(t, list, 10)

	ids := make([]string, 0, len(list))
	for _, equipment := range list {
		ids = append(ids, equipment.ID)
	}
	require.Equal(t, []string{
		"ASH-01", "CLN-01", "ETC-01", "FUR-01", "FUR-02",
		"INS-01", "LIT-01", "LIT-02", "MET-01", "MET-02",
	}, ids, "id 순서로 안정된 목록 — 장비 칸이 요청마다 자리를 바꾸면 쓰기 어렵다")

	cleaner := list[1]
	require.Equal(t, "CLN-01", cleaner.ID)
	require.Equal(t, "세정기", cleaner.Name)
	require.Equal(t, "STANDBY", cleaner.State, "시드 장비의 기본 상태")
	require.Equal(t, []string{"CLN"}, cleaner.Processes)

	for _, equipment := range list {
		if equipment.ID == "FUR-02" {
			require.Empty(t, equipment.Processes, "자격 없는 장비도 목록에 나온다 (시연용)")
		}
	}
}

// TestMasterdataRoutes_RequireLogin 은 기준정보 조회도 로그인이 필요한지 본다.
func TestMasterdataRoutes_RequireLogin(t *testing.T) {
	at := newAuthTest(t)
	seedMasterdata(t, at)

	for _, path := range []string{"/api/v1/routes/active", "/api/v1/routes/1", "/api/v1/equipment"} {
		t.Run(path, func(t *testing.T) {
			res := at.get(t, &http.Client{}, path)
			require.Equal(t, http.StatusUnauthorized, res.StatusCode)
			require.Equal(t, apperr.CodeUnauthenticated, problemCode(t, res))
		})
	}
}

// TestMasterdataRoutes_AllRolesCanRead 는 모든 역할이 공정 흐름을 볼 수 있는지 본다.
// 와이어프레임의 '모든 역할 조회' — 작업자도 자기 다음 단계를 봐야 한다.
func TestMasterdataRoutes_AllRolesCanRead(t *testing.T) {
	at := newAuthTest(t)
	seedMasterdata(t, at)

	for _, role := range auth.AllRoles {
		t.Run(role, func(t *testing.T) {
			client, _ := testkit.LoginAs(t, at.pool, at.server, role)
			res := at.get(t, client, "/api/v1/routes/active")
			defer func() { _ = res.Body.Close() }()
			require.Equal(t, http.StatusOK, res.StatusCode)
		})
	}
}
