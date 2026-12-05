// 파일: internal/platform/httpx/httpx_test.go
// 목적: 미들웨어와 problem+json 응답이 규약대로 동작하는지 확인한다.
// 기능:
//   - TestRequestID_SetsHeaderAndContext: 요청 ID 생성·전달
//   - TestRecover_ReturnsProblemJSON: 패닉을 500 problem+json 으로
//   - TestWriteProblem_AppErrorWithReasons: 422 + reasons 배열
//   - TestWriteProblem_UnknownErrorHides500Detail: 알 수 없는 오류는 내부 사정을 감춘다
//   - TestLogger_KeepsFlusher: Logger 래퍼가 http.Flusher 를 유지 (SSE 가 막히지 않게)
//   - TestDecodeJSON_RejectsUnknownFields: 모르는 필드는 400 VALIDATION_FAILED
// 연관:
//   - internal/platform/httpx/middleware.go — 검사 대상 (RequestID, Recover, Logger)
//   - internal/platform/httpx/response.go — 검사 대상 (WriteJSON, WriteProblem)
//   - internal/platform/httpx/decode.go — 검사 대상 (DecodeJSON)
//   - internal/platform/apperr/apperr.go — 응답으로 바뀌는 오류 타입
//   - internal/platform/sse/handler.go — Flusher 가 필요한 쪽
//   - web/src/lib/api.ts — 이 응답을 ApiError 로 읽는 브라우저 쪽
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package httpx_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/httpx"
)

func quietLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(io.Discard, nil))
}

// TestRequestID_SetsHeaderAndContext 는 요청 ID 가 응답 헤더와 context 에 함께 들어가는지 본다.
func TestRequestID_SetsHeaderAndContext(t *testing.T) {
	var fromContext string
	handler := httpx.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fromContext = httpx.RequestIDFrom(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	require.NotEmpty(t, fromContext)
	require.Equal(t, fromContext, rec.Header().Get("X-Request-Id"))
}

// TestRecover_ReturnsProblemJSON 은 핸들러 패닉이 500 problem+json 이 되는지 본다.
func TestRecover_ReturnsProblemJSON(t *testing.T) {
	handler := httpx.RequestID(httpx.Recover(quietLogger())(http.HandlerFunc(
		func(http.ResponseWriter, *http.Request) { panic("터졌다") })))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))

	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.EqualValues(t, 500, body["status"])
	require.NotEmpty(t, body["request_id"])
	require.NotContains(t, rec.Body.String(), "터졌다", "패닉 내용은 응답에 넣지 않는다")
}

// TestWriteProblem_AppErrorWithReasons 는 업무 위반이 422 + 사유 배열로 나가는지 본다 (00-공통규칙 3장).
func TestWriteProblem_AppErrorWithReasons(t *testing.T) {
	appErr := apperr.Unprocessable("TRACK_IN_REJECTED", "Track-in 조건 불충족", []apperr.Reason{
		{Code: "EQUIPMENT_BUSY", Message: "장비가 이미 가동 중입니다"},
		{Code: "QTIME_EXCEEDED", Message: "Q-time 이 지났습니다", ContactRole: "QUALITY_APPROVER"},
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/lots/LOT-1/track-in", nil)
	httpx.WriteProblem(rec, req, appErr)

	require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	require.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))

	var body struct {
		Type    string          `json:"type"`
		Title   string          `json:"title"`
		Status  int             `json:"status"`
		Code    string          `json:"code"`
		Reasons []apperr.Reason `json:"reasons"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Equal(t, "about:blank", body.Type)
	require.Equal(t, 422, body.Status)
	require.Equal(t, "TRACK_IN_REJECTED", body.Code)
	require.Len(t, body.Reasons, 2, "위반 사유를 전부 돌려준다")
	require.Equal(t, "EQUIPMENT_BUSY", body.Reasons[0].Code)
	require.Equal(t, "QUALITY_APPROVER", body.Reasons[1].ContactRole)
}

// TestWriteProblem_UnknownErrorHides500Detail 은 알 수 없는 오류의 내부 메시지를 감추는지 본다.
func TestWriteProblem_UnknownErrorHides500Detail(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	httpx.WriteProblem(rec, req, io.ErrUnexpectedEOF)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.NotContains(t, rec.Body.String(), "unexpected EOF")
}

// TestLogger_KeepsFlusher 는 Logger 래퍼가 Flush 를 막지 않는지 본다 (SSE 전제).
func TestLogger_KeepsFlusher(t *testing.T) {
	var canFlush bool
	handler := httpx.Logger(quietLogger())(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, canFlush = w.(http.Flusher)
		w.WriteHeader(http.StatusOK)
	}))

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	require.True(t, canFlush, "래퍼가 http.Flusher 를 구현해야 SSE 가 흐른다")
}

// TestDecodeJSON_RejectsUnknownFields 는 모르는 필드를 400 으로 거절하는지 본다.
func TestDecodeJSON_RejectsUnknownFields(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"a","typo":1}`))
	_, err := httpx.DecodeJSON[payload](req)
	require.Error(t, err)

	var appErr *apperr.Error
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, http.StatusBadRequest, appErr.Status)
	require.Equal(t, apperr.CodeValidationFailed, appErr.Code)

	ok := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"a"}`))
	got, err := httpx.DecodeJSON[payload](ok)
	require.NoError(t, err)
	require.Equal(t, "a", got.Name)
}
