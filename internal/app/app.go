// 파일: internal/app/app.go
// 목적: 설정·DB·시계·SSE 허브·로거를 받아 HTTP 핸들러 하나로 조립한다.
// 기능:
//   - App, New: 의존성 묶음과 라우트 등록
//   - App.Handler: 미들웨어 사슬이 걸린 http.Handler
//   - App.Routes: 등록된 라우트 목록
//   - PublicPatterns: 인증 없이 열어 두는 경로 목록
//   - ValidateRoutePermissions: 라우트 권한 설정 검사 (기동 때 패닉의 근거)
// 연관:
//   - internal/app/doc.go — 패키지 문서 주석
//   - internal/app/router.go — 라우트 등록기
//   - internal/app/system_handlers.go — 등록되는 상태 API
//   - internal/app/auth_handlers.go — 등록되는 로그인·로그아웃·내 정보 API
//   - internal/masterdata/handlers.go — 등록되는 기준정보 조회 API
//   - internal/masterdata/load.go — 기준정보 서비스 (route 캐시를 들고 있다)
//   - internal/app/masterdata_handlers_test.go — 기준정보 라우트 시험
//   - internal/app/system_handlers_test.go — 조립 결과를 시험
//   - internal/app/permission_test.go — 공개 목록·권한 전수 시험
//   - internal/platform/auth/middleware.go — Resolve·Require
//   - internal/platform/auth/actor.go — AnyRole·IsValidRole
//   - internal/platform/httpx/middleware.go — RequestID·Recover·Logger
//   - internal/platform/httpx/response.go — WriteProblem (404 기본 응답)
//   - internal/platform/apperr/apperr.go — NotFound 오류
//   - internal/platform/sse/hub.go — SSE 허브 (Run 은 serve 가 띄운다)
//   - internal/platform/sse/handler.go — GET /api/v1/events
//   - internal/config/config.go — Addr·Version
//   - internal/platform/db/db.go — 연결 풀
//   - internal/platform/clock/clock.go — 서버 시각
//   - cmd/wafermes/serve.go — App 을 만들어 띄우는 쪽
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-01, FR-MD-02

package app

import (
	"fmt"
	"log/slog"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/config"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/masterdata"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/auth"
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
	auth   *auth.Authenticator
	router *Router

	// masterdata 는 기준정보 서비스다. App 이 들고 있는 이유는 route 캐시를 한 인스턴스에만
	// 두어야 하기 때문이다 — 요청마다 새로 만들면 캐시가 매번 비어 적중이 일어나지 않는다.
	masterdata *masterdata.Service
}

// publicPatterns 는 인증 없이 열어 두는 경로다.
// 여기 없는 라우트가 Roles 를 비워 두면 기동 때 패닉한다 —
// 역할을 적는 것을 잊어 라우트가 조용히 공개되는 것이 가장 흔하고 위험한 실수이기 때문이다.
// 목록을 늘릴 때는 지시문서에 근거를 함께 남긴다.
var publicPatterns = []string{
	"/api/v1/auth/login",    // 로그인 자체는 로그인을 요구할 수 없다
	"/api/v1/system/status", // 감시 도구가 로그인 없이 볼 수 있어야 한다
}

// PublicPatterns 는 공개 경로 목록 사본을 돌려준다 (오름차순).
// 호출: 시험, 그리고 권한 표를 찍어 보는 도구.
func PublicPatterns() []string {
	patterns := slices.Clone(publicPatterns)
	slices.Sort(patterns)
	return patterns
}

// ValidateRoutePermissions 는 라우트 목록의 권한 설정이 규약에 맞는지 본다.
// 호출: New (문제가 있으면 패닉). 오류는 두 가지다 —
// 공개 목록에 없는데 Roles 가 비었거나, 역할 이름이 목록에 없는 경우(오타).
// 기동을 실패하는 쪽이 권한이 빠진 라우트로 서비스를 띄우는 것보다 낫다.
func ValidateRoutePermissions(routes []Route) error {
	for _, route := range routes {
		if len(route.Roles) == 0 {
			if !slices.Contains(publicPatterns, route.Pattern) {
				return fmt.Errorf("라우트 %s %s 에 역할이 없고 공개 목록에도 없다", route.Method, route.Pattern)
			}
			continue
		}
		for _, role := range route.Roles {
			if role == auth.AnyRole || auth.IsValidRole(role) {
				continue
			}
			return fmt.Errorf("라우트 %s %s 의 역할 %q 는 알 수 없는 이름이다", route.Method, route.Pattern, role)
		}
	}
	return nil
}

