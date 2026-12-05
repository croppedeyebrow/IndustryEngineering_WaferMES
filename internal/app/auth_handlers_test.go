// 파일: internal/app/auth_handlers_test.go
// 목적: 로그인·로그아웃·/me 의 수용 기준(쿠키 발급, 401 사유 숨김, 만료, 로그아웃 즉시 무효, 서비스 토큰 거절)을 고정한다.
// 기능:
//   - TestLogin_SetsCookieAndMeReturnsActor: 로그인 → 쿠키 → /me 가 사용자·역할을 돌려준다
//   - TestLogin_WrongPasswordAndUnknownUser_AreIndistinguishable: 둘 다 같은 401
//   - TestLogin_InactiveUser_Returns401: 비활성 사용자는 로그인 불가
//   - TestMe_WithoutCookie_Returns401: 쿠키 없으면 401 UNAUTHENTICATED
//   - TestMe_AfterLifetime_Returns401: 8시간 1분 뒤(Fake 시계) 401
//   - TestLogout_InvalidatesSessionEvenWithWarmCache: 로그아웃 직후 같은 쿠키 401
//   - TestServiceToken_RejectedOnPublicAPI: 서비스 토큰으로 /api/v1/me 는 401
//   - TestEvents_RequiresLogin: SSE 연결도 로그인 필요
// 연관:
//   - internal/app/auth_handlers.go — 검사 대상 (로그인·로그아웃·/me)
//   - internal/app/app.go — 라우트 등록과 권한 미들웨어 연결
//   - internal/platform/auth/middleware.go — 검사 대상 (인증·권한)
//   - internal/platform/auth/session.go — 검사 대상 (세션 생성·조회·만료·캐시)
//   - internal/platform/testkit/login.go — 사용자 생성·로그인 도우미
//   - internal/platform/clock/clock.go — Fake 시계로 만료 확인
//   - db/migrations/0002_auth.up.sql — users·sessions·service_token
//   - web/src/features/auth/LoginPage.tsx — 같은 API 를 쓰는 화면
//   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
//   - 요구사항: FR-SEC-02

package app_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/app"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/config"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/auth"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/clock"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/sse"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/testkit"
)

// authTest 는 인증 시험 한 건이 쓰는 묶음이다.
type authTest struct {
	pool   *pgxpool.Pool
	clk    *clock.Fake
	server *httptest.Server
	api    *app.App
}

// newAuthTest 는 Fake 시계를 쓰는 서버를 띄운다.
// Fake 시계라야 '8시간 1분 뒤'를 기다리지 않고 확인할 수 있다.
func newAuthTest(t *testing.T) authTest {
	t.Helper()

	pool := testkit.NewDB(t)
	clk := clock.NewFake(time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC))
	hub := sse.NewHub(clk, time.Hour)
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	cfg := config.Config{Addr: ":0", LogLevel: "info", Version: "test"}

	application := app.New(cfg, pool, clk, hub, logger)
	server := httptest.NewServer(application.Handler())
	t.Cleanup(server.Close)

	return authTest{pool: pool, clk: clk, server: server, api: application}
}

// get 은 쿠키를 들고 GET 요청을 보낸다.
func (a authTest) get(t *testing.T, client *http.Client, path string) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, a.server.URL+path, nil)
	require.NoError(t, err)
	res, err := client.Do(req)
	require.NoError(t, err)
	return res
}

// postJSON 은 JSON 본문으로 POST 요청을 보낸다.
func (a authTest) postJSON(t *testing.T, client *http.Client, path, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, a.server.URL+path, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	require.NoError(t, err)
	return res
}

