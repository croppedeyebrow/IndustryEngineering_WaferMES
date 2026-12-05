// 파일: internal/platform/auth/middleware_test.go
// 목적: 인증 미들웨어가 쿠키·서비스 토큰을 경로 규칙에 맞게만 받아들이고, 역할을 정확히 검사하는지 확인한다.
// 기능:
//   - TestRequire_MatchingRolePasses: 허용 역할은 통과
//   - TestRequire_WrongRoleReturns403: 다른 역할은 403 PERMISSION_DENIED
//   - TestRequire_AnyRoleAcceptsAnyLoggedInUser: AnyRole 은 로그인만 보면 통과
//   - TestRequire_NoRolesIsPublic: Roles 가 비면 인증 없이 통과
//   - TestResolve_SessionCookieRejectedOnInternalPath: /internal/v1 은 쿠키를 받지 않는다
//   - TestResolve_ServiceTokenAcceptedOnInternalPath: /internal/v1 은 Bearer 만 받는다
//   - TestResolve_InactiveServiceTokenRejected: 끈 서비스 토큰은 거절
// 연관:
//   - internal/platform/auth/middleware.go — 검사 대상
//   - internal/platform/auth/actor.go — Actor, AnyRole, 역할 이름
//   - internal/platform/auth/session.go — 세션 조회
//   - internal/platform/httpx/response.go — 401·403 problem+json
//   - internal/platform/apperr/apperr.go — UNAUTHENTICATED·PERMISSION_DENIED 코드
//   - internal/app/permission_test.go — 라우트 단위 전수 시험
//   - internal/platform/testkit/login.go — 사용자·서비스 토큰 생성
//   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
//   - 요구사항: FR-SEC-02

package auth_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/auth"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/testkit"
)

// echoActor 는 통과한 요청의 Actor 를 그대로 돌려주는 핸들러다.
func echoActor() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor, ok := auth.FromContext(r.Context())
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"authenticated": ok,
			"id":            actor.ID,
			"kind":          string(actor.Kind),
			"roles":         actor.Roles,
		})
	})
}

// serve 는 Resolve → Require → echoActor 사슬에 요청 하나를 흘린다.
func serve(t *testing.T, authn *auth.Authenticator, roles []string, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	handler := authn.Resolve(authn.Require(roles)(echoActor()))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

// problemCodeOf 는 problem+json 응답의 code 를 읽는다.
func problemCodeOf(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	require.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
	var body struct {
		Code string `json:"code"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	return body.Code
}

// sessionCookieFor 는 사용자를 만들고 로그인해 쿠키를 돌려준다.
func sessionCookieFor(t *testing.T, authn *auth.Authenticator, pool *pgxpool.Pool, userID string, roles ...string) *http.Cookie {
	t.Helper()
	testkit.CreateUser(t, pool, userID, userID+" 표시이름", roles...)
	_, token, err := authn.Login(context.Background(), userID, testkit.LoginPassword)
	require.NoError(t, err)
	return &http.Cookie{Name: auth.CookieName, Value: token}
}

// TestRequire_MatchingRolePasses 는 허용 역할이 통과하는지 본다.
func TestRequire_MatchingRolePasses(t *testing.T) {
	authn, pool, _ := newAuthenticator(t)
	cookie := sessionCookieFor(t, authn, pool, "pm01", auth.RoleProductionManager)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/x", nil)
	req.AddCookie(cookie)
	rec := serve(t, authn, []string{auth.RoleProductionManager, auth.RoleOperator}, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"id":"pm01"`)
	require.Contains(t, rec.Body.String(), `"kind":"USER"`)
}

// TestRequire_WrongRoleReturns403 은 선언하지 않은 역할이 403 으로 막히는지 본다.
// 인증은 됐으나 권한이 없는 경우라 401 이 아니라 403 이다 (지시문서 '상세 명세').
func TestRequire_WrongRoleReturns403(t *testing.T) {
	authn, pool, _ := newAuthenticator(t)
	cookie := sessionCookieFor(t, authn, pool, "op01", auth.RoleOperator)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/x", nil)
	req.AddCookie(cookie)
	rec := serve(t, authn, []string{auth.RoleQualityApprover}, req)

	require.Equal(t, http.StatusForbidden, rec.Code)
	require.Equal(t, apperr.CodePermissionDenied, problemCodeOf(t, rec))
}

// TestRequire_AnyRoleAcceptsAnyLoggedInUser 는 AnyRole 센티널이 역할을 보지 않고 로그인만 보는지 본다.
func TestRequire_AnyRoleAcceptsAnyLoggedInUser(t *testing.T) {
	authn, pool, _ := newAuthenticator(t)
	cookie := sessionCookieFor(t, authn, pool, "aud01", auth.RoleAuditor)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/x", nil)
	req.AddCookie(cookie)
	require.Equal(t, http.StatusOK, serve(t, authn, []string{auth.AnyRole}, req).Code)

	anonymous := httptest.NewRequest(http.MethodGet, "/api/v1/x", nil)
	rec := serve(t, authn, []string{auth.AnyRole}, anonymous)
	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.Equal(t, apperr.CodeUnauthenticated, problemCodeOf(t, rec))
}

// TestRequire_NoRolesIsPublic 은 Roles 가 빈 라우트가 인증 없이 통과하는지 본다.
func TestRequire_NoRolesIsPublic(t *testing.T) {
	authn, _, _ := newAuthenticator(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/system/status", nil)
	rec := serve(t, authn, nil, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"authenticated":false`)
}

// TestResolve_SessionCookieRejectedOnInternalPath 는 /internal/v1 이 사람 세션을 받지 않는지 본다.
// 내부 API 는 장비·시뮬레이터용이라, 브라우저 쿠키가 실수로 통하면 CSRF 표면이 생긴다.
func TestResolve_SessionCookieRejectedOnInternalPath(t *testing.T) {
	authn, pool, _ := newAuthenticator(t)
	cookie := sessionCookieFor(t, authn, pool, "op01", auth.RoleOperator)

	req := httptest.NewRequest(http.MethodPost, "/internal/v1/x", nil)
	req.AddCookie(cookie)
	rec := serve(t, authn, []string{auth.RoleOperator}, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.Equal(t, apperr.CodeUnauthenticated, problemCodeOf(t, rec))
}

// TestResolve_ServiceTokenAcceptedOnInternalPath 는 /internal/v1 에서 Bearer 토큰이 통하는지 본다.
func TestResolve_ServiceTokenAcceptedOnInternalPath(t *testing.T) {
	authn, pool, _ := newAuthenticator(t)
	token := testkit.CreateServiceToken(t, pool, "sim01", auth.RoleEquipmentService)

	req := httptest.NewRequest(http.MethodPost, "/internal/v1/x", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := serve(t, authn, []string{auth.RoleEquipmentService}, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"kind":"SERVICE"`)
	require.Contains(t, rec.Body.String(), `"id":"sim01"`)
}

// TestResolve_InactiveServiceTokenRejected 는 끈 서비스 토큰이 거절되는지 본다.
func TestResolve_InactiveServiceTokenRejected(t *testing.T) {
	authn, pool, _ := newAuthenticator(t)
	token := testkit.CreateServiceToken(t, pool, "sim01", auth.RoleEquipmentService)
	_, err := pool.Exec(context.Background(), `UPDATE service_token SET active = false WHERE id = $1`, "sim01")
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/internal/v1/x", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := serve(t, authn, []string{auth.RoleEquipmentService}, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.Equal(t, apperr.CodeUnauthenticated, problemCodeOf(t, rec))
}
