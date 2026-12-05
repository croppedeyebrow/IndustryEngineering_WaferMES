/**
 * 파일: web/src/lib/sse.ts
 * 목적: 서버 이벤트 스트림에 붙고, 끊기면 점점 늦게 다시 붙으면서 연결 상태를 알려준다.
 * 기능:
 *   - ConnectionStatus: connected | reconnecting | disconnected
 *   - ServerEvent: 받은 이벤트 하나
 *   - EVENT_TYPES: 구독하는 이벤트 종류 목록
 *   - connectEvents: 연결을 열고 해제 함수를 돌려준다
 * 연관:
 *   - internal/platform/sse/handler.go — 이 코드가 읽는 스트림을 쓰는 쪽
 *   - internal/platform/sse/hub.go — 이벤트·하트비트 출처
 *   - web/src/app/providers.tsx — 이 함수를 불러 상태를 React 컨텍스트로 올린다
 *   - web/src/components/StatusBar.tsx — 연결 상태를 보여주는 화면
 *   - (예정 W02-02) web/src/lib/eventInvalidation.ts — 이벤트를 쿼리 키 무효화로 바꾸는 쪽
 *   - docs/ai-tasks/01-아키텍처.md — 4장 SSE 규약·이벤트 목록
 *   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
 *   - 요구사항: 없음 (기반 코드)
 */

/** 상태 표시줄이 보여주는 실시간 연결 상태. */
export type ConnectionStatus = 'connected' | 'reconnecting' | 'disconnected'

/** 서버에서 받은 이벤트 하나. data 는 이벤트 종류마다 다르므로 읽는 쪽에서 좁힌다. */
export type ServerEvent = {
  id: string
  type: string
  data: unknown
}

/**
 * EVENT_TYPES 는 구독하는 이벤트 종류다 (01-아키텍처 4장 이벤트 목록).
 * EventSource 는 이름이 붙은 이벤트를 종류별로 등록해야 받으므로, 목록을 여기 둔다.
 * W01-02 에서 실제로 오는 것은 system.heartbeat 하나이고, 나머지는 그 기능을 만드는 작업에서 흐른다.
 */
export const EVENT_TYPES = [
  'system.heartbeat',
  'lot.changed',
  'equipment.changed',
  'hold.changed',
  'qtime.warning',
  'qtime.exceeded',
  'material.changed',
  'wip.changed',
] as const

/** 재연결 간격 (초). 마지막 값에서 더 늘리지 않는다. */
const BACKOFF_MS = [1000, 2000, 4000, 8000]

/** 끊긴 뒤 이 시간 안에 다시 붙지 못하면 '끊김'으로 바꾼다 (와이어프레임: 주황 3초 → 빨강). */
const DISCONNECTED_AFTER_MS = 3000

/** 이벤트 스트림 주소. 개발에서는 Vite 프록시가 :8080 으로 넘긴다. */
const EVENTS_URL = '/api/v1/events'

/**
 * connectEvents 는 이벤트 스트림에 붙는다.
 * 호출: web/src/app/providers.tsx 가 앱이 뜰 때 한 번.
 * EventSource 자체도 재연결을 하지만, 상태 표시와 백오프를 우리가 쥐기 위해 직접 끊고 다시 만든다.
 * 돌려주는 함수를 부르면 연결과 예약된 재연결이 모두 정리된다.
 */
export function connectEvents(
  onEvent: (event: ServerEvent) => void,
  onStatus: (status: ConnectionStatus) => void,
): () => void {
  if (typeof EventSource === 'undefined') {
    // 시험 환경(jsdom)처럼 EventSource 가 없는 곳에서는 조용히 끊긴 상태로 둔다.
    onStatus('disconnected')
    return () => {}
  }

  let source: EventSource | null = null
  let attempt = 0
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null
  let disconnectedTimer: ReturnType<typeof setTimeout> | null = null
  let closed = false

  const clearTimers = () => {
    if (reconnectTimer !== null) clearTimeout(reconnectTimer)
    if (disconnectedTimer !== null) clearTimeout(disconnectedTimer)
    reconnectTimer = null
    disconnectedTimer = null
  }

  const open = () => {
    if (closed) return

    source = new EventSource(EVENTS_URL, { withCredentials: true })

    source.onopen = () => {
      attempt = 0
      clearTimers()
      onStatus('connected')
    }

    source.onerror = () => {
      if (closed) return
      source?.close()
      source = null

      onStatus('reconnecting')
      if (disconnectedTimer === null) {
        disconnectedTimer = setTimeout(() => onStatus('disconnected'), DISCONNECTED_AFTER_MS)
      }

      const delay = BACKOFF_MS[Math.min(attempt, BACKOFF_MS.length - 1)]
      attempt += 1
      reconnectTimer = setTimeout(open, delay)
    }

    for (const type of EVENT_TYPES) {
      source.addEventListener(type, (raw: MessageEvent<string>) => {
        onEvent({ id: raw.lastEventId, type, data: parseData(raw.data) })
      })
    }
  }

  open()

  return () => {
    closed = true
    clearTimers()
    source?.close()
    source = null
  }
}

/** parseData 는 이벤트 본문을 JSON 으로 읽는다. 읽히지 않으면 원문을 그대로 둔다. */
function parseData(raw: string): unknown {
  try {
    return JSON.parse(raw)
  } catch {
    return raw
  }
}
