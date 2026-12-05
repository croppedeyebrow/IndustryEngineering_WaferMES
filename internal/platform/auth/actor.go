// 파일: internal/platform/auth/actor.go
// 목적: 요청을 보낸 행위자(사람 또는 서비스)와 역할 이름을 한 곳에 정의한다.
// 기능:
//   - Role* 상수, AllRoles, IsValidRole: 00-공통규칙 3장의 역할 이름
//   - AnyRole: "로그인한 누구나" 센티널
//   - Kind, KindUser, KindService: 행위자 종류
//   - Actor: 행위자 한 명 (id·표시 이름·역할·세션 만료)
//   - Actor.HasAnyRole: 역할 하나라도 맞는지
//   - NewContext, FromContext: 요청 컨텍스트에 행위자를 싣고 꺼낸다
// 연관:
//   - internal/platform/auth/doc.go — 패키지 문서 주석
//   - internal/platform/auth/middleware.go — Actor 를 만들어 컨텍스트에 싣는다
//   - internal/platform/auth/session.go — 세션에서 Actor 를 만든다
//   - internal/platform/auth/middleware_test.go — 역할 검사 시험
//   - internal/app/router.go — Route.Roles 에 이 이름들을 적는다
//   - internal/app/app.go — ValidateRoutePermissions 가 IsValidRole 로 검사한다
//   - internal/app/auth_handlers.go — /me 응답을 Actor 로 만든다
//   - internal/app/permission_test.go — AllRoles 로 전수 시험
//   - db/migrations/0002_auth.up.sql — 같은 목록을 검사 제약으로 둔 쪽
//   - docs/ai-tasks/00-공통규칙.md — 3장 역할 이름 목록
//   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
//   - 요구사항: FR-SEC-02

package auth

import (
	"context"
	"slices"
	"time"
)

// 역할 이름. 00-공통규칙 3장과 db/migrations/0002_auth.up.sql 의 검사 제약과 같아야 한다.
const (
	// RoleOperator 는 현장 작업자다 (Track-in/out, 계측 입력).
	RoleOperator = "OPERATOR"
	// RoleProductionManager 는 생산 관리자다 (WIP·진행 감독, 재작업 지시).
	RoleProductionManager = "PRODUCTION_MANAGER"
	// RoleQualityApprover 는 품질 승인자다 (보류 해제·폐기 결정).
	RoleQualityApprover = "QUALITY_APPROVER"
	// RoleMasterdataAdmin 은 기준정보 관리자다 (라우팅·레시피·규격 승인).
	RoleMasterdataAdmin = "MASTERDATA_ADMIN"
	// RoleAuditor 는 감사자다 (조회만).
	RoleAuditor = "AUDITOR"
	// RoleEquipmentService 는 장비·시뮬레이터 같은 기계 호출자다 (/internal/v1/ 전용).
	RoleEquipmentService = "EQUIPMENT_SERVICE"
	// RoleOps 는 운영자다 (시스템 상태·재처리).
	RoleOps = "OPS"
)

// AnyRole 은 "로그인했으면 역할은 보지 않는다"는 뜻의 센티널이다.
// Route.Roles 에 이 값만 넣으면 인증은 요구하되 역할은 따지지 않는다.
// 역할 이름이 아니라서 사용자가 가질 수 없는 값(*)을 쓴다 — 실수로 DB 에 들어가도 아무와도 맞지 않는다.
const AnyRole = "*"

// AllRoles 는 쓸 수 있는 역할 전부다.
// 호출: internal/app 의 권한 전수 시험, 라우트 권한 검사, CLI 의 역할 이름 확인.
var AllRoles = []string{
	RoleOperator,
	RoleProductionManager,
	RoleQualityApprover,
	RoleMasterdataAdmin,
	RoleAuditor,
	RoleEquipmentService,
	RoleOps,
}

// IsValidRole 은 역할 이름이 목록에 있는지 본다 (AnyRole 은 역할이 아니므로 false).
// 호출: internal/app 의 라우트 권한 검사, cmd/wafermes 의 user 명령.
func IsValidRole(role string) bool {
	return slices.Contains(AllRoles, role)
}

// Kind 는 행위자가 사람인지 기계인지다.
type Kind string

const (
	// KindUser 는 브라우저로 로그인한 사람이다 (세션 쿠키).
	KindUser Kind = "USER"
	// KindService 는 서비스 토큰을 쓰는 기계다 (Bearer, /internal/v1/ 전용).
	KindService Kind = "SERVICE"
)

// Actor 는 요청을 보낸 행위자다.
// 감사 기록의 actor 와 권한 검사가 모두 이 값 하나를 본다 — 두 곳이 다른 출처를 보면 어긋난다.
type Actor struct {
	// Kind 는 사람(USER)인지 기계(SERVICE)인지.
	Kind Kind
	// ID 는 사용자 id 또는 서비스 토큰 id. 감사 기록의 actor 로 쓴다.
	ID string
	// DisplayName 은 화면에 보여줄 이름 (서비스 토큰은 id 와 같다).
	DisplayName string
	// Roles 는 가진 역할 전부.
	Roles []string
	// ExpiresAt 은 세션 만료 시각. 서비스 토큰은 제로 값이다 (만료가 없다).
	ExpiresAt time.Time
}

// HasAnyRole 은 need 중 하나라도 가지고 있는지 본다.
// need 가 비어 있으면 true 다 (공개 라우트). AnyRole 이 들어 있으면 역할을 보지 않는다.
func (a Actor) HasAnyRole(need ...string) bool {
	if len(need) == 0 || slices.Contains(need, AnyRole) {
		return true
	}
	for _, role := range need {
		if slices.Contains(a.Roles, role) {
			return true
		}
	}
	return false
}

// actorContextKey 는 컨텍스트 키 충돌을 막는 비공개 타입이다.
type actorContextKey struct{}

// NewContext 는 행위자를 컨텍스트에 싣는다.
// 호출: 인증 미들웨어. 시험에서 핸들러를 직접 부를 때도 쓴다.
func NewContext(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorContextKey{}, actor)
}

// FromContext 는 컨텍스트에서 행위자를 꺼낸다. 인증되지 않았으면 ok 가 false 다.
// 호출: 핸들러, 감사 기록, 서비스 계층.
func FromContext(ctx context.Context) (Actor, bool) {
	actor, ok := ctx.Value(actorContextKey{}).(Actor)
	return actor, ok
}
