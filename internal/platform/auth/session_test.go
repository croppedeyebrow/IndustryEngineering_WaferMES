// 파일: internal/platform/auth/session_test.go
// 목적: 세션 토큰 생성·조회·만료·로그아웃과 세션 캐시의 동작을 확인한다.
// 기능:
//   - TestNewSessionToken_RandomAndHashed: 토큰은 매번 다르고 DB 에는 해시만 들어간다
//   - TestLogin_CreatesSessionWithLifetime: 로그인은 시계 기준 8시간 세션을 만든다
//   - TestResolveSession_ExpiredSession_Fails: 만료된 세션은 거절
//   - TestResolveSession_CacheHitStillChecksExpiry: 캐시가 살아 있어도 만료는 다시 본다
//   - TestLogout_DeletesRowAndInvalidatesCache: 로그아웃은 행 삭제 + 캐시 무효
// 연관:
//   - internal/platform/auth/session.go — 검사 대상
//   - internal/platform/auth/password.go — 로그인에서 쓰는 해시 검증
//   - internal/platform/auth/actor.go — 돌려주는 Actor
//   - internal/platform/testkit/db.go — 실제 PostgreSQL
//   - internal/platform/clock/clock.go — Fake 시계
//   - db/queries/auth.sql — 세션 조회·생성·삭제 쿼리
//   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
//   - 요구사항: FR-SEC-02

package auth_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/auth"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/clock"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/testkit"
)

// newAuthenticator 는 Fake 시계를 쓰는 인증기와 풀을 만든다.
func newAuthenticator(t *testing.T) (*auth.Authenticator, *pgxpool.Pool, *clock.Fake) {
	t.Helper()

	pool := testkit.NewDB(t)
	clk := clock.NewFake(time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC))
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	return auth.NewAuthenticator(pool, clk, logger), pool, clk
}

// TestNewSessionToken_RandomAndHashed 는 토큰이 매번 다르고, 같은 토큰은 같은 해시가 되는지 본다.
func TestNewSessionToken_RandomAndHashed(t *testing.T) {
	first, firstHash, err := auth.NewSessionToken()
	require.NoError(t, err)
	second, secondHash, err := auth.NewSessionToken()
	require.NoError(t, err)

	require.NotEqual(t, first, second, "토큰이 겹치면 세션을 가로챌 수 있다")
	require.NotEqual(t, firstHash, secondHash)
	require.Len(t, firstHash, 32, "sha256 해시")
	require.Equal(t, firstHash, auth.HashSessionToken(first))
	require.NotContains(t, first, "=", "쿠키에 바로 담을 수 있는 base64url 이어야 한다")
}

// TestLogin_CreatesSessionWithLifetime 은 로그인이 시계 기준 8시간 세션을 만드는지 본다.
// 시간을 time.Now() 로 읽으면 Fake 시계로 만료를 시험할 수 없다 (CLAUDE.md 절대 규칙).
func TestLogin_CreatesSessionWithLifetime(t *testing.T) {
	authn, pool, clk := newAuthenticator(t)
	ctx := context.Background()
	testkit.CreateUser(t, pool, "op01", "작업자1", auth.RoleOperator)

	actor, token, err := authn.Login(ctx, "op01", testkit.LoginPassword)
	require.NoError(t, err)
	require.NotEmpty(t, token)
	require.Equal(t, "op01", actor.ID)
	require.Equal(t, auth.KindUser, actor.Kind)
	require.Equal(t, clk.Now().Add(auth.SessionLifetime), actor.ExpiresAt)

	var expiresAt time.Time
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT expires_at FROM sessions WHERE token_hash = $1`, auth.HashSessionToken(token),
	).Scan(&expiresAt))
	require.WithinDuration(t, clk.Now().Add(auth.SessionLifetime), expiresAt, time.Second)

	var stored int
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT count(*) FROM sessions WHERE token_hash = $1`, []byte(token),
	).Scan(&stored))
	require.Zero(t, stored, "DB 에는 평문 토큰이 남지 않아야 한다")
}

