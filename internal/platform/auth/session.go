// 파일: internal/platform/auth/session.go
// 목적: 로그인 성공을 세션 하나로 바꾸고, 쿠키 토큰에서 행위자를 되찾고, 로그아웃으로 즉시 끊는다.
// 기능:
//   - CookieName, SessionLifetime, SessionCacheTTL: 세션 규약 상수
//   - NewSessionToken, HashSessionToken: 토큰 생성·해시
//   - SetSessionCookie, ClearSessionCookie: 쿠키 설정·삭제
//   - Authenticator, NewAuthenticator: 세션 조회에 필요한 것 묶음 (DB·시계·캐시)
//   - Authenticator.Login: 비밀번호 검증 + 세션 생성
//   - Authenticator.Logout: 세션 삭제 + 캐시 무효화
//   - Authenticator.ResolveSession: 쿠키 토큰 → Actor (만료 검사 포함)
//   - Authenticator.DeleteExpiredSessions: 만료 세션 청소
// 연관:
//   - internal/platform/auth/doc.go — 패키지 문서 주석
//   - internal/platform/auth/password.go — Verify
//   - internal/platform/auth/actor.go — Actor·Kind
//   - internal/platform/auth/middleware.go — ResolveSession 을 부르는 미들웨어
//   - internal/platform/auth/session_test.go — 생성·만료·캐시·로그아웃 시험
//   - internal/app/auth_handlers.go — Login·Logout 을 부르는 핸들러
//   - internal/seed/apply.go — 시드가 NewSessionToken 으로 서비스 토큰을 만든다
//   - cmd/wafermes/user.go — user token 명령이 같은 방식으로 토큰을 만든다
//   - internal/platform/db/tx.go — InTx (세션 INSERT)
//   - internal/platform/db/gen/auth.sql.go — 생성된 쿼리
//   - internal/platform/cache/cache.go — 세션 캐시
//   - internal/platform/clock/clock.go — 만료 판단 시각
//   - internal/platform/apperr/apperr.go — Unauthenticated
//   - db/queries/auth.sql — 쿼리 원본
//   - docs/ai-tasks/01-아키텍처.md — 3장 서버 캐시 표 (session, 60초)
//   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
//   - 요구사항: FR-SEC-02

package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/cache"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/clock"
	platformdb "github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/db"
	dbgen "github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/db/gen"
)

const (
	// CookieName 은 세션 쿠키 이름이다.
	CookieName = "wm_session"
	// SessionLifetime 은 세션 수명이다. 교대 한 번(8시간)을 넘기지 않게 잡았다.
	SessionLifetime = 8 * time.Hour
	// SessionCacheTTL 은 세션 캐시 수명이다. 매 요청마다 DB 를 때리지 않기 위한 값이고,
	// 이 시간 동안 "DB 에서 지워졌는데 캐시에 남은" 창이 생기므로 로그아웃은 캐시도 직접 지운다.
	SessionCacheTTL = 60 * time.Second
	// sessionTokenBytes 는 쿠키 토큰의 바이트 수다 (base64url 로 43자).
	sessionTokenBytes = 32
	// sessionCacheName 은 상태 API 에 보이는 캐시 이름이다.
	sessionCacheName = "session"
)

// NewSessionToken 은 새 세션 토큰과 그 해시를 만든다.
// 호출: Authenticator.Login. 평문은 쿠키로만 나가고, 해시만 DB 에 저장한다 —
// DB 가 새더라도 그 값으로 쓸 수 있는 쿠키를 만들 수 없게 하기 위해서다.
func NewSessionToken() (plain string, hash []byte, err error) {
	raw := make([]byte, sessionTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, fmt.Errorf("세션 토큰을 만들 수 없다: %w", err)
	}
	plain = base64.RawURLEncoding.EncodeToString(raw)
	return plain, HashSessionToken(plain), nil
}