// New 는 의존성을 받아 App 을 만들고 라우트를 등록한다.
// 호출: cmd/wafermes/serve.go, 그리고 시험. 여기서는 네트워크를 열지 않는다.
func New(cfg config.Config, pool *pgxpool.Pool, clk clock.Clock, hub *sse.Hub, logger *slog.Logger) *App {
	a := &App{
		cfg:        cfg,
		pool:       pool,
		clk:        clk,
		hub:        hub,
		logger:     logger,
		auth:       auth.NewAuthenticator(pool, clk, logger),
		masterdata: masterdata.NewService(pool, clk, logger),
	}
	a.router = NewRouter(a.guardRoute)
	a.registerRoutes()

	if err := ValidateRoutePermissions(a.router.Routes()); err != nil {
		panic(err)
	}
	return a
}

// guardRoute 는 라우트에 권한 검사를 입힌다 (Router 가 등록할 때 부른다).
func (a *App) guardRoute(route Route, handler http.Handler) http.Handler {
	return a.auth.Require(route.Roles)(handler)
}

// registerRoutes 는 이 작업까지 만들어진 라우트를 등록한다.
// 라우트가 늘어나면 기능별 register… 함수로 나눈다.
func (a *App) registerRoutes() {
	// 상태 API 는 공개다 — 감시 도구가 로그인 없이 DB 상태를 볼 수 있어야 한다.
	a.router.Handle(Route{
		Method:  http.MethodGet,
		Pattern: "/api/v1/system/status",
		Handler: http.HandlerFunc(a.handleSystemStatus),
	})

	// 로그인은 공개, 나머지 인증 API 는 로그인한 누구나.
	a.router.Handle(Route{
		Method:  http.MethodPost,
		Pattern: "/api/v1/auth/login",
		Handler: http.HandlerFunc(a.handleLogin),
	})
	a.router.Handle(Route{
		Method:  http.MethodPost,
		Pattern: "/api/v1/auth/logout",
		Roles:   []string{auth.AnyRole},
		Handler: http.HandlerFunc(a.handleLogout),
	})
	a.router.Handle(Route{
		Method:  http.MethodGet,
		Pattern: "/api/v1/me",
		Roles:   []string{auth.AnyRole},
		Handler: http.HandlerFunc(a.handleMe),
	})

	// 이벤트 스트림도 로그인이 필요하다 — 업무 상태 변경이 흘러나가는 통로이기 때문이다.
	a.router.Handle(Route{
		Method:  http.MethodGet,
		Pattern: "/api/v1/events",
		Roles:   []string{auth.AnyRole},
		Handler: sse.Handle(a.hub),
	})

	// 기준정보 조회는 로그인한 누구나 볼 수 있다 — 작업자도 자기 다음 단계를 알아야 한다
	// (와이어프레임의 "모든 역할 조회"). 작성·승인 API 는 MVP 범위가 아니다.
	a.router.Handle(Route{
		Method:  http.MethodGet,
		Pattern: "/api/v1/routes/active",
		Roles:   []string{auth.AnyRole},
		Handler: http.HandlerFunc(a.masterdata.HandleActiveRoute),
	})
	a.router.Handle(Route{
		Method:  http.MethodGet,
		Pattern: "/api/v1/routes/{routeRevID}",
		Roles:   []string{auth.AnyRole},
		Handler: http.HandlerFunc(a.masterdata.HandleRoute),
	})
	a.router.Handle(Route{
		Method:  http.MethodGet,
		Pattern: "/api/v1/equipment",
		Roles:   []string{auth.AnyRole},
		Handler: http.HandlerFunc(a.masterdata.HandleEquipment),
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
// 순서는 바깥부터 RequestID → Recover → Logger → Resolve → 라우터다 —
// 패닉 로그와 오류 응답이 모두 같은 요청 ID 를 갖게 하려고 RequestID 를 가장 바깥에 둔다.
// Resolve 는 라우터 바로 앞이다: 거절은 라우트별 Require 가 하므로, 여기서는 행위자만 싣는다.
func (a *App) Handler() http.Handler {
	var handler http.Handler = a.router
	handler = a.auth.Resolve(handler)
	handler = httpx.Logger(a.logger)(handler)
	handler = httpx.Recover(a.logger)(handler)
	handler = httpx.RequestID(handler)
	return handler
}

// Routes 는 등록된 라우트 목록을 돌려준다 (권한 표 확인·시험용).
func (a *App) Routes() []Route {
	return a.router.Routes()
}
