// 파일: internal/platform/httpx/middleware.go
// 목적: 모든 요청에 공통으로 붙는 요청 ID·패닉 복구·접근 로그를 한 곳에 둔다.
// 기능:
//   - RequestID: 요청마다 ID 를 만들어 context 와 X-Request-Id 응답 헤더에 넣는다
//   - RequestIDFrom: context 에서 요청 ID 를 꺼낸다
//   - Recover: 핸들러 패닉을 500 problem+json 으로 바꾸고 기록한다
//   - Logger: 메서드·경로·상태·소요 시간을 남긴다 (SSE 를 막지 않도록 Flusher 유지)
// 연관:
//   - internal/platform/httpx/doc.go — 패키지 문서 주석
//   - internal/platform/httpx/response.go — WriteProblem 으로 오류 응답을 쓴다
//   - internal/platform/httpx/httpx_test.go — 요청 ID·패닉·Flusher 시험
//   - internal/app/app.go — 이 미들웨어를 순서대로 끼운다
//   - internal/platform/sse/handler.go — Flush 가 필요한 쪽 (Logger 래퍼 전제)
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package httpx

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// requestIDKey 는 context 에 요청 ID 를 담는 키다. 외부에서 덮어쓰지 못하게 비공개 타입을 쓴다.
type contextKey struct{ name string }

var requestIDKey = contextKey{name: "request-id"}

// HeaderRequestID 는 요청 ID 를 주고받는 헤더 이름이다.
// 클라이언트가 보내면 그 값을 쓰고, 없으면 서버가 만든다.
const HeaderRequestID = "X-Request-Id"

// RequestID 는 요청마다 ID 를 정해 context 와 응답 헤더에 넣는다.
// 호출: internal/app 의 미들웨어 사슬 가장 바깥. 로그·감사 기록·오류 응답이 같은 ID 를 쓴다.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(HeaderRequestID)
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Set(HeaderRequestID, id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey, id)))
	})
}

// RequestIDFrom 은 context 에서 요청 ID 를 꺼낸다. 없으면 빈 문자열이다.
// 호출: WriteProblem, 감사 기록, 로그.
func RequestIDFrom(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey).(string); ok {
		return id
	}
	return ""
}

// Recover 는 핸들러 패닉을 잡아 500 problem+json 으로 바꾼다.
// 호출: internal/app 의 미들웨어 사슬 (RequestID 다음).
// 패닉 내용은 로그에만 남기고 응답에는 넣지 않는다 — 내부 사정을 밖으로 흘리지 않기 위해서다.
func Recover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recovered := recover(); recovered != nil {
					logger.ErrorContext(r.Context(), "핸들러 패닉",
						slog.Any("panic", recovered),
						slog.String("method", r.Method),
						slog.String("path", r.URL.Path),
						slog.String("request_id", RequestIDFrom(r.Context())),
					)
					WriteProblem(w, r, nil)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// Logger 는 요청 하나를 한 줄로 남긴다.
// 호출: internal/app 의 미들웨어 사슬 (Recover 다음).
// 래퍼가 http.Flusher 를 구현하므로 SSE 응답도 그대로 흐른다.
func Logger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			started := time.Now() // 소요 시간 측정은 로그용이므로 clock.Clock 을 쓰지 않는다
			recorder := &statusRecorder{ResponseWriter: w}

			next.ServeHTTP(recorder, r)

			logger.InfoContext(r.Context(), "요청",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", recorder.statusCode()),
				slog.Int64("ms", time.Since(started).Milliseconds()),
				slog.String("request_id", RequestIDFrom(r.Context())),
			)
		})
	}
}

// statusRecorder 는 응답 상태 코드를 기억하면서 Flush 는 그대로 넘기는 래퍼다.
// Flush 를 넘기지 않으면 SSE 가 버퍼에 갇혀 브라우저에 도착하지 않는다.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

// Flush 는 아래 ResponseWriter 가 Flusher 면 그대로 넘긴다 (SSE 전제).
func (s *statusRecorder) Flush() {
	if flusher, ok := s.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Unwrap 은 감싼 ResponseWriter 를 돌려준다 (http.ResponseController 용).
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func (s *statusRecorder) statusCode() int {
	if s.status == 0 {
		return http.StatusOK
	}
	return s.status
}
