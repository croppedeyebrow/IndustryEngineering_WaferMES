/**
 * 파일: web/src/components/StatusBar.test.tsx
 * 목적: 상태 표시줄이 DB·실시간·캐시·서버 시각을 상태별로 바르게 보여주는지 확인한다.
 * 기능:
 *   - "정상이면 DB 정상·실시간 연결됨·캐시 적중률·서버 시각을 보여준다"
 *   - "DB 가 죽으면 DB 응답 없음을 보여준다"
 *   - "재연결 중이면 경고 문구를 아직 띄우지 않는다"
 *   - "끊기면 작업을 멈추라는 문구를 띄운다"
 *   - "캐시가 없으면 적중률 대신 — 를 보여준다"
 *   - "formatKST: UTC 시각을 한국 시간으로 바꾼다"
 * 연관:
 *   - web/src/components/StatusBar.tsx — 시험 대상
 *   - web/src/app/providers.tsx — EventsContext 로 실시간 상태를 주입
 *   - web/src/lib/queryKeys.ts — 쿼리 캐시에 상태를 심는 키
 *   - internal/app/system_handlers.go — 이 타입의 출처 (응답 형식이 바뀌면 둘 다 고친다)
 *   - internal/app/system_handlers_test.go — 서버 쪽 같은 형식 시험
 *   - web/vite.config.ts — jsdom 설정
 *   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
 *   - 요구사항: 없음 (기반 코드)
 */

import '@testing-library/jest-dom/vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import { EventsContext } from '../app/providers'
import type { EventsState } from '../app/providers'
import { queryKeys } from '../lib/queryKeys'
import { StatusBar, formatKST } from './StatusBar'
import type { SystemStatus } from './StatusBar'

const OK_STATUS: SystemStatus = {
  db: 'ok',
  db_latency_ms: 2,
  server_time: '2026-12-07T12:04:15Z',
  sse_clients: 3,
  cache: [{ name: 'session', hits: 92, misses: 8, size: 4 }],
  version: 'dev',
}

const CONNECTED: EventsState = { status: 'connected', serverTime: '2026-12-07T12:04:15Z' }

// Vitest 를 globals 없이 쓰므로 Testing Library 의 자동 정리가 등록되지 않는다 — 직접 비운다.
afterEach(cleanup)

beforeEach(() => {
  // 쿼리 캐시에 값을 심어 두므로 요청은 나가지 않는다. 혹시 나가도 시험이 네트워크를 타지 않게 막는다.
  vi.stubGlobal('fetch', vi.fn(() => Promise.reject(new Error('시험에서는 네트워크를 쓰지 않는다'))))
})

function renderStatusBar(status: SystemStatus | undefined, events: EventsState) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  if (status) {
    client.setQueryData(queryKeys.system.status(), status)
  }

  render(
    <QueryClientProvider client={client}>
      <EventsContext.Provider value={events}>
        <StatusBar />
      </EventsContext.Provider>
    </QueryClientProvider>,
  )
}

test('정상이면 DB 정상·실시간 연결됨·캐시 적중률·서버 시각을 보여준다', () => {
  renderStatusBar(OK_STATUS, CONNECTED)

  expect(screen.getByText('DB 정상')).toBeInTheDocument()
  expect(screen.getByText('실시간 연결됨')).toBeInTheDocument()
  expect(screen.getByText('캐시 적중 92%')).toBeInTheDocument()
  expect(screen.getByText('서버 12/07 21:04:15 KST')).toBeInTheDocument()
  expect(screen.queryByText(/연결이 끊겼습니다/)).not.toBeInTheDocument()
})

test('DB 가 죽으면 DB 응답 없음을 보여준다', () => {
  renderStatusBar({ ...OK_STATUS, db: 'down' }, CONNECTED)

  expect(screen.getByText('DB 응답 없음')).toBeInTheDocument()
  expect(screen.queryByText('DB 정상')).not.toBeInTheDocument()
})

test('재연결 중이면 경고 문구를 아직 띄우지 않는다', () => {
  renderStatusBar(OK_STATUS, { status: 'reconnecting', serverTime: OK_STATUS.server_time })

  expect(screen.getByText('재연결 중')).toBeInTheDocument()
  expect(screen.queryByText(/연결이 끊겼습니다/)).not.toBeInTheDocument()
})

test('끊기면 작업을 멈추라는 문구를 띄운다', () => {
  renderStatusBar(OK_STATUS, { status: 'disconnected', serverTime: null })

  expect(screen.getByText('실시간 끊김')).toBeInTheDocument()
  expect(screen.getByText('서버와 연결이 끊겼습니다. 작업을 잠시 멈추세요')).toBeInTheDocument()
  // 하트비트가 없으면 상태 API 가 준 시각으로 떨어진다.
  expect(screen.getByText('서버 12/07 21:04:15 KST')).toBeInTheDocument()
})

test('캐시가 없으면 적중률 대신 — 를 보여준다', () => {
  renderStatusBar({ ...OK_STATUS, cache: [] }, CONNECTED)

  expect(screen.getByText('캐시 —')).toBeInTheDocument()
})

test('formatKST: UTC 시각을 한국 시간으로 바꾼다', () => {
  expect(formatKST('2026-12-07T12:04:15Z')).toBe('12/07 21:04:15 KST')
  expect(formatKST('2027-01-01T15:00:00Z')).toBe('01/02 00:00:00 KST')
  expect(formatKST('시각이 아니다')).toBe('—')
})
