/**
 * 파일: web/src/App.test.tsx
 * 목적: 최상위 화면이 로그인 여부에 따라 로그인 화면 또는 레이아웃(상태 표시줄·메뉴·본문)을 그리는지 확인한다.
 * 기능:
 *   - "로그인하지 않았으면 로그인 화면을 보여준다"
 *   - "로그인했으면 제품 이름·상태 표시줄·메뉴·본문을 그린다"
 * 연관:
 *   - web/src/App.tsx — 시험 대상
 *   - web/src/app/routes.tsx — 경로와 화면을 잇는 표
 *   - web/src/app/AuthGuard.tsx — 로그인 확인
 *   - web/src/app/AppShell.tsx — 레이아웃
 *   - web/src/app/Nav.tsx — 역할별 메뉴
 *   - web/src/app/Home.tsx — 로그인 뒤 첫 화면
 *   - web/src/app/providers.tsx — 공급자 (jsdom 에는 EventSource 가 없어 '끊김'으로 뜬다)
 *   - web/src/components/StatusBar.tsx — 함께 그려지는 상태 표시줄
 *   - web/src/components/StatusBar.test.tsx — 상태별 표시는 그쪽에서 확인
 *   - web/src/app/Nav.test.tsx — 역할별 메뉴는 그쪽에서 확인
 *   - web/vite.config.ts — test.environment jsdom 설정
 *   - web/package.json — npm test (vitest run)
 *   - .github/workflows/ci.yml — web job 이 실행
 *   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
 *   - 요구사항: FR-SEC-02
 */

import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'

import App from './App'

// Vitest 를 globals 없이 쓰므로 Testing Library 의 자동 정리가 등록되지 않는다 — 직접 비운다.
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  window.history.pushState({}, '', '/')
})

/** stubApi 는 경로별 응답을 정해 둔 fetch 를 심는다. */
function stubApi(responses: Record<string, { status: number; body: unknown }>) {
  vi.stubGlobal(
    'fetch',
    vi.fn((input: string) => {
      const answer = responses[input]
      if (!answer) return Promise.reject(new Error(`시험에서 준비하지 않은 호출: ${input}`))
      return Promise.resolve(
        new Response(JSON.stringify(answer.body), {
          status: answer.status,
          headers: {
            'Content-Type': answer.status >= 400 ? 'application/problem+json' : 'application/json',
          },
        }),
      )
    }),
  )
}

test('로그인하지 않았으면 로그인 화면을 보여준다', async () => {
  stubApi({
    '/api/v1/me': {
      status: 401,
      body: { type: 'about:blank', title: '로그인이 필요합니다', status: 401, code: 'UNAUTHENTICATED' },
    },
  })

  render(<App />)

  expect(await screen.findByRole('heading', { name: 'WaferMES 로그인' })).toBeInTheDocument()
  expect(screen.queryByText('실시간 끊김')).not.toBeInTheDocument()
})

test('로그인했으면 제품 이름·상태 표시줄·메뉴·본문을 그린다', async () => {
  stubApi({
    '/api/v1/me': {
      status: 200,
      body: { user_id: 'op01', display_name: '작업자1', roles: ['OPERATOR'] },
    },
    '/api/v1/system/status': {
      status: 200,
      body: {
        db: 'ok',
        db_latency_ms: 2,
        server_time: '2026-12-07T12:04:15Z',
        sse_clients: 1,
        cache: [],
        version: 'dev',
      },
    },
  })

  render(<App />)

  expect(await screen.findByRole('heading', { name: '로그인되었습니다' })).toBeInTheDocument()
  expect(screen.getByText('WaferMES')).toBeInTheDocument()
  expect(screen.getByRole('navigation', { name: '주 메뉴' })).toBeInTheDocument()
  expect(screen.getByRole('button', { name: '로그아웃' })).toBeInTheDocument()

  // jsdom 에는 EventSource 가 없으므로 실시간은 '끊김'으로 뜬다.
  expect(screen.getByRole('status')).toBeInTheDocument()
  expect(screen.getByText('실시간 끊김')).toBeInTheDocument()
})