// problemCode 는 problem+json 응답의 code 를 읽는다.
func problemCode(t *testing.T, res *http.Response) string {
	t.Helper()
	defer func() { _ = res.Body.Close() }()
	require.Equal(t, "application/problem+json", res.Header.Get("Content-Type"))
	var body struct {
		Code string `json:"code"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&body))
	return body.Code
}

// TestLogin_SetsCookieAndMeReturnsActor 는 수용 기준 1을 고정한다:
// 로그인하면 쿠키가 내려오고 그 쿠키로 /me 가 사용자와 역할을 돌려준다.
func TestLogin_SetsCookieAndMeReturnsActor(t *testing.T) {
	at := newAuthTest(t)
	testkit.CreateUser(t, at.pool, "op01", "작업자1", auth.RoleOperator)

	// 쿠키 저장소가 있는 클라이언트로 로그인하면, 뒤이은 요청이 쿠키를 그대로 들고 간다 (브라우저와 같다).
	client := testkit.CookieClient(t)
	res := at.postJSON(t, client, "/api/v1/auth/login", `{"user_id":"op01","password":"`+testkit.LoginPassword+`"}`)
	defer func() { _ = res.Body.Close() }()
	require.Equal(t, http.StatusOK, res.StatusCode)

	var cookie *http.Cookie
	for _, c := range res.Cookies() {
		if c.Name == auth.CookieName {
			cookie = c
		}
	}
	require.NotNil(t, cookie, "세션 쿠키 %s 가 내려와야 한다", auth.CookieName)
	require.True(t, cookie.HttpOnly, "HttpOnly 여야 자바스크립트가 못 읽는다")
	require.Equal(t, http.SameSiteStrictMode, cookie.SameSite)
	require.Equal(t, "/", cookie.Path)
	require.NotEmpty(t, cookie.Value)

	meRes := at.get(t, client, "/api/v1/me")
	defer func() { _ = meRes.Body.Close() }()
	require.Equal(t, http.StatusOK, meRes.StatusCode)

	var me struct {
		UserID      string   `json:"user_id"`
		DisplayName string   `json:"display_name"`
		Roles       []string `json:"roles"`
	}
	require.NoError(t, json.NewDecoder(meRes.Body).Decode(&me))
	require.Equal(t, "op01", me.UserID)
	require.Equal(t, "작업자1", me.DisplayName)
	require.Equal(t, []string{auth.RoleOperator}, me.Roles)
}

// TestLogin_WrongPasswordAndUnknownUser_AreIndistinguishable 는 수용 기준 2의 앞쪽을 고정한다.
// 사용자 없음과 비밀번호 틀림을 구별할 수 있으면 사용자 이름을 캐낼 수 있다.
func TestLogin_WrongPasswordAndUnknownUser_AreIndistinguishable(t *testing.T) {
	at := newAuthTest(t)
	testkit.CreateUser(t, at.pool, "op01", "작업자1", auth.RoleOperator)

	wrong := at.postJSON(t, &http.Client{}, "/api/v1/auth/login", `{"user_id":"op01","password":"틀린비밀번호"}`)
	require.Equal(t, http.StatusUnauthorized, wrong.StatusCode)
	require.Empty(t, wrong.Cookies(), "실패하면 쿠키를 주지 않는다")
	wrongCode := problemCode(t, wrong)

	unknown := at.postJSON(t, &http.Client{}, "/api/v1/auth/login", `{"user_id":"없는사람","password":"`+testkit.LoginPassword+`"}`)
	require.Equal(t, http.StatusUnauthorized, unknown.StatusCode)
	unknownCode := problemCode(t, unknown)

	require.Equal(t, wrongCode, unknownCode, "두 실패가 같은 사유 코드여야 한다")
	require.Equal(t, apperr.CodeUnauthenticated, wrongCode)
}

// TestLogin_InactiveUser_Returns401 은 계정을 끈 사용자가 로그인하지 못하는지 본다.
func TestLogin_InactiveUser_Returns401(t *testing.T) {
	at := newAuthTest(t)
	testkit.CreateUser(t, at.pool, "op01", "작업자1", auth.RoleOperator)
	_, err := at.pool.Exec(context.Background(), `UPDATE users SET active = false WHERE id = $1`, "op01")
	require.NoError(t, err)

	res := at.postJSON(t, &http.Client{}, "/api/v1/auth/login", `{"user_id":"op01","password":"`+testkit.LoginPassword+`"}`)
	require.Equal(t, http.StatusUnauthorized, res.StatusCode)
	require.Equal(t, apperr.CodeUnauthenticated, problemCode(t, res))
}

// TestMe_WithoutCookie_Returns401 은 인증이 없을 때의 코드가 403 이 아니라 401 인지 본다.
func TestMe_WithoutCookie_Returns401(t *testing.T) {
	at := newAuthTest(t)

	res := at.get(t, &http.Client{}, "/api/v1/me")
	require.Equal(t, http.StatusUnauthorized, res.StatusCode)
	require.Equal(t, apperr.CodeUnauthenticated, problemCode(t, res))
}

// TestMe_AfterLifetime_Returns401 은 수용 기준 2의 뒤쪽을 고정한다:
// 8시간 1분 뒤에는 같은 쿠키가 통하지 않는다.
func TestMe_AfterLifetime_Returns401(t *testing.T) {
	at := newAuthTest(t)
	client, _ := testkit.LoginAs(t, at.pool, at.server, auth.RoleOperator)

	before := at.get(t, client, "/api/v1/me")
	require.Equal(t, http.StatusOK, before.StatusCode)
	_ = before.Body.Close()

	at.clk.Advance(auth.SessionLifetime + time.Minute)

	after := at.get(t, client, "/api/v1/me")
	require.Equal(t, http.StatusUnauthorized, after.StatusCode)
	require.Equal(t, apperr.CodeUnauthenticated, problemCode(t, after))
}

// TestLogout_InvalidatesSessionEvenWithWarmCache 는 수용 기준 3을 고정한다.
// 먼저 /me 를 불러 세션 캐시를 채운 뒤 로그아웃하므로, 캐시 무효화를 빼먹으면 이 시험이 깨진다.
// 시계를 돌리지 않아 캐시 TTL(60초)은 아직 살아 있다.
func TestLogout_InvalidatesSessionEvenWithWarmCache(t *testing.T) {
	at := newAuthTest(t)
	client, _ := testkit.LoginAs(t, at.pool, at.server, auth.RoleOperator)

	warm := at.get(t, client, "/api/v1/me")
	require.Equal(t, http.StatusOK, warm.StatusCode)
	_ = warm.Body.Close()

	out := at.postJSON(t, client, "/api/v1/auth/logout", `{}`)
	require.Equal(t, http.StatusNoContent, out.StatusCode)
	_ = out.Body.Close()

	after := at.get(t, client, "/api/v1/me")
	require.Equal(t, http.StatusUnauthorized, after.StatusCode, "캐시가 남아 있어도 통하지 않아야 한다")
	require.Equal(t, apperr.CodeUnauthenticated, problemCode(t, after))
}

// TestServiceToken_RejectedOnPublicAPI 는 수용 기준 4를 고정한다:
// 서비스 토큰은 /internal/v1/ 전용이라 /api/v1/me 에서는 통하지 않는다.
func TestServiceToken_RejectedOnPublicAPI(t *testing.T) {
	at := newAuthTest(t)
	token := testkit.CreateServiceToken(t, at.pool, "sim01", auth.RoleEquipmentService)

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, at.server.URL+"/api/v1/me", nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	require.Equal(t, http.StatusUnauthorized, res.StatusCode)
	require.Equal(t, apperr.CodeUnauthenticated, problemCode(t, res))
}

// TestEvents_RequiresLogin 은 수용 기준 6을 고정한다: SSE 연결도 로그인이 필요하다.
func TestEvents_RequiresLogin(t *testing.T) {
	at := newAuthTest(t)

	anonymous := at.get(t, &http.Client{}, "/api/v1/events")
	require.Equal(t, http.StatusUnauthorized, anonymous.StatusCode)
	require.Equal(t, apperr.CodeUnauthenticated, problemCode(t, anonymous))

	client, _ := testkit.LoginAs(t, at.pool, at.server, auth.RoleOperator)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, at.server.URL+"/api/v1/events", nil)
	require.NoError(t, err)
	res, err := client.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	require.Equal(t, http.StatusOK, res.StatusCode, "로그인했으면 붙을 수 있다")
	require.Equal(t, "text/event-stream", res.Header.Get("Content-Type"))
}
