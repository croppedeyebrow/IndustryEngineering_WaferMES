// 파일: internal/app/permission_test.go
// 목적: 등록된 모든 라우트 × 모든 역할을 전수로 돌려, 권한 설정이 선언한 대로만 통과하는지 확인한다.
// 기능:
//   - TestRoutes_PermissionMatrix: 라우트 × 역할 전수 — 허용 역할은 403 아님, 나머지는 403
//   - TestRoutes_NonPublicRequireAuthentication: 공개 라우트가 아니면 비로그인 401
//   - TestRoutes_PublicRoutesAreAllowlisted: Roles 가 빈 라우트는 공개 목록에 있어야 한다
//   - TestValidateRoutePermissions_RejectsUnlistedPublicRoute: 목록에 없는 공개 라우트는 오류
// 연관:
//   - internal/app/app.go — 검사 대상 (라우트 등록, 공개 목록, ValidateRoutePermissions)
//   - internal/app/router.go — 검사 대상 (Route.Roles, Router.Routes, 권한 미들웨어 적용)
//   - internal/platform/auth/middleware.go — 검사 대상 (Require)
//   - internal/platform/auth/actor.go — AllRoles, AnyRole
//   - internal/platform/testkit/login.go — 역할별 로그인 도우미
//   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
//   - 요구사항: FR-SEC-02

package app_test

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/app"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/auth"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/testkit"
)

// pathParam 은 "/api/v1/lots/{lotID}" 같은 패턴의 자리표를 찾는다.
var pathParam = regexp.MustCompile(`\{[^}]*\}`)

// concretePath 는 라우트 패턴을 실제로 보낼 수 있는 경로로 바꾼다.
// 권한 검사는 핸들러보다 앞에서 끝나므로, 자리표에 아무 값이나 넣어도 결과(403 여부)는 같다.
func concretePath(pattern string) string {
	return pathParam.ReplaceAllString(strings.TrimSuffix(pattern, "..."), "wm-permission-test")
}

// allows 는 라우트가 그 역할을 받아들이기로 선언했는지 본다.
func allows(route app.Route, role string) bool {
	if len(route.Roles) == 0 {
		return true // 공개 라우트
	}
	if slices.Contains(route.Roles, auth.AnyRole) {
		return true // 로그인한 누구나
	}
	return slices.Contains(route.Roles, role)
}

// sendAs 는 역할 하나로 로그인한 뒤 그 라우트에 요청을 보내고 상태 코드를 돌려준다.
// 라우트마다 새로 로그인한다 — 로그아웃 라우트가 세션을 지워도 다음 칸에 영향이 없게 하려고.
func (a authTest) sendAs(t *testing.T, role, method, pattern string) int {
	t.Helper()

	client, _ := testkit.LoginAs(t, a.pool, a.server, role)

	var body io.Reader
	if method != http.MethodGet {
		body = strings.NewReader(`{}`)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, a.server.URL+concretePath(pattern), body)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	res, err := client.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	return res.StatusCode
}

// TestRoutes_PermissionMatrix 는 수용 기준 5를 고정한다.
// 라우트가 늘어날 때마다 이 시험이 자동으로 같이 늘어나므로, 권한을 빼먹은 라우트가 조용히 지나가지 못한다.
func TestRoutes_PermissionMatrix(t *testing.T) {
	at := newAuthTest(t)

	routes := at.api.Routes()
	require.NotEmpty(t, routes)
	require.NotEmpty(t, auth.AllRoles)

	for _, route := range routes {
		for _, role := range auth.AllRoles {
			name := route.Method + " " + route.Pattern + " / " + role
			t.Run(name, func(t *testing.T) {
				status := at.sendAs(t, role, route.Method, route.Pattern)
				if allows(route, role) {
					require.NotEqual(t, http.StatusForbidden, status,
						"%s 는 %v 를 허용한다고 선언했다", route.Pattern, route.Roles)
					return
				}
				require.Equal(t, http.StatusForbidden, status,
					"%s 는 %v 만 허용한다고 선언했다", route.Pattern, route.Roles)
			})
		}
	}
}

// TestRoutes_NonPublicRequireAuthentication 은 공개 목록에 없는 라우트가 비로그인 요청을 401 로 막는지 본다.
func TestRoutes_NonPublicRequireAuthentication(t *testing.T) {
	at := newAuthTest(t)

	for _, route := range at.api.Routes() {
		if len(route.Roles) == 0 {
			continue
		}
		t.Run(route.Method+" "+route.Pattern, func(t *testing.T) {
			var body io.Reader
			if route.Method != http.MethodGet {
				body = strings.NewReader(`{}`)
			}
			req, err := http.NewRequestWithContext(context.Background(), route.Method, at.server.URL+concretePath(route.Pattern), body)
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			res, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			defer func() { _ = res.Body.Close() }()
			require.Equal(t, http.StatusUnauthorized, res.StatusCode)
		})
	}
}

// TestRoutes_PublicRoutesAreAllowlisted 는 Roles 를 적지 않은 라우트가 모두 공개 목록에 있는지 본다.
// 역할을 적는 것을 잊어 라우트가 조용히 공개되는 것이 가장 흔한 실수다.
func TestRoutes_PublicRoutesAreAllowlisted(t *testing.T) {
	at := newAuthTest(t)

	allowlist := app.PublicPatterns()
	require.Equal(t, []string{"/api/v1/auth/login", "/api/v1/system/status"}, allowlist,
		"공개 목록이 늘어나면 지시문서와 함께 의식적으로 늘린다")

	for _, route := range at.api.Routes() {
		if len(route.Roles) != 0 {
			continue
		}
		require.Contains(t, allowlist, route.Pattern)
	}
}

// TestValidateRoutePermissions_RejectsUnlistedPublicRoute 는 권한 설정 검사가
// 목록에 없는 공개 라우트를 잡아내는지 본다. 실제 기동에서는 이 오류가 패닉이 된다.
func TestValidateRoutePermissions_RejectsUnlistedPublicRoute(t *testing.T) {
	err := app.ValidateRoutePermissions([]app.Route{
		{Method: http.MethodGet, Pattern: "/api/v1/system/status"},
		{Method: http.MethodGet, Pattern: "/api/v1/me", Roles: []string{auth.AnyRole}},
	})
	require.NoError(t, err)

	err = app.ValidateRoutePermissions([]app.Route{
		{Method: http.MethodPost, Pattern: "/api/v1/lots/{lotID}/track-in"},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "/api/v1/lots/{lotID}/track-in")

	err = app.ValidateRoutePermissions([]app.Route{
		{Method: http.MethodGet, Pattern: "/api/v1/me", Roles: []string{"없는역할"}},
	})
	require.Error(t, err, "역할 이름 오타도 기동 때 잡아야 한다")
	require.Contains(t, err.Error(), "없는역할")
}
