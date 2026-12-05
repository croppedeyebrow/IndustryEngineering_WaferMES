// 파일: internal/app/app.go
// 목적: 설정·DB·시계·SSE 허브·로거를 받아 HTTP 핸들러 하나로 조립한다.
// 기능:
//   - App, New: 의존성 묶음과 라우트 등록
//   - App.Handler: 미들웨어 사슬이 걸린 http.Handler
//   - App.Routes: 등록된 라우트 목록
// 연관:
//   - internal/app/doc.go — 패키지 문서 주석
//   - internal/app/router.go — 라우트 등록기
//   - internal/app/system_handlers.go — 등록되는 상태 API
//   - internal/app/system_handlers_test.go — 조립 결과를 시험
//   - internal/platform/httpx/middleware.go — RequestID·Recover·Logger
//   - internal/platform/httpx/response.go — WriteProblem (404 기본 응답)
//   - internal/platform/apperr/apperr.go — NotFound 오류
//   - internal/platform/sse/hub.go — SSE 허브 (Run 은 serve 가 띄운다)
//   - internal/platform/sse/handler.go — GET /api/v1/events
//   - internal/config/config.go — Addr·Version
//   - internal/platform/db/db.go — 연결 풀
//   - internal/platform/clock/clock.go — 서버 시각
//   - cmd/wafermes/serve.go — App 을 만들어 띄우는 쪽
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package app

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/config"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/clock"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/httpx"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/sse"
)

// App 은 HTTP 경계가 필요한 것을 모두 들고 있다.
// 필드를 내보내지 않는 이유는, 핸들러가 아닌 곳에서 풀이나 허브를 직접 꺼내 쓰지 못하게 하기 위해서다.
type App struct {
	cfg    config.Config
	pool   *pgxpool.Pool
	clk    clock.Clock
	hub    *sse.Hub
	logger *slog.Logger
	router *Router
}

// New 는 의존성을 받아 App 을 만들고 라우트를 등록한다.
// 호출: cmd/wafermes/serve.go, 그리고 시험. 여기서는 네트워크를 열지 않는다.
func New(cfg config.Config, pool *pgxpool.Pool, clk clock.Clock, hub *sse.Hub, logger *slog.Logger) *App {
	a := &App{
		cfg:    cfg,
		pool:   pool,
		clk:    clk,
		hub:    hub,
		logger: logger,
		router: NewRouter(),
	}
	a.registerRoutes()
	return a
}

// registerRoutes 는 이 작업까지 만들어진 라우트를 등록한다.
// 라우트가 늘어나면 기능별 register… 함수로 나눈다.
func (a *App) registerRoutes() {
	// 상태 API 와 이벤트 스트림은 아직 공개다. 인증은 W01-03 에서 붙인다.
	a.router.Handle(Route{
		Method:  http.MethodGet,
		Pattern: "/api/v1/system/status",
		Handler: http.HandlerFunc(a.handleSystemStatus),
	})
	a.router.Handle(Route{
		Method:  http.MethodGet,
		Pattern: "/api/v1/events",
		Handler: sse.Handle(a.hub),
	})

	a.router.HandleNotFound(http.HandlerFunc(a.handleNotFound))
}

// handleNotFound 는 맞는 라우트가 없을 때 problem+json 404 를 돌려준다.
// 표준 ServeMux 기본값(text/plain)을 쓰면 화면의 오류 처리가 두 갈래가 된다.
func (a *App) handleNotFound(w http.ResponseWriter, r *http.Request) {
	httpx.WriteProblem(w, r, apperr.NotFound(r.URL.Path))
}

// Handler 는 미들웨어 사슬이 걸린 핸들러를 돌려준다.
// 호출: cmd/wafermes/serve.go, 그리고 시험.
// 순서는 바깥부터 RequestID → Recover → Logger → 라우터다 —
// 패닉 로그와 오류 응답이 모두 같은 요청 ID 를 갖게 하려고 RequestID 를 가장 바깥에 둔다.
func (a *App) Handler() http.Handler {
	var handler http.Handler = a.router
	handler = httpx.Logger(a.logger)(handler)
	handler = httpx.Recover(a.logger)(handler)
	handler = httpx.RequestID(handler)
	return handler
}

// Routes 는 등록된 라우트 목록을 돌려준다 (권한 표 확인·시험용).
func (a *App) Routes() []Route {
	return a.router.Routes()
}
