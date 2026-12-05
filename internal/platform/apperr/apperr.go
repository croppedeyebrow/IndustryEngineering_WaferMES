// 파일: internal/platform/apperr/apperr.go
// 목적: 업무 규칙 위반을 HTTP 상태·사유 코드와 함께 담아, 핸들러가 판단 없이 응답만 쓰게 한다.
// 기능:
//   - Reason: 위반 사유 하나 (코드·작업자가 읽는 문장·연락할 역할)
//   - Error: 상태·코드·메시지·사유 배열·부가 정보
//   - New, Validation, Unauthenticated, PermissionDenied, NotFound, VersionConflict, Unprocessable, LockTimeout: 생성 함수
//   - As: 오류 사슬에서 *Error 를 꺼낸다
//   - Code* 상수: 00-공통규칙 3장 사유 코드 중 기반 코드에서 쓰는 것
// 연관:
//   - internal/platform/apperr/doc.go — 패키지 문서 주석
//   - internal/platform/httpx/response.go — WriteProblem 이 이 타입을 problem+json 으로 바꾼다
//   - internal/platform/db/errors.go — PostgreSQL 오류를 LockTimeout 등으로 매핑
//   - internal/platform/auth/middleware.go — Unauthenticated·PermissionDenied 를 쓰는 쪽
//   - internal/platform/httpx/decode.go — 요청 본문 오류를 Validation 으로 만든다
//   - internal/platform/httpx/httpx_test.go — 응답 모양 시험
//   - web/src/lib/api.ts — 이 응답을 ApiError 로 읽는 브라우저 쪽
//   - docs/ai-tasks/00-공통규칙.md — 3장 사유 코드 표 (이 목록 밖 코드는 문서에 먼저 추가)
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

// 00-공통규칙 3장 사유 코드 표에서 기반 코드(W01-02)가 쓰는 것만 둔다.
// 업무 코드는 그 기능을 만드는 작업에서 추가한다 — 표에 없는 코드를 새로 만들지 않는다.
const (
	// CodeValidationFailed 는 요청 형식이 잘못됐을 때 쓴다 (400).
	CodeValidationFailed = "VALIDATION_FAILED"
	// CodeNotFound 는 대상이 없을 때 쓴다 (404). Detail["entity"] 에 대상 종류를 담는다.
	CodeNotFound = "NOT_FOUND"
	// CodeVersionConflict 는 예상 버전이 현재 버전과 다를 때 쓴다 (409).
	CodeVersionConflict = "VERSION_CONFLICT"
	// CodeLockTimeout 은 잠금 대기 3초를 넘겼을 때 쓴다 (503, 재시도 가능).
	CodeLockTimeout = "LOCK_TIMEOUT"
	// CodeUnauthenticated 는 로그인이 필요할 때 쓴다 (401).
	CodeUnauthenticated = "UNAUTHENTICATED"
	// CodePermissionDenied 는 로그인은 했으나 역할이 모자랄 때 쓴다 (403).
	CodePermissionDenied = "PERMISSION_DENIED"
)

// Reason 은 거절 사유 하나다.
// 업무 조건 위반은 사유를 하나만 돌려주지 않고 전부 모아 배열로 돌려준다 (00-공통규칙 3장).
type Reason struct {
	Code        string `json:"code"`
	Message     string `json:"message"` // 한국어, 작업자가 읽는 문장
	ContactRole string `json:"contact_role,omitempty"`
}

// Error 는 HTTP 응답으로 바꿀 수 있는 업무 오류다.
// 핸들러는 이 오류를 httpx.WriteProblem 에 그대로 넘기고 스스로 판단하지 않는다.
type Error struct {
	Status  int
	Code    string
	Message string
	Reasons []Reason
	Detail  map[string]any
	cause   error
}

// Error 는 오류 문자열을 돌려준다 (로그용). 응답 본문에는 쓰지 않는다.
func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s(%d): %s: %v", e.Code, e.Status, e.Message, e.cause)
	}
	return fmt.Sprintf("%s(%d): %s", e.Code, e.Status, e.Message)
}

