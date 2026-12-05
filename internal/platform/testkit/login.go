// 파일: internal/platform/testkit/login.go
// 목적: 시험이 사용자·서비스 토큰을 만들고 로그인한 클라이언트를 한 줄로 얻게 한다.
// 기능:
//   - LoginPassword: 시험용 사용자의 공통 비밀번호
//   - CreateUser: 역할을 가진 사용자 한 명 등록
//   - CreateServiceToken: 서비스 토큰 등록 (평문 토큰을 돌려준다)
//   - CookieClient: 쿠키 저장소가 붙은 http.Client
//   - Login: 이미 있는 사용자로 로그인
//   - LoginAs: 역할을 가진 사용자를 만들고 로그인
// 연관:
//   - internal/platform/testkit/doc.go — 패키지 문서 주석
//   - internal/platform/testkit/db.go — 시험 데이터베이스
//   - internal/platform/auth/password.go — 비밀번호 해시
//   - internal/platform/auth/session.go — 토큰 해시
//   - internal/platform/auth/middleware_test.go — 사용자·서비스 토큰 사용처
//   - internal/app/auth_handlers_test.go — 로그인 사용처
//   - internal/app/permission_test.go — 역할별 로그인 사용처
//   - db/migrations/0002_auth.up.sql — users·service_token 표
//   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
//   - 요구사항: FR-SEC-02

package testkit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/auth"
)

// LoginPassword 는 시험용 사용자가 모두 쓰는 비밀번호다.
// 시험 안에서만 쓰이고 시드·배포 경로에는 나타나지 않는다.
const LoginPassword = "wafermes-시험용-비밀번호"

// CreateUser 는 역할을 가진 사용자 한 명을 넣는다 (비밀번호는 LoginPassword).
// 호출: 인증·권한 시험. 같은 id 로 다시 부르면 덮어쓴다.
func CreateUser(t *testing.T, pool *pgxpool.Pool, userID, displayName string, roles ...string) {
	t.Helper()

	if len(roles) == 0 {
		t.Fatalf("사용자 %s 에게 역할이 하나도 없다", userID)
	}
	hash, err := auth.Hash(LoginPassword)
	if err != nil {
		t.Fatalf("비밀번호를 해시할 수 없다: %v", err)
	}

	_, err = pool.Exec(context.Background(), `
		INSERT INTO users (id, display_name, password_hash, roles, active)
		VALUES ($1, $2, $3, $4::text[], true)
		ON CONFLICT (id) DO UPDATE
		SET display_name = excluded.display_name,
		    password_hash = excluded.password_hash,
		    roles = excluded.roles,
		    active = true`,
		userID, displayName, hash, roles)
	if err != nil {
		t.Fatalf("시험용 사용자 %s 를 넣을 수 없다: %v", userID, err)
	}
}

// CreateServiceToken 은 서비스 토큰을 넣고 평문 토큰을 돌려준다.
// 호출: 내부 API·서비스 토큰 거절 시험.
func CreateServiceToken(t *testing.T, pool *pgxpool.Pool, tokenID string, roles ...string) string {
	t.Helper()

	token, hash, err := auth.NewSessionToken()
	if err != nil {
		t.Fatalf("서비스 토큰을 만들 수 없다: %v", err)
	}

	_, err = pool.Exec(context.Background(), `
		INSERT INTO service_token (id, token_hash, roles, active)
		VALUES ($1, $2, $3::text[], true)
		ON CONFLICT (id) DO UPDATE
		SET token_hash = excluded.token_hash,
		    roles = excluded.roles,
		    active = true`,
		tokenID, hash, roles)
	if err != nil {
		t.Fatalf("시험용 서비스 토큰 %s 를 넣을 수 없다: %v", tokenID, err)
	}
	return token
}

// CookieClient 는 쿠키 저장소가 붙은 클라이언트를 만든다 (브라우저처럼 쿠키를 들고 다닌다).
// 호출: 로그인 시험. 자동 리다이렉트는 그대로 둔다 — API 는 리다이렉트를 쓰지 않는다.
func CookieClient(t *testing.T) *http.Client {
	t.Helper()

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("쿠키 저장소를 만들 수 없다: %v", err)
	}
	return &http.Client{Jar: jar}
}

// Login 은 이미 있는 사용자로 로그인한 클라이언트를 돌려준다 (비밀번호는 LoginPassword).
// 호출: 같은 사용자로 여러 번 로그인해야 하는 시험 (권한 전수 시험).
func Login(t *testing.T, server *httptest.Server, userID string) *http.Client {
	t.Helper()

	client := CookieClient(t)
	body, err := json.Marshal(map[string]string{"user_id": userID, "password": LoginPassword})
	if err != nil {
		t.Fatalf("로그인 본문을 만들 수 없다: %v", err)
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost,
		server.URL+"/api/v1/auth/login", strings.NewReader(string(body)))
	if err != nil {
		t.Fatalf("로그인 요청을 만들 수 없다: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("로그인 요청이 실패했다: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("로그인이 %d 로 실패했다 (사용자 %s)", res.StatusCode, userID)
	}
	return client
}

// LoginAs 는 역할을 가진 사용자를 만들고 로그인한 클라이언트와 그 사용자 id 를 돌려준다.
// 호출: 인증·권한 시험. 역할마다 id 가 달라지므로 한 시험 안에서 여러 역할을 써도 섞이지 않는다.
func LoginAs(t *testing.T, pool *pgxpool.Pool, server *httptest.Server, roles ...string) (*http.Client, string) {
	t.Helper()

	userID := userIDFor(roles)
	CreateUser(t, pool, userID, userID+" 표시이름", roles...)
	return Login(t, server, userID), userID
}

// userIDFor 는 역할 목록에서 읽기 쉬운 사용자 id 를 만든다.
func userIDFor(roles []string) string {
	if len(roles) == 0 {
		return "wm-norole"
	}
	return fmt.Sprintf("wm-%s", strings.ToLower(strings.Join(roles, "-")))
}