// HashSessionToken 은 평문 토큰의 sha256 을 돌려준다 (DB 조회 키).
// 호출: 세션 조회·삭제. 비밀번호와 달리 솔트를 쓰지 않는다 —
// 토큰 자체가 32바이트 난수라 사전 공격의 대상이 아니고, 조회에 쓰려면 결정적이어야 한다.
func HashSessionToken(plain string) []byte {
	sum := sha256.Sum256([]byte(plain))
	return sum[:]
}

// SetSessionCookie 는 세션 쿠키를 응답에 싣는다.
// 호출: 로그인 핸들러. HttpOnly 로 자바스크립트가 못 읽게 하고, SameSite=Strict 로
// 다른 사이트에서 온 요청에 쿠키가 실리지 않게 한다 (CSRF 토큰을 따로 두지 않는 근거).
// secure 는 설정(WAFERMES_COOKIE_SECURE)에서 온다 — 개발은 http 라 끄고, 배포는 켠다.
func SetSessionCookie(w http.ResponseWriter, token string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(SessionLifetime.Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
	})
}

// ClearSessionCookie 는 세션 쿠키를 지운다.
// 호출: 로그아웃 핸들러. 쿠키만 지우고 끝내지 않는다 — 서버 쪽 세션도 함께 지운다.
func ClearSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
	})
}

// Authenticator 는 요청에서 행위자를 알아내는 데 필요한 것을 들고 있다.
// 캐시를 인스턴스마다 하나씩 두는 이유는, 시험이 Fake 시계로 만료를 다루는 동안
// 다른 시험의 캐시와 섞이지 않게 하기 위해서다.
type Authenticator struct {
	pool     *pgxpool.Pool
	clk      clock.Clock
	logger   *slog.Logger
	sessions *cache.Cache[string, Actor]
}

// NewAuthenticator 는 인증기를 만든다.
// 호출: internal/app 의 New, 그리고 시험.
func NewAuthenticator(pool *pgxpool.Pool, clk clock.Clock, logger *slog.Logger) *Authenticator {
	return &Authenticator{
		pool:     pool,
		clk:      clk,
		logger:   logger,
		sessions: cache.New[string, Actor](sessionCacheName, SessionCacheTTL, clk),
	}
}

// Login 은 비밀번호를 확인하고 세션을 만든다.
// 호출: internal/app 의 로그인 핸들러.
// 오류: 사용자가 없거나·꺼져 있거나·비밀번호가 틀리면 모두 apperr.Unauthenticated —
// 세 경우를 구별할 수 있으면 아이디 목록을 캐낼 수 있기 때문이다.
//
// 비밀번호 검증은 트랜잭션 밖에서 한다. argon2id 는 수십 밀리초의 CPU 를 쓰므로
// 그동안 트랜잭션을 열어 두면 연결 하나가 계산이 끝날 때까지 묶인다.
//
// 감사 기록은 W02-02 에서 audit 패키지가 들어오면 같은 트랜잭션에 함께 남긴다 (현재는 없음).
func (a *Authenticator) Login(ctx context.Context, userID, password string) (Actor, string, error) {
	queries := dbgen.New(a.pool)

	user, err := queries.GetUserForLogin(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Actor{}, "", apperr.Unauthenticated()
		}
		return Actor{}, "", platformdb.MapError(err)
	}

	ok, verifyErr := Verify(user.PasswordHash, password)
	if verifyErr != nil {
		// 해시가 깨진 것은 사용자 잘못이 아니다 — 로그로 남기고 응답은 평소와 같게 한다.
		a.logger.Error("비밀번호 해시를 읽을 수 없다", "user_id", userID, "error", verifyErr)
		return Actor{}, "", apperr.Unauthenticated()
	}
	if !ok || !user.Active {
		return Actor{}, "", apperr.Unauthenticated()
	}

	token, hash, err := NewSessionToken()
	if err != nil {
		return Actor{}, "", err
	}
	expiresAt := a.clk.Now().Add(SessionLifetime)

	err = platformdb.InTx(ctx, a.pool, func(ctx context.Context, tx pgx.Tx) error {
		return dbgen.New(tx).CreateSession(ctx, dbgen.CreateSessionParams{
			TokenHash: hash,
			UserID:    user.ID,
			ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
		})
	})
	if err != nil {
		return Actor{}, "", err
	}

	return Actor{
		Kind:        KindUser,
		ID:          user.ID,
		DisplayName: user.DisplayName,
		Roles:       user.Roles,
		ExpiresAt:   expiresAt,
	}, token, nil
}