// Unwrap 은 감싼 원인 오류를 돌려준다 (errors.Is·errors.As 용).
func (e *Error) Unwrap() error { return e.cause }

// New 는 상태·코드·메시지만 가진 오류를 만든다.
// 호출: 아래 생성 함수들, 그리고 표에 있는 코드를 직접 쓰는 서비스.
func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

// Wrap 은 원인 오류를 붙인 사본을 돌려준다. 원인은 로그에만 쓰고 응답에는 나가지 않는다.
func (e *Error) Wrap(cause error) *Error {
	copied := *e
	copied.cause = cause
	return &copied
}

// WithDetail 은 부가 정보를 붙인 사본을 돌려준다 (예: current_version, entity).
func (e *Error) WithDetail(key string, value any) *Error {
	copied := *e
	copied.Detail = make(map[string]any, len(e.Detail)+1)
	for k, v := range e.Detail {
		copied.Detail[k] = v
	}
	copied.Detail[key] = value
	return &copied
}

// Validation 은 요청 형식 오류(400 VALIDATION_FAILED)를 만든다.
// 호출: httpx.DecodeJSON, 핸들러의 경로·질의 파라미터 검사.
func Validation(message string) *Error {
	return New(http.StatusBadRequest, CodeValidationFailed, message)
}

// Unauthenticated 는 인증 없음(401 UNAUTHENTICATED)을 만든다.
// 호출: internal/platform/auth 의 인증 미들웨어, 로그인 핸들러.
// 로그인 실패에도 이 오류를 쓴다 — 사용자 없음과 비밀번호 틀림을 구별할 수 있으면
// 아이디 목록을 캐낼 수 있기 때문이다.
func Unauthenticated() *Error {
	return New(http.StatusUnauthorized, CodeUnauthenticated, "로그인이 필요합니다")
}

// PermissionDenied 는 권한 부족(403 PERMISSION_DENIED)을 만든다.
// 호출: internal/platform/auth 의 권한 미들웨어. need 는 Detail["need"] 에 담겨
// 화면이 "누구에게 요청하라"고 안내할 수 있게 한다.
func PermissionDenied(need []string) *Error {
	return New(http.StatusForbidden, CodePermissionDenied, "이 작업을 할 권한이 없습니다").
		WithDetail("need", need)
}

// NotFound 는 대상 없음(404 NOT_FOUND)을 만든다. entity 는 Detail["entity"] 에 담긴다.
func NotFound(entity string) *Error {
	return New(http.StatusNotFound, CodeNotFound, "대상을 찾을 수 없습니다").WithDetail("entity", entity)
}

// VersionConflict 는 버전 불일치(409 VERSION_CONFLICT)를 만든다.
// current 는 Detail["current_version"] 에 담겨 화면이 다시 읽을 수 있게 한다.
func VersionConflict(current int32) *Error {
	return New(http.StatusConflict, CodeVersionConflict, "다른 사람이 먼저 바꿨습니다. 다시 읽어 주세요").
		WithDetail("current_version", current)
}

// Unprocessable 은 업무 조건 위반(422)을 사유 배열과 함께 만든다.
// 호출: 판정 서비스(Track-in/out, 보류 결정, 자재 차감). 위반 사유를 하나만 넣지 말고 전부 넣는다.
func Unprocessable(code, message string, reasons []Reason) *Error {
	e := New(http.StatusUnprocessableEntity, code, message)
	e.Reasons = reasons
	return e
}

// LockTimeout 은 잠금 대기 초과(503 LOCK_TIMEOUT)를 만든다.
// 호출: internal/platform/db 의 오류 매핑. 화면은 재시도해도 된다.
func LockTimeout() *Error {
	return New(http.StatusServiceUnavailable, CodeLockTimeout,
		"다른 작업이 같은 대상을 쓰고 있습니다. 잠시 뒤 다시 시도해 주세요")
}

// As 는 오류 사슬에서 *Error 를 꺼낸다. 없으면 두 번째 값이 false 다.
// 호출: httpx.WriteProblem, 그리고 오류 종류로 분기하는 시험.
func As(err error) (*Error, bool) {
	var target *Error
	if errors.As(err, &target) {
		return target, true
	}
	return nil, false
}
