/**
 * 파일: web/src/app/AuthGuard.test.tsx
 * 목적: 로그인하지 않은 사용자가 어떤 화면에도 들어가지 못하고 /login 으로 보내지는지 확인한다.
 * 기능:
 *   - "로그인하지 않았으면 /login 으로 보낸다"
 *   - "가려던 경로를 next 로 넘긴다"
 *   - "로그인했으면 본문을 그린다"
 *   - "확인 중에는 본문을 그리지 않는다"
 * 연관:
 *   - web/src/app/AuthGuard.tsx — 시험 대상
 *   - web/src/features/auth/useMe.ts — 로그인 여부 판단
 *   - web/src/features/auth/api.ts — fetchMe 호출
 *   - web/src/app/routes.tsx — 이 가드를 두는 라우트 표
 *   - internal/app/auth_handlers.go — /api/v1/me 의 401 응답
 *   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
 *   - 요구사항: FR-SEC-02
 */

import '@testing-library/jest-dom/vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, expect, test, vi } from 'vitest'

import { AuthGuard } from './AuthGuard'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

/** LoginStub 은 /login 으로 보내졌는지와 next 질의를 보여준다. */
function LoginStub() {
  const location = useLocation()
  return <p>로그인 화면{location.search}</p>
}

function renderGuard(status: number, body: unknown, startAt = '/wip') {
  vi.stubGlobal(
    'fetch',
    vi.fn(() =>
      Promise.resolve(
        new Response(JSON.stringify(body), {
          status,
          headers: {
            'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json',
          },
        }),
      ),
    ),
  )
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })

  render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={[startAt]}>
        <Routes>
          <Route path="/login" element={<LoginStub />} />
          <Route
            path="/wip"
            element={
              <AuthGuard>
                <h1>WIP 화면</h1>
              </AuthGuard>
            }
          />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

test('로그인하지 않았으면 /login 으로 보낸다', async () => {
  renderGuard(401, { type: 'about:blank', title: '인증이 필요합니다', status: 401, code: 'UNAUTHENTICATED' })

  expect(await screen.findByText(/로그인 화면/)).toBeInTheDocument()
  expect(screen.queryByRole('heading', { name: 'WIP 화면' })).not.toBeInTheDocument()
})

test('가려던 경로를 next 로 넘긴다', async () => {
  renderGuard(
    401,
    { type: 'about:blank', title: '인증이 필요합니다', status: 401, code: 'UNAUTHENTICATED' },
    '/wip',
  )

  // 로그인한 뒤 원래 가려던 화면으로 돌아가게 하려고 경로를 넘긴다.
  expect(await screen.findByText('로그인 화면?next=%2Fwip')).toBeInTheDocument()
})

test('로그인했으면 본문을 그린다', async () => {
  renderGuard(200, { user_id: 'op01', display_name: '작업자1', roles: ['OPERATOR'] })

  expect(await screen.findByRole('heading', { name: 'WIP 화면' })).toBeInTheDocument()
})

test('확인 중에는 본문을 그리지 않는다', async () => {
  renderGuard(200, { user_id: 'op01', display_name: '작업자1', roles: ['OPERATOR'] })

  // 첫 렌더에서는 아직 /me 응답이 없다 — 본문을 먼저 그리면 로그인 안 한 사람에게 화면이 스쳐 보인다.
  expect(screen.queryByRole('heading', { name: 'WIP 화면' })).not.toBeInTheDocument()
  expect(screen.getByText('확인 중…')).toBeInTheDocument()

  await waitFor(() => {
    expect(screen.getByRole('heading', { name: 'WIP 화면' })).toBeInTheDocument()
  })
})
