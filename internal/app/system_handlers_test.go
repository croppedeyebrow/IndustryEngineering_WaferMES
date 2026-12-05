// 파일: internal/app/system_handlers_test.go
// 목적: GET /api/v1/system/status 응답 형식과 라우트 등록(권한 기록 포함)을 확인한다.
// 기능:
//   - TestSystemStatus_ResponseShape: 지시문서에 적힌 필드가 모두 있고 DB 가 ok
//   - TestSystemStatus_ReportsCacheStats: 등록된 캐시 통계가 실린다
//   - TestSystemStatus_ReportsSSEClients: 연결된 SSE 클라이언트 수가 실린다
//   - TestRouter_RecordsStatusRouteAsPublic: 상태 API 는 로그인 없이 통과하는 공개 라우트다
//   - TestNotFound_ReturnsProblemJSON: 없는 경로도 problem+json 404
// 연관:
//   - internal/app/system_handlers.go — 검사 대상 (상태 API)
//   - internal/app/router.go — 검사 대상 (Route, Router.Handle, Routes)
//   - internal/app/app.go — 검사 대상 (New, Handler)
//   - internal/platform/cache/stats.go — 캐시 통계 출처
//   - internal/platform/sse/hub.go — SSE 클라이언트 수 출처
//   - internal/platform/testkit/db.go — 시험 데이터베이스
//   - internal/platform/testkit/login.go — SSE 연결에 필요한 로그인
//   - web/src/components/StatusBar.tsx — 이 응답을 보여주는 화면
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package app_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/app"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/config"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/auth"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/cache"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/clock"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/sse"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/testkit"
)

// newTestApp 은 시험용 App 과 그 HTTP 핸들러를 만든다.
func newTestApp(t *testing.T) (*app.App, http.Handler, *sse.Hub) {
	t.Helper()

	application, handler, hub, _ := newTestAppWithPool(t)
	return application, handler, hub
}

// newTestAppWithPool 은 newTestApp 과 같지만 DB 풀도 함께 돌려준다 (사용자를 만들어야 하는 시험용).
func newTestAppWithPool(t *testing.T) (*app.App, http.Handler, *sse.Hub, *pgxpool.Pool) {
	t.Helper()

	pool := testkit.NewDB(t)
	hub := sse.NewHub(clock.Real{}, time.Hour)
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	cfg := config.Config{Addr: ":0", LogLevel: "info", Version: "test"}

	application := app.New(cfg, pool, clock.Real{}, hub, logger)
	return application, application.Handler(), hub, pool
}

// TestSystemStatus_ResponseShape 는 상태 API 응답 필드를 고정한다 (지시문서 '상세 명세' 예시).
func TestSystemStatus_ResponseShape(t *testing.T) {
	_, handler, _ := newTestApp(t)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/system/status", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var got struct {
		DB          string       `json:"db"`
		DBLatencyMS int64        `json:"db_latency_ms"`
		ServerTime  time.Time    `json:"server_time"`
		SSEClients  int          `json:"sse_clients"`
		Cache       []cache.Stat `json:"cache"`
		Version     string       `json:"version"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))

	require.Equal(t, "ok", got.DB)
	require.GreaterOrEqual(t, got.DBLatencyMS, int64(0))
	require.False(t, got.ServerTime.IsZero(), "server_time 이 있어야 한다")
	require.Equal(t, 0, got.SSEClients)
	require.NotNil(t, got.Cache, "캐시가 없어도 빈 배열이어야 한다")
	require.Equal(t, "test", got.Version)
}

// TestSystemStatus_ReportsCacheStats 는 캐시 통계가 상태 API 에 실리는지 본다.
func TestSystemStatus_ReportsCacheStats(t *testing.T) {
	_, handler, _ := newTestApp(t)

	c := cache.New[string, int]("status-api-test", time.Minute, clock.Real{})
	_, err := c.GetOrLoad(context.Background(), "k", func(context.Context) (int, error) { return 1, nil })
	require.NoError(t, err)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/system/status", nil))

	var got struct {
		Cache []cache.Stat `json:"cache"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))

	var found bool
	for _, s := range got.Cache {
		if s.Name == "status-api-test" {
			found = true
			require.Equal(t, int64(1), s.Misses)
			require.Equal(t, 1, s.Size)
		}
	}
	require.True(t, found, "등록된 캐시가 상태 API 에 나온다")
}

// TestSystemStatus_ReportsSSEClients 는 연결된 SSE 클라이언트 수를 보고하는지 본다.
func TestSystemStatus_ReportsSSEClients(t *testing.T) {
	_, handler, hub, pool := newTestAppWithPool(t)

	server := httptest.NewServer(handler)
	defer server.Close()

	// 이벤트 스트림은 W01-03 부터 로그인을 요구한다.
	client, _ := testkit.LoginAs(t, pool, server, auth.RoleOperator)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/v1/events", nil)
	require.NoError(t, err)
	res, err := client.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	require.Eventually(t, func() bool { return hub.Clients() == 1 }, 2*time.Second, 10*time.Millisecond)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/system/status", nil))

	var got struct {
		SSEClients int `json:"sse_clients"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	require.Equal(t, 1, got.SSEClients)
}

// TestRouter_RecordsStatusRouteAsPublic 은 상태 API 가 공개 라우트로 등록돼 통과하는지 본다.
// 감시 도구가 로그인 없이 DB 상태를 볼 수 있어야 하기 때문이다 (공개 목록은 permission_test.go 에서 확인).
func TestRouter_RecordsStatusRouteAsPublic(t *testing.T) {
	application, handler, _ := newTestApp(t)

	routes := application.Routes()
	require.NotEmpty(t, routes)

	var statusRoute *app.Route
	for _, r := range routes {
		if r.Pattern == "/api/v1/system/status" {
			statusRoute = &r
		}
	}
	require.NotNil(t, statusRoute, "상태 API 가 등록되어 있다")
	require.Equal(t, http.MethodGet, statusRoute.Method)
	require.Empty(t, statusRoute.Roles, "상태 API 는 공개")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/system/status", nil))
	require.Equal(t, http.StatusOK, rec.Code, "공개 라우트는 로그인 없이 통과한다")
}

// TestNotFound_ReturnsProblemJSON 은 맞는 라우트가 없을 때도 problem+json 으로 답하는지 본다.
// 표준 ServeMux 기본값은 text/plain 이라 화면의 오류 처리가 두 갈래가 된다 (00-공통규칙 3장).
func TestNotFound_ReturnsProblemJSON(t *testing.T) {
	_, handler, _ := newTestApp(t)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/없는-경로", nil))

	require.Equal(t, http.StatusNotFound, rec.Code)
	require.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))

	var body struct {
		Status int            `json:"status"`
		Code   string         `json:"code"`
		Detail map[string]any `json:"detail"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Equal(t, 404, body.Status)
	require.Equal(t, "NOT_FOUND", body.Code)
	require.Equal(t, "/api/v1/없는-경로", body.Detail["entity"])
}
