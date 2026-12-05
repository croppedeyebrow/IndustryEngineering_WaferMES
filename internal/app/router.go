// 파일: internal/app/router.go
// 목적: 라우트를 메서드·경로·필요 역할과 함께 한 곳에 등록해, 권한 규칙이 코드에 흩어지지 않게 한다.
// 기능:
//   - Route: 메서드·경로·필요 역할·핸들러
//   - Guard: 라우트마다 권한 미들웨어를 입히는 함수
//   - Router, NewRouter: 표준 http.ServeMux 를 감싼 등록기
//   - Router.Handle: 라우트 등록 (등록할 때 권한 미들웨어를 입힌다)
//   - Router.Routes: 등록된 라우트 목록
//   - Router.HandleNotFound: 어디에도 맞지 않는 요청의 기본 응답 등록
// 연관:
//   - internal/app/doc.go — 패키지 문서 주석
//   - internal/app/app.go — 라우트를 등록하고 이 라우터를 미들웨어로 감싼다
//   - internal/app/system_handlers.go — 여기 등록되는 핸들러
//   - internal/app/system_handlers_test.go — 역할 기록·공개 라우트 시험
//   - internal/app/auth_handlers.go — 여기 등록되는 인증 핸들러
//   - internal/app/permission_test.go — 라우트 × 역할 전수 시험
//   - internal/platform/sse/handler.go — GET /api/v1/events 로 등록되는 핸들러
//   - internal/platform/auth/middleware.go — Roles 를 실제로 검사하는 Require
//   - internal/platform/auth/actor.go — AnyRole·역할 이름
//   - docs/ai-tasks/00-공통규칙.md — 3장 역할 이름 목록
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md (권한 적용은 W01-03)
//   - 요구사항: FR-SEC-02

package app

import (
	"net/http"
	"slices"
)

// Route 는 등록된 라우트 하나다.
// Roles 는 세 가지 뜻을 갖는다:
//   - 비어 있음: 공개 라우트. 공개 목록(PublicPatterns)에 있어야 하고, 없으면 기동 때 패닉한다.
//   - auth.AnyRole 하나: 로그인만 요구하고 역할은 보지 않는다.
//   - 역할 이름 목록: 그중 하나라도 가진 사람만 통과한다.
type Route struct {
	Method  string
	Pattern string
	Roles   []string
	Handler http.Handler
}

// Guard 는 라우트와 그 핸들러를 받아, 권한 검사가 입혀진 핸들러를 돌려준다.
// Router 가 등록할 때 반드시 부르므로, 라우트를 추가하면서 권한 미들웨어를 빼먹을 수 없다.
type Guard func(Route, http.Handler) http.Handler

// Router 는 표준 http.ServeMux 에 라우트 목록 기록을 더한 것이다.
// 외부 라우터 라이브러리를 쓰지 않는다 (00-공통규칙 1장).
type Router struct {
	mux    *http.ServeMux
	routes []Route
	guard  Guard
}

// NewRouter 는 빈 라우터를 만든다.
// 호출: internal/app 의 New. guard 는 등록되는 모든 라우트에 적용된다.
// nil 을 넘기면 권한 검사 없이 등록되므로, 실제 조립에서는 반드시 넘긴다 (시험에서만 nil).
func NewRouter(guard Guard) *Router {
	return &Router{mux: http.NewServeMux(), guard: guard}
}

// HandleNotFound 는 어떤 라우트에도 맞지 않는 요청을 받을 핸들러를 등록한다.
// 호출: internal/app 의 New. 표준 ServeMux 의 기본 404 는 text/plain 이라
// 00-공통규칙 3장의 problem+json 규약에서 벗어난다 — 화면이 모든 오류를 같은 방식으로 읽게 하려고 덮는다.
// W09-01 에서 화면 정적 파일을 embed 로 서비스하면 이 자리를 그쪽이 가져간다.
func (r *Router) HandleNotFound(handler http.Handler) {
	r.mux.Handle("/", handler)
}

// Handle 은 라우트를 등록한다.
// 호출: App 조립 코드. 같은 메서드·경로를 두 번 등록하면 ServeMux 가 패닉하므로 중복은 바로 드러난다.
func (r *Router) Handle(route Route) {
	r.routes = append(r.routes, route)

	handler := route.Handler
	if r.guard != nil {
		handler = r.guard(route, handler)
	}
	r.mux.Handle(route.Method+" "+route.Pattern, handler)
}

// Routes 는 등록된 라우트 사본을 돌려준다.
// 호출: 시험, 그리고 뒤 작업의 권한 표 출력.
func (r *Router) Routes() []Route {
	return slices.Clone(r.routes)
}

// ServeHTTP 는 요청을 등록된 핸들러로 넘긴다.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mux.ServeHTTP(w, req)
}
