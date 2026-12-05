// 파일: internal/platform/auth/middleware.go
// 목적: 요청에서 행위자를 알아내 컨텍스트에 싣고(Resolve), 라우트가 선언한 역할만 통과시킨다(Require).
// 기능:
//   - Authenticator.Resolve: 쿠키 또는 Bearer 에서 Actor 를 찾아 컨텍스트에 싣는다 (거절하지 않는다)
//   - Authenticator.Require: 라우트의 Roles 로 401·403 을 가른다
//   - Authenticator.resolveServiceToken: Bearer 토큰 → Actor
//   - internalPathPrefix, apiPathPrefix: 어떤 자격 증명을 어디서 받는지 가르는 경로
// 연관:
//   - internal/platform/auth/doc.go — 패키지 문서 주석
//   - internal/platform/auth/session.go — Authenticator·ResolveSession
//   - internal/platform/auth/actor.go — Actor·AnyRole·역할 이름
//   - internal/platform/auth/middleware_test.go — 역할·경로 규칙 시험
//   - internal/platform/apperr/apperr.go — Unauthenticated·PermissionDenied
//   - internal/platform/httpx/response.go — WriteProblem (401·403 응답)
//   - internal/app/router.go — Route.Roles 를 이 미들웨어에 넘긴다
//   - internal/app/app.go — 라우터에 이 미들웨어를 연결한다
//   - internal/app/permission_test.go — 라우트 전수 시험
//   - internal/platform/db/gen/auth.sql.go — GetServiceToken
//   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
//   - 요구사항: FR-SEC-02

package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
	platformdb "github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/db"
	dbgen "github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/db/gen"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/httpx"
)

const (
	// internalPathPrefix 는 기계 호출자만 쓰는 경로다 (서비스 토큰 전용).
	internalPathPrefix = "/internal/v1/"
	// bearerPrefix 는 Authorization 헤더의 접두사다.
	bearerPrefix = "Bearer "
)

// Resolve 는 요청에서 행위자를 찾아 컨텍스트에 싣는다.
// 호출: internal/app 의 미들웨어 사슬. 여기서는 거절하지 않는다 —
// 공개 라우트도 같은 사슬을 지나므로, 막는 일은 Require 가 라우트별로 한다.
//
// 자격 증명은 경로로 가른다: /internal/v1/ 은 Bearer 서비스 토큰만, 그 밖(브라우저 API)은 세션 쿠키만.
// 섞어 받으면 브라우저 쿠키가 내부 API 에 실려 CSRF 표면이 생기고,
// 서비스 토큰이 사람용 API 에서 통하면 사람 행위로 감사 기록이 남는다.
func (a *Authenticator) Resolve(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor, ok := a.actorFor(r)
		if ok {
			r = r.WithContext(NewContext(r.Context(), actor))
		}
		next.ServeHTTP(w, r)
	})
}

// actorFor 는 요청 하나의 행위자를 찾는다. 찾지 못하면 ok 가 false 다.
func (a *Authenticator) actorFor(r *http.Request) (Actor, bool) {
	if strings.HasPrefix(r.URL.Path, internalPathPrefix) {
		token, found := bearerToken(r)
		if !found {
			return Actor{}, false
		}
		actor, err := a.resolveServiceToken(r.Context(), token)
		if err != nil {
			return Actor{}, false
		}
		return actor, true
	}

	cookie, err := r.Cookie(CookieName)
	if err != nil {
		return Actor{}, false
	}
	actor, err := a.ResolveSession(r.Context(), cookie.Value)
	if err != nil {
		return Actor{}, false
	}
	return actor, true
}

// Require 는 라우트가 선언한 역할만 통과시키는 미들웨어를 만든다.
// 호출: internal/app 의 라우트 등록. roles 가 비어 있으면 공개 라우트이므로 아무것도 보지 않는다.
// 오류: 인증이 없으면 401 UNAUTHENTICATED, 인증은 됐으나 역할이 모자라면 403 PERMISSION_DENIED.
// 두 코드를 나누는 이유는, 화면이 "로그인하라"와 "권한을 요청하라"를 다르게 안내해야 하기 때문이다.
func (a *Authenticator) Require(roles []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if len(roles) == 0 {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor, ok := FromContext(r.Context())
			if !ok {
				httpx.WriteProblem(w, r, apperr.Unauthenticated())
				return
			}
			if !actor.HasAnyRole(roles...) {
				httpx.WriteProblem(w, r, apperr.PermissionDenied(roles))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// resolveServiceToken 은 Bearer 토큰으로 기계 행위자를 되찾는다.
// 세션과 달리 캐시하지 않는다 — 내부 API 호출 빈도가 사람 API 보다 낮고,
// 토큰을 끄자마자 막히는 쪽이 중요하기 때문이다.
func (a *Authenticator) resolveServiceToken(ctx context.Context, plainToken string) (Actor, error) {
	row, err := dbgen.New(a.pool).GetServiceToken(ctx, HashSessionToken(plainToken))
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
		Kind:        KindService,
		ID:          row.ID,
		DisplayName: row.ID,
		Roles:       row.Roles,
	}, nil
}

// bearerToken 은 Authorization 헤더에서 토큰을 꺼낸다.
func bearerToken(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, bearerPrefix) {
		return "", false
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, bearerPrefix))
	return token, token != ""
}
