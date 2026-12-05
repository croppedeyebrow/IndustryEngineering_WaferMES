// 파일: internal/app/auth_handlers.go
// 목적: 로그인·로그아웃·내 정보 API 를 HTTP 경계에서만 다루고, 판단은 auth 패키지에 맡긴다.
// 기능:
//   - loginRequest, meResponse: 요청·응답 본문
//   - App.handleLogin: POST /api/v1/auth/login
//   - App.handleLogout: POST /api/v1/auth/logout
//   - App.handleMe: GET /api/v1/me
// 연관:
//   - internal/app/app.go — 이 핸들러를 라우트로 등록한다
//   - internal/app/router.go — Route.Roles 선언
//   - internal/app/auth_handlers_test.go — 수용 기준 시험
//   - internal/platform/auth/session.go — Login·Logout·쿠키 설정
//   - internal/platform/auth/actor.go — FromContext
//   - internal/platform/httpx/decode.go — 요청 본문 읽기
//   - internal/platform/httpx/response.go — WriteJSON·WriteProblem
//   - internal/platform/apperr/apperr.go — Validation·Unauthenticated
//   - internal/config/config.go — CookieSecure
//   - web/src/features/auth/api.ts — 이 API 를 부르는 화면
//   - web/src/features/auth/LoginPage.tsx — 로그인 화면
//   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
//   - 요구사항: FR-SEC-02

package app

import (
	"net/http"
	"strings"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/auth"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/httpx"
)

// loginRequest 는 로그인 요청 본문이다.
type loginRequest struct {
	UserID   string `json:"user_id"`
	Password string `json:"password"`
}

// meResponse 는 로그인한 사용자를 화면에 알려 주는 본문이다.
// 역할을 그대로 내려주는 이유는, 화면이 메뉴를 역할로 가리기 때문이다.
// 가리는 것은 편의일 뿐이고 실제 차단은 서버의 라우트 권한이 한다.
type meResponse struct {
	UserID      string   `json:"user_id"`
	DisplayName string   `json:"display_name"`
	Roles       []string `json:"roles"`
}

// handleLogin 은 아이디·비밀번호를 확인하고 세션 쿠키를 내려준다.
// 공개 라우트다 (Roles 없음, 공개 목록에 등재).
// 실패는 사용자 없음·비밀번호 틀림·계정 꺼짐을 구별하지 않고 모두 401 UNAUTHENTICATED 다.
//
// 멱등키를 쓰지 않는 유일한 쓰기 API 다 — 멱등성 기반은 W02-02 에서 들어오고,
// 로그인을 두 번 보내면 세션이 하나 더 생길 뿐 업무 상태는 바뀌지 않는다.
func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.DecodeJSON[loginRequest](r)
	if err != nil {
		httpx.WriteProblem(w, r, err)
		return
	}

	userID := strings.TrimSpace(body.UserID)
	if userID == "" || body.Password == "" {
		httpx.WriteProblem(w, r, apperr.Validation("아이디와 비밀번호를 모두 보내야 합니다"))
		return
	}

	actor, token, err := a.auth.Login(r.Context(), userID, body.Password)
	if err != nil {
		httpx.WriteProblem(w, r, err)
		return
	}

	auth.SetSessionCookie(w, token, a.cfg.CookieSecure)
	httpx.WriteJSON(w, r, http.StatusOK, meResponse{
		UserID:      actor.ID,
		DisplayName: actor.DisplayName,
		Roles:       actor.Roles,
	})
}

// handleLogout 은 세션을 지우고 쿠키를 비운다 (로그인한 누구나).
// 쿠키가 없어도 204 다 — 같은 요청을 두 번 보내도 결과가 같아야 한다.
func (a *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(auth.CookieName); err == nil {
		if err := a.auth.Logout(r.Context(), cookie.Value); err != nil {
			httpx.WriteProblem(w, r, err)
			return
		}
	}

	auth.ClearSessionCookie(w, a.cfg.CookieSecure)
	w.WriteHeader(http.StatusNoContent)
}

// handleMe 는 지금 로그인한 사용자를 돌려준다 (로그인한 누구나).
// 화면은 이 응답으로 로그인 여부를 판단하고 메뉴를 고른다.
func (a *App) handleMe(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.FromContext(r.Context())
	if !ok {
		// Require 가 이미 막으므로 여기까지 오지 않는다. 라우트 설정이 바뀌어도 새지 않게 두는 안전망이다.
		httpx.WriteProblem(w, r, apperr.Unauthenticated())
		return
	}

	httpx.WriteJSON(w, r, http.StatusOK, meResponse{
		UserID:      actor.ID,
		DisplayName: actor.DisplayName,
		Roles:       actor.Roles,
	})
}