// Logout 은 세션을 지운다. 없는 세션이어도 오류가 아니다 (같은 요청을 두 번 보내도 결과가 같다).
// 호출: internal/app 의 로그아웃 핸들러.
// 캐시를 DB 와 함께 지운다 — 캐시만 남으면 최대 60초 동안 지워진 세션이 통한다.
func (a *Authenticator) Logout(ctx context.Context, plainToken string) error {
	if plainToken == "" {
		return nil
	}
	hash := HashSessionToken(plainToken)

	err := platformdb.InTx(ctx, a.pool, func(ctx context.Context, tx pgx.Tx) error {
		_, err := dbgen.New(tx).DeleteSession(ctx, hash)
		return err
	})
	a.sessions.Invalidate(sessionCacheKey(hash))
	return err
}

// ResolveSession 은 쿠키 토큰으로 행위자를 되찾는다.
// 호출: 인증 미들웨어.
// 오류: 토큰이 없거나·세션이 없거나·만료됐거나·사용자가 꺼졌으면 apperr.Unauthenticated.
//
// 캐시에 맞아도 만료는 다시 본다 — 캐시 수명(60초)이 세션 만료보다 길 수 있어,
// 만료를 적재 시점에만 보면 죽은 세션이 최대 60초 동안 통한다.
func (a *Authenticator) ResolveSession(ctx context.Context, plainToken string) (Actor, error) {
	if plainToken == "" {
		return Actor{}, apperr.Unauthenticated()
	}
	hash := HashSessionToken(plainToken)
	key := sessionCacheKey(hash)

	actor, err := a.sessions.GetOrLoad(ctx, key, func(ctx context.Context) (Actor, error) {
		return a.loadSession(ctx, hash)
	})
	if err != nil {
		return Actor{}, err
	}

	if !a.clk.Now().Before(actor.ExpiresAt) {
		a.sessions.Invalidate(key)
		return Actor{}, apperr.Unauthenticated()
	}
	return actor, nil
}

// loadSession 은 DB 에서 세션 한 줄을 읽어 Actor 로 만든다 (캐시 미스 경로).
func (a *Authenticator) loadSession(ctx context.Context, hash []byte) (Actor, error) {
	row, err := dbgen.New(a.pool).GetSession(ctx, hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Actor{}, apperr.Unauthenticated()
		}
		return Actor{}, platformdb.MapError(err)
	}
	if !row.Active {
		return Actor{}, apperr.Unauthenticated()
	}
	return Actor{
		Kind:        KindUser,
		ID:          row.UserID,
		DisplayName: row.DisplayName,
		Roles:       row.Roles,
		ExpiresAt:   row.ExpiresAt.Time,
	}, nil
}

// DeleteExpiredSessions 는 만료된 세션을 지우고 지운 수를 돌려준다.
// 호출: W04-02 의 주기 작업. 지금은 운영 중 수동 정리에 쓸 수 있게만 열어 둔다.
func (a *Authenticator) DeleteExpiredSessions(ctx context.Context) (int64, error) {
	var deleted int64
	err := platformdb.InTx(ctx, a.pool, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		deleted, err = dbgen.New(tx).DeleteExpiredSessions(ctx,
			pgtype.Timestamptz{Time: a.clk.Now(), Valid: true})
		return err
	})
	return deleted, err
}

// sessionCacheKey 는 토큰 해시를 캐시 키 문자열로 바꾼다 (01-아키텍처 3장의 session:{token_hash}).
func sessionCacheKey(hash []byte) string {
	return base64.RawURLEncoding.EncodeToString(hash)
}
