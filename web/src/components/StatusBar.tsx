/**
 * 파일: web/src/components/StatusBar.tsx
 * 목적: 작업자가 'DB·실시간 연결이 괜찮은지'를 어느 화면에서나 바로 알게 한다.
 * 기능:
 *   - SystemStatus: 상태 API 응답 타입
 *   - CacheStat: 캐시 통계 타입
 *   - StatusBar: DB 상태, 실시간 연결 상태, 캐시 적중률, 서버 시각(KST)
 *   - formatKST: ISO 시각을 한국 시간 문자열로
 * 연관:
 *   - internal/app/system_handlers.go — 이 화면이 읽는 상태 API
 *   - web/src/lib/api.ts — apiGet
 *   - web/src/lib/queryKeys.ts — ['system','status']
 *   - web/src/app/providers.tsx — useEvents 로 실시간 연결 상태를 읽는다
 *   - web/src/app/AppShell.tsx — 이 컴포넌트를 맨 위에 고정하는 쪽
 *   - web/src/components/StatusBar.test.tsx — 상태별 표시 시험
 *   - web/src/index.css — 점 색·배치 스타일
 *   - internal/platform/cache/stats.go — 캐시 적중률의 출처
 *   - internal/platform/sse/hub.go — 하트비트의 server_time
 *   - docs/ai-tasks/w01/W01-02-system-status.md — 와이어프레임·상태별 표시
 *   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
 *   - 요구사항: 없음 (기반 코드)
 */

import { useQuery } from '@tanstack/react-query'

import { useEvents } from '../app/providers'
import { apiGet } from '../lib/api'
import { queryKeys } from '../lib/queryKeys'

/** 상태 API 가 돌려주는 캐시 통계 하나. */
export type CacheStat = {
  name: string
  hits: number
  misses: number
  size: number
}

/** 상태 API 응답 (internal/app/system_handlers.go 의 SystemStatus 와 같은 모양). */
export type SystemStatus = {
  db: string
  db_latency_ms: number
  server_time: string
  sse_clients: number
  cache: CacheStat[]
  version: string
}

/** 상태를 다시 읽는 주기 (01-아키텍처 3장: ['system','status'] staleTime 10s). */
const STATUS_REFETCH_MS = 10_000

/**
 * StatusBar 는 화면 맨 위에서 시스템 상태를 보여준다.
 * 호출: web/src/app/AppShell.tsx.
 * 서버 시각은 하트비트로 받은 값을 먼저 쓰고, 아직 없으면 상태 API 의 값을 쓴다 —
 * 하트비트가 끊기면 시각이 멈춘 것을 보고 작업자가 이상을 알아챌 수 있게 하기 위해서다.
 */
export function StatusBar() {
  const events = useEvents()

  const status = useQuery({
    queryKey: queryKeys.system.status(),
    queryFn: ({ signal }) => apiGet<SystemStatus>('/system/status', signal),
    staleTime: STATUS_REFETCH_MS,
    refetchInterval: STATUS_REFETCH_MS,
  })

  const dbOK = status.data?.db === 'ok'
  const serverTime = events.serverTime ?? status.data?.server_time ?? null

  return (
    <div className="status-bar" role="status" aria-live="polite">
      <span className="status-item">
        <span className={dotClass(status.isSuccess ? (dbOK ? 'ok' : 'bad') : 'unknown')} aria-hidden="true" />
        {status.isSuccess ? (dbOK ? 'DB 정상' : 'DB 응답 없음') : 'DB 확인 중'}
      </span>

      <span className="status-item">
        <span className={dotClass(connectionTone(events.status))} aria-hidden="true" />
        {connectionLabel(events.status)}
      </span>

      <span className="status-item">{cacheLabel(status.data?.cache)}</span>

      <span className="status-item">서버 {serverTime ? formatKST(serverTime) : '—'}</span>

      {events.status === 'disconnected' && (
        <span className="status-warning">서버와 연결이 끊겼습니다. 작업을 잠시 멈추세요</span>
      )}
    </div>
  )
}

/** dotClass 는 점 하나의 색 클래스를 돌려준다. */
function dotClass(tone: 'ok' | 'warn' | 'bad' | 'unknown'): string {
  return `status-dot status-dot--${tone}`
}

/** connectionTone 은 실시간 연결 상태를 점 색으로 바꾼다 (초록·주황·빨강). */
function connectionTone(status: string): 'ok' | 'warn' | 'bad' {
  if (status === 'connected') return 'ok'
  if (status === 'reconnecting') return 'warn'
  return 'bad'
}

/** connectionLabel 은 실시간 연결 상태를 작업자가 읽는 문장으로 바꾼다. */
function connectionLabel(status: string): string {
  if (status === 'connected') return '실시간 연결됨'
  if (status === 'reconnecting') return '재연결 중'
  return '실시간 끊김'
}

/**
 * cacheLabel 은 등록된 캐시 전체의 적중률을 한 문장으로 만든다.
 * 캐시가 없거나 아직 한 번도 조회되지 않았으면 '캐시 —' 로 둔다 —
 * 요청이 0건일 때 0% 라고 쓰면 캐시가 고장 난 것처럼 보이기 때문이다.
 */
function cacheLabel(stats: CacheStat[] | undefined): string {
  if (!stats || stats.length === 0) return '캐시 —'

  const hits = stats.reduce((sum, stat) => sum + stat.hits, 0)
  const misses = stats.reduce((sum, stat) => sum + stat.misses, 0)
  const total = hits + misses
  if (total === 0) return '캐시 —'

  return `캐시 적중 ${Math.round((hits / total) * 100)}%`
}

/**
 * formatKST 는 ISO 8601 시각을 한국 시간 문자열(MM/DD HH:MM:SS KST)로 바꾼다.
 * DB·API 는 UTC 로 주고받고 표시만 Asia/Seoul 로 바꾼다 (00-공통규칙 3장).
 */
export function formatKST(iso: string): string {
  const at = new Date(iso)
  if (Number.isNaN(at.getTime())) return '—'

  const parts = new Intl.DateTimeFormat('ko-KR', {
    timeZone: 'Asia/Seoul',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
  }).formatToParts(at)

  const get = (type: string) => parts.find((part) => part.type === type)?.value ?? '00'
  return `${get('month')}/${get('day')} ${get('hour')}:${get('minute')}:${get('second')} KST`
}
