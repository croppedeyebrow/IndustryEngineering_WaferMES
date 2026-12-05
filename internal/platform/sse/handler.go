// 파일: internal/platform/sse/handler.go
// 목적: GET /api/v1/events 를 text/event-stream 으로 열어 허브의 이벤트를 그대로 흘려보낸다.
// 기능:
//   - Handle: 허브에 등록하고 이벤트를 SSE 형식으로 쓰는 핸들러
// 연관:
//   - internal/platform/sse/doc.go — 패키지 문서 주석
//   - internal/platform/sse/hub.go — 등록·해제·이벤트 출처
//   - internal/platform/sse/hub_test.go — 헤더·형식·해제 시험
//   - internal/app/router.go — GET /api/v1/events 로 등록하는 쪽
//   - internal/platform/httpx/middleware.go — Logger 래퍼가 Flusher 를 유지해야 이 핸들러가 흐른다
//   - web/src/lib/sse.ts — EventSource 로 이 스트림을 읽는 브라우저 쪽
//   - docs/ai-tasks/01-아키텍처.md — 4장 SSE 규약
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package sse

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Handle 은 SSE 스트림 핸들러를 만든다.
// 호출: internal/app/router.go. 요청 context 가 끝나면(브라우저 닫힘·새로고침) 허브에서 해제하므로
// 고루틴이 남지 않는다. 응답을 감싸는 미들웨어는 http.Flusher 를 넘겨야 한다.
// 오류: ResponseWriter 가 Flush 를 못 하면 500.
func Handle(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "스트리밍을 지원하지 않는 응답입니다", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		// 역방향 프록시(nginx)가 스트림을 버퍼에 모으지 않게 한다.
		w.Header().Set("X-Accel-Buffering", "no")
		w.WriteHeader(http.StatusOK)
		flusher.Flush()

		c := hub.register()
		defer hub.unregister(c)

		for {
			select {
			case <-r.Context().Done():
				return
			case event, open := <-c.events:
				if !open {
					return // 허브가 끊었다 (버퍼 초과)
				}
				if err := writeEvent(w, event); err != nil {
					return // 연결이 끊어졌다
				}
				flusher.Flush()
			}
		}
	}
}

// writeEvent 는 이벤트 하나를 SSE 형식으로 쓴다 (id·event·data, 빈 줄로 끝).
func writeEvent(w http.ResponseWriter, event Event) error {
	payload, err := json.Marshal(event.Data)
	if err != nil {
		payload = []byte("{}")
	}
	_, err = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", event.ID, event.Type, payload)
	return err
}
