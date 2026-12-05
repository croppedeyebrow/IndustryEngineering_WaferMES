// 파일: internal/app/system_handlers.go
// 목적: 화면 맨 위 상태 표시줄이 읽을 하나의 상태 API 를 제공한다 (DB·SSE·캐시·서버 시각).
// 기능:
//   - SystemStatus: 상태 API 응답 구조
//   - App.handleSystemStatus: GET /api/v1/system/status
// 연관:
//   - internal/app/doc.go — 패키지 문서 주석
//   - internal/app/app.go — 이 핸들러를 등록하는 쪽
//   - internal/app/router.go — 라우트 등록기
//   - internal/app/system_handlers_test.go — 응답 형식 시험
//   - internal/platform/db/db.go — Ping 으로 db 상태를 본다
//   - internal/platform/cache/stats.go — cache 배열의 출처
//   - internal/platform/sse/hub.go — sse_clients 의 출처
//   - internal/platform/clock/clock.go — server_time 의 출처
//   - internal/platform/httpx/response.go — WriteJSON
//   - web/src/lib/api.ts — 이 응답을 읽는 브라우저 쪽
//   - web/src/components/StatusBar.tsx — 이 응답을 보여주는 화면
//   - web/src/lib/queryKeys.ts — 쿼리 키 ['system','status']
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package app

import (
	"context"
	"net/http"
	"time"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/cache"
	platformdb "github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/db"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/httpx"
)

// dbPingTimeout 은 상태 확인용 DB 왕복 한도다.
// 상태 API 자체가 느려지면 화면이 "서버가 죽었다"고 오해하므로 짧게 끊는다.
const dbPingTimeout = 2 * time.Second

// DB 상태 값. 화면은 이 문자열로 표시를 정한다.
const (
	dbStatusOK   = "ok"
	dbStatusDown = "down"
)

// SystemStatus 는 상태 표시줄이 한 번에 받는 정보다.
// 캐시를 거치지 않고 매번 새로 만든다 — "지금 괜찮은가"에 대한 답이 캐시되면 쓸모가 없다.
type SystemStatus struct {
	DB          string       `json:"db"`
	DBLatencyMS int64        `json:"db_latency_ms"`
	ServerTime  time.Time    `json:"server_time"`
	SSEClients  int          `json:"sse_clients"`
	Cache       []cache.Stat `json:"cache"`
	Version     string       `json:"version"`
}

// handleSystemStatus 는 DB 연결, 실시간 연결 수, 캐시 통계, 서버 시각을 돌려준다.
// 호출: GET /api/v1/system/status (공개). 화면은 10초마다 다시 읽고, SSE 하트비트로도 갱신한다.
// DB 가 응답하지 않아도 200 으로 db:"down" 을 돌려준다 — 상태를 알려주는 것이 이 API 의 일이고,
// 실패로 응답하면 화면이 "서버 자체가 죽었다"와 구분할 수 없게 된다.
func (a *App) handleSystemStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), dbPingTimeout)
	defer cancel()

	startedAt := a.clk.Now()
	dbStatus := dbStatusOK
	if err := platformdb.Ping(ctx, a.pool); err != nil {
		dbStatus = dbStatusDown
		a.logger.WarnContext(r.Context(), "상태 API: DB 응답 없음",
			"error", err,
			"request_id", httpx.RequestIDFrom(r.Context()),
		)
	}
	latency := a.clk.Now().Sub(startedAt)

	httpx.WriteJSON(w, r, http.StatusOK, SystemStatus{
		DB:          dbStatus,
		DBLatencyMS: latency.Milliseconds(),
		ServerTime:  a.clk.Now(),
		SSEClients:  a.hub.Clients(),
		Cache:       cache.Stats(),
		Version:     a.cfg.Version,
	})
}
