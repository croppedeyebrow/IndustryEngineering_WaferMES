// 파일: internal/platform/sse/hub.go
// 목적: 접속한 브라우저 목록을 들고 있다가 상태 변경 알림과 하트비트를 모두에게 보낸다.
// 기능:
//   - Event: 이벤트 하나 (ID·종류·본문)
//   - Hub, NewHub: 클라이언트 등록소
//   - Run: 하트비트 타이머 (15초마다 system.heartbeat)
//   - Broadcast: 모든 클라이언트에게 전달, 버퍼가 찬 클라이언트는 끊는다
//   - Clients: 현재 연결 수 (상태 API 용)
// 연관:
//   - internal/platform/sse/doc.go — 패키지 문서 주석
//   - internal/platform/sse/handler.go — 이 허브에 등록해 스트림을 쓰는 핸들러
//   - internal/platform/clock/clock.go — 하트비트 본문의 server_time
//   - internal/platform/sse/hub_test.go — 하트비트·느린 클라이언트·해제 시험
//   - internal/app/app.go — 허브를 만들고 Run 을 띄우는 쪽
//   - internal/app/system_handlers.go — Clients 를 상태 API 에 싣는다
//   - web/src/lib/sse.ts — 이 스트림을 읽는 브라우저 쪽
//   - (예정 W02-02) internal/platform/bus/listener.go — NOTIFY 를 받아 Broadcast 를 부르는 쪽
//   - docs/ai-tasks/01-아키텍처.md — 4장 이벤트 목록 (system.heartbeat 는 DB 가 아니라 이 타이머)
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package sse

import (
	"context"
	"sync"
	"time"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/clock"
)

// clientBuffer 는 클라이언트 하나가 밀릴 수 있는 이벤트 수다.
// 이보다 더 밀리면 그 연결을 끊는다 — 현장 단말 하나가 느려도 서버 전체가 막히지 않게 하기 위해서다.
// 끊긴 브라우저는 다시 붙고, 재연결 직후 화면 전체를 다시 읽으므로 놓친 이벤트는 문제가 되지 않는다.
const clientBuffer = 32

// HeartbeatType 은 하트비트 이벤트의 종류 이름이다.
// 화면은 이 이벤트로 "서버가 살아 있다"와 서버 시각을 함께 받는다.
const HeartbeatType = "system.heartbeat"

// Event 는 브라우저로 보내는 알림 하나다.
// ID 는 허브가 단조 증가로 채운다 (MVP 에서 Last-Event-ID 재전송은 하지 않는다).
type Event struct {
	ID   int64
	Type string
	Data any
}

// client 은 접속한 브라우저 하나다. 허브만 events 에 쓰고 핸들러만 읽는다.
type client struct {
	events chan Event
}

// Hub 는 접속한 브라우저 목록을 들고 이벤트를 전달한다. 여러 고루틴이 함께 써도 안전하다.
type Hub struct {
	clk       clock.Clock
	heartbeat time.Duration

	mu      sync.Mutex
	clients map[*client]struct{}
	nextID  int64
}

// NewHub 은 허브를 만든다. heartbeat 는 하트비트 주기로, 운영에서는 15초다.
// 호출: internal/app. 하트비트를 실제로 보내려면 Run 을 고루틴으로 띄워야 한다.
func NewHub(clk clock.Clock, heartbeat time.Duration) *Hub {
	return &Hub{
		clk:       clk,
		heartbeat: heartbeat,
		clients:   make(map[*client]struct{}),
	}
}

// Run 은 하트비트 타이머를 돌린다. ctx 가 끝나면 돌아온다.
// 호출: internal/app 이 서버 시작 때 고루틴으로. DB 를 건드리지 않는다.
func (h *Hub) Run(ctx context.Context) {
	ticker := time.NewTicker(h.heartbeat)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			h.Broadcast(Event{
				Type: HeartbeatType,
				Data: map[string]any{"server_time": h.clk.Now()},
			})
		}
	}
}

// Broadcast 는 이벤트에 ID 를 붙여 모든 클라이언트에게 보낸다.
// 호출: Run(하트비트), 그리고 NOTIFY 를 받은 Listener (W02-02).
// 버퍼가 찬 클라이언트는 끊고 목록에서 빼므로, 이 함수는 절대 막히지 않는다.
func (h *Hub) Broadcast(event Event) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.nextID++
	event.ID = h.nextID

	for c := range h.clients {
		select {
		case c.events <- event:
		default:
			// 이 클라이언트는 따라오지 못한다. 끊는다.
			delete(h.clients, c)
			close(c.events)
		}
	}
}

// Clients 는 현재 연결된 클라이언트 수를 돌려준다.
// 호출: 상태 API, 그리고 시험.
func (h *Hub) Clients() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}

// register 는 클라이언트를 목록에 넣는다. 핸들러만 부른다.
func (h *Hub) register() *client {
	c := &client{events: make(chan Event, clientBuffer)}

	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[c] = struct{}{}
	return c
}

// unregister 는 클라이언트를 목록에서 빼고 채널을 닫는다.
// 이미 빠진 클라이언트면 아무것도 하지 않는다 — 끊김(버퍼 초과)과 정상 종료가 겹쳐도 이중 close 가 없다.
func (h *Hub) unregister(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.events)
	}
}
