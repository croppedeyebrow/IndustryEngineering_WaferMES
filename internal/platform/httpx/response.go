// 파일: internal/platform/httpx/response.go
// 목적: 성공 응답(JSON)과 오류 응답(RFC 9457 problem+json)의 형태를 한 곳에 고정한다.
// 기능:
//   - WriteJSON: 상태 코드와 본문을 application/json 으로
//   - WriteProblem: apperr.Error 를 problem+json 으로, 모르는 오류는 500 으로
// 연관:
//   - internal/platform/httpx/doc.go — 패키지 문서 주석
//   - internal/platform/httpx/middleware.go — Recover 가 WriteProblem 을 쓴다
//   - internal/platform/apperr/apperr.go — 응답으로 바뀌는 오류 타입
//   - internal/platform/httpx/httpx_test.go — 응답 모양 시험
//   - internal/app/system_handlers.go — WriteJSON 을 쓰는 핸들러
//   - web/src/lib/api.ts — 이 형식을 ApiError 로 읽는 브라우저 쪽
//   - docs/ai-tasks/00-공통규칙.md — 3장 오류 규약
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
)

// contentTypeProblem 은 RFC 9457 오류 응답의 Content-Type 이다.
const contentTypeProblem = "application/problem+json"

// problem 은 RFC 9457 본문이다. code·reasons·detail 은 이 프로젝트에서 더한 항목이다.
type problem struct {
	Type      string          `json:"type"`
	Title     string          `json:"title"`
	Status    int             `json:"status"`
	Code      string          `json:"code,omitempty"`
	Reasons   []apperr.Reason `json:"reasons,omitempty"`
	Detail    map[string]any  `json:"detail,omitempty"`
	RequestID string          `json:"request_id,omitempty"`
}

// WriteJSON 은 성공 응답을 쓴다.
// 호출: 조회·쓰기 핸들러. 본문을 만들 수 없으면 500 problem+json 으로 바꿔 쓴다.
func WriteJSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	encoded, err := json.Marshal(body)
	if err != nil {
		WriteProblem(w, r, nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(encoded)
}

// WriteProblem 은 오류 응답을 쓴다.
// 호출: 모든 핸들러의 오류 경로, 그리고 Recover 미들웨어 (err 이 nil 이면 500).
// apperr.Error 면 그 상태·코드·사유 배열을 그대로 내보내고,
// 그렇지 않은 오류는 내부 사정을 감춘 500 으로 바꾼다.
func WriteProblem(w http.ResponseWriter, r *http.Request, err error) {
	body := problem{
		Type:      "about:blank",
		Title:     "서버 오류",
		Status:    http.StatusInternalServerError,
		RequestID: RequestIDFrom(r.Context()),
	}

	if appErr, ok := apperr.As(err); ok {
		body.Title = appErr.Message
		body.Status = appErr.Status
		body.Code = appErr.Code
		body.Reasons = appErr.Reasons
		body.Detail = appErr.Detail
	}

	encoded, marshalErr := json.Marshal(body)
	if marshalErr != nil {
		http.Error(w, `{"type":"about:blank","title":"서버 오류","status":500}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", contentTypeProblem)
	w.WriteHeader(body.Status)
	_, _ = w.Write(encoded)
}
