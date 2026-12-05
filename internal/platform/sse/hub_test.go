// 파일: internal/platform/sse/hub_test.go
// 목적: SSE 허브가 하트비트를 보내고, 느린 클라이언트를 끊고, 연결 종료 시 등록을 해제하는지 확인한다.
// 기능:
//   - TestHub_HeartbeatReachesClient: 15초 대신 짧은 주기로 system.heartbeat 수신
//   - TestHub_BroadcastReachesClient: Broadcast 가 event/id/data 형식으로 전달
//   - TestHub_SlowClientDropped: 버퍼 32 가 찬 클라이언트를 끊는다
//   - TestHub_UnregistersWhenRequestEnds: 요청이 끝나면 클라이언트 수가 0
// 연관:
//   - internal/platform/sse/hub.go — 검사 대상 (Hub, Broadcast, Run, Clients)
//   - internal/platform/sse/handler.go — 검사 대상 (Handle)
//   - internal/platform/clock/clock.go — 하트비트 본문의 server_time
//   - internal/app/router.go — GET /api/v1/events 로 이 핸들러를 등록하는 쪽
//   - web/src/lib/sse.ts — 이 스트림을 읽는 브라우저 쪽
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package sse

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/clock"
)

// TestHub_HeartbeatReachesClient 는 허브 타이머가 보낸 하트비트를 클라이언트가 받는지 본다.
func TestHub_HeartbeatReachesClient(t *testing.T) {
	hub := NewHub(clock.Real{}, 20*time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go hub.Run(ctx)

	server := httptest.NewServer(Handle(hub))
	defer server.Close()

	frame := readFrame(t, server.URL, 3*time.Second)
	require.Contains(t, frame, "event: system.heartbeat")
	require.Contains(t, frame, "server_time")
}

// TestHub_BroadcastReachesClient 는 Broadcast 한 이벤트가 SSE 형식으로 나가는지 본다.
func TestHub_BroadcastReachesClient(t *testing.T) {
	hub := NewHub(clock.Real{}, time.Hour) // 하트비트가 끼어들지 않게 길게
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go hub.Run(ctx)

	server := httptest.NewServer(Handle(hub))
	defer server.Close()

	done := make(chan string, 1)
	go func() { done <- readFrame(t, server.URL, 3*time.Second) }()

	require.Eventually(t, func() bool { return hub.Clients() == 1 }, 2*time.Second, 10*time.Millisecond)
	hub.Broadcast(Event{Type: "lot.changed", Data: map[string]any{"lot_id": "LOT-1"}})

	frame := <-done
	require.Contains(t, frame, "event: lot.changed")
	require.Contains(t, frame, "LOT-1")
	require.Contains(t, frame, "id: ")
}

// TestHub_SlowClientDropped 는 버퍼가 가득 찬 클라이언트를 허브가 끊는지 본다.
// 느린 현장 단말 하나가 서버 전체를 막지 않게 하는 장치다.
func TestHub_SlowClientDropped(t *testing.T) {
	hub := NewHub(clock.Real{}, time.Hour)

	client := hub.register() // 아무도 읽지 않는 클라이언트
	require.Equal(t, 1, hub.Clients())

	for i := range clientBuffer + 5 {
		hub.Broadcast(Event{Type: "test.event", Data: map[string]any{"i": i}})
	}

	require.Equal(t, 0, hub.Clients(), "버퍼가 넘친 클라이언트는 끊긴다")

	// 채널은 닫혀 있지만 버퍼에 담긴 이벤트는 먼저 나온다. 다 비우면 수신이 끝난다.
	received := 0
	for range client.events {
		received++
	}
	require.Equal(t, clientBuffer, received, "버퍼에 담긴 만큼만 받고 채널이 닫힌다")
}

// TestHub_UnregistersWhenRequestEnds 는 브라우저가 닫히면 고루틴·등록이 남지 않는지 본다.
func TestHub_UnregistersWhenRequestEnds(t *testing.T) {
	hub := NewHub(clock.Real{}, time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go hub.Run(ctx)

	server := httptest.NewServer(Handle(hub))
	defer server.Close()

	reqCtx, reqCancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, server.URL, nil)
	require.NoError(t, err)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	require.Eventually(t, func() bool { return hub.Clients() == 1 }, 2*time.Second, 10*time.Millisecond)

	reqCancel()
	_ = res.Body.Close()

	require.Eventually(t, func() bool { return hub.Clients() == 0 }, 2*time.Second, 10*time.Millisecond,
		"요청이 끝나면 허브에서 해제된다")
}

// readFrame 은 SSE 스트림에서 첫 이벤트 한 덩어리(빈 줄까지)를 읽어 돌려준다.
func readFrame(t *testing.T, url string, timeout time.Duration) string {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	require.NoError(t, err)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	require.Equal(t, "text/event-stream", res.Header.Get("Content-Type"))
	require.Equal(t, "no-cache", res.Header.Get("Cache-Control"))
	require.Equal(t, "no", res.Header.Get("X-Accel-Buffering"))

	var frame strings.Builder
	reader := bufio.NewReader(res.Body)
	for {
		line, err := reader.ReadString('\n')
		require.NoError(t, err, "스트림을 읽는 중 오류")
		if strings.TrimSpace(line) == "" && frame.Len() > 0 {
			return frame.String()
		}
		frame.WriteString(line)
	}
}