// TestLogin_WrongPassword_Fails 는 틀린 비밀번호로 세션이 만들어지지 않는지 본다.
func TestLogin_WrongPassword_Fails(t *testing.T) {
	authn, pool, _ := newAuthenticator(t)
	ctx := context.Background()
	testkit.CreateUser(t, pool, "op01", "작업자1", auth.RoleOperator)

	_, _, err := authn.Login(ctx, "op01", "틀림")
	require.Error(t, err)

	var count int
	require.NoError(t, pool.QueryRow(ctx, `SELECT count(*) FROM sessions`).Scan(&count))
	require.Zero(t, count)
}

// TestResolveSession_ExpiredSession_Fails 는 만료 시각을 지난 세션을 거절하는지 본다.
func TestResolveSession_ExpiredSession_Fails(t *testing.T) {
	authn, pool, clk := newAuthenticator(t)
	ctx := context.Background()
	testkit.CreateUser(t, pool, "op01", "작업자1", auth.RoleOperator)

	_, token, err := authn.Login(ctx, "op01", testkit.LoginPassword)
	require.NoError(t, err)

	_, err = authn.ResolveSession(ctx, token)
	require.NoError(t, err)

	clk.Advance(auth.SessionLifetime + time.Minute)
	_, err = authn.ResolveSession(ctx, token)
	require.Error(t, err)
}

// TestResolveSession_CacheHitStillChecksExpiry 는 캐시 적중에서도 만료를 다시 보는지 본다.
// 캐시 TTL(60초)보다 짧게 남은 세션을 넣고, 캐시가 아직 살아 있는 시점에 확인한다 —
// 만료를 캐시 적중 경로에서 보지 않으면 최대 60초 동안 죽은 세션이 통한다.
func TestResolveSession_CacheHitStillChecksExpiry(t *testing.T) {
	authn, pool, clk := newAuthenticator(t)
	ctx := context.Background()
	testkit.CreateUser(t, pool, "op01", "작업자1", auth.RoleOperator)

	token, hash, err := auth.NewSessionToken()
	require.NoError(t, err)
	shortLived := clk.Now().Add(30 * time.Second)
	_, err = pool.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		hash, "op01", shortLived)
	require.NoError(t, err)

	_, err = authn.ResolveSession(ctx, token) // 캐시를 채운다
	require.NoError(t, err)

	clk.Advance(40 * time.Second) // 세션은 만료, 캐시 TTL(60초)은 아직 살아 있다
	require.Less(t, 40*time.Second, auth.SessionCacheTTL, "이 시험의 전제")

	_, err = authn.ResolveSession(ctx, token)
	require.Error(t, err, "캐시에 남아 있어도 만료된 세션은 거절한다")
}

// TestLogout_DeletesRowAndInvalidatesCache 는 로그아웃이 DB 행과 캐시를 모두 지우는지 본다.
func TestLogout_DeletesRowAndInvalidatesCache(t *testing.T) {
	authn, pool, _ := newAuthenticator(t)
	ctx := context.Background()
	testkit.CreateUser(t, pool, "op01", "작업자1", auth.RoleOperator)

	_, token, err := authn.Login(ctx, "op01", testkit.LoginPassword)
	require.NoError(t, err)

	_, err = authn.ResolveSession(ctx, token) // 캐시를 채운다
	require.NoError(t, err)

	require.NoError(t, authn.Logout(ctx, token))

	var count int
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT count(*) FROM sessions WHERE token_hash = $1`, auth.HashSessionToken(token),
	).Scan(&count))
	require.Zero(t, count)

	_, err = authn.ResolveSession(ctx, token)
	require.Error(t, err, "시계를 돌리지 않았으므로 캐시를 지우지 않으면 통한다")
}
