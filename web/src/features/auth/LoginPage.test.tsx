/**
 * 파일: web/src/features/auth/LoginPage.test.tsx
 * 목적: 로그인 화면이 입력을 보내고, 실패 사유를 사람 말로 보여주고, 성공하면 원래 가려던 곳으로 보내는지 확인한다.
 * 기능:
 *   - "아이디·비밀번호 입력과 로그인 단추를 보여준다 (빈 입력이면 단추는 잠긴다)"
 *   - "로그인에 성공하면 원래 가려던 화면으로 보낸다"
 *   - "아이디나 비밀번호가 틀리면 한 가지 문구만 보여준다"
 *   - "보내는 동안 단추를 잠근다"
 * 연관:
 *   - web/src/features/auth/LoginPage.tsx — 시험 대상
 *   - web/src/features/auth/api.ts — login 호출 (fetch 를 가로채 확인)
 *   - web/src/features/auth/useMe.ts — 로그인 뒤 캐시에 심는 키
 *   - web/src/app/routes.tsx — /login 라우트
 *   - internal/app/auth_handlers.go — 이 화면이 부르는 API
 *   - internal/app/auth_handlers_test.go — 서버 쪽 같은 수용 기준
 *   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
 *   - 요구사항: FR-SEC-02
 */

import '@testing-library/jest-dom/vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, expect, test, vi } from 'vitest'

import { LoginPage } from './LoginPage'

// Vitest 를 globals 없이 쓰므로 Testing Library 의 자동 정리가 등록되지 않는다 — 직접 비운다.
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

/** jsonResponse 는 fetch 가 돌려줄 응답을 만든다. */
function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' },
  })
}

/** fillAndSubmit 은 아이디·비밀번호를 채우고 로그인 단추를 누른다. */
function fillAndSubmit(userId: string, password: string) {
  fireEvent.change(screen.getByLabelText('아이디'), { target: { value: userId } })
  fireEvent.change(screen.getByLabelText('비밀번호'), { target: { value: password } })
  fireEvent.click(screen.getByRole('button', { name: '로그인' }))
}

function renderLogin(fetchMock: ReturnType<typeof vi.fn>) {
  vi.stubGlobal('fetch', fetchMock)
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })

  render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={['/login?next=%2Fwip']}>
        <Routes>
          <Route path="/login" element={<LoginPage />} />
          <Route path="/wip" element={<h1>WIP 화면</h1>} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
  return client
}

test('아이디·비밀번호 입력과 로그인 단추를 보여준다 (빈 입력이면 단추는 잠긴다)', () => {
  renderLogin(vi.fn())

  expect(screen.getByLabelText('아이디')).toBeInTheDocument()
  expect(screen.getByLabelText('비밀번호')).toHaveAttribute('type', 'password')

  // 빈 입력으로 보내면 서버가 400 으로 돌려줄 뿐이라, 보내기 전에 막는다.
  expect(screen.getByRole('button', { name: '로그인' })).toBeDisabled()

  fireEvent.change(screen.getByLabelText('아이디'), { target: { value: 'op01' } })
  fireEvent.change(screen.getByLabelText('비밀번호'), { target: { value: 'devpass' } })
  expect(screen.getByRole('button', { name: '로그인' })).toBeEnabled()
})

test('로그인에 성공하면 원래 가려던 화면으로 보낸다', async () => {
  const me = { user_id: 'op01', display_name: '작업자1', roles: ['OPERATOR'] }
  const fetchMock = vi.fn(() => Promise.resolve(jsonResponse(200, me)))
  renderLogin(fetchMock)

  fillAndSubmit('op01', 'devpass')

  await waitFor(() => {
    expect(screen.getByRole('heading', { name: 'WIP 화면' })).toBeInTheDocument()
  })

  expect(fetchMock).toHaveBeenCalledTimes(1)
  const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit]
  expect(url).toBe('/api/v1/auth/login')
  expect(init.method).toBe('POST')
  expect(JSON.parse(init.body as string)).toEqual({ user_id: 'op01', password: 'devpass' })
})

test('아이디나 비밀번호가 틀리면 한 가지 문구만 보여준다', async () => {
  const fetchMock = vi.fn(() =>
    Promise.resolve(
      jsonResponse(401, {
        type: 'about:blank',
        title: '인증이 필요합니다',
        status: 401,
        code: 'UNAUTHENTICATED',
      }),
    ),
  )
  renderLogin(fetchMock)

  fillAndSubmit('op01', '틀림')

  // 서버가 사용자 없음과 비밀번호 틀림을 구별하지 않으므로 화면도 한 문구만 쓴다.
  expect(await screen.findByRole('alert')).toHaveTextContent('아이디 또는 비밀번호가 올바르지 않습니다')
  expect(screen.queryByRole('heading', { name: 'WIP 화면' })).not.toBeInTheDocument()
})

test('보내는 동안 단추를 잠근다', async () => {
  let release: (value: Response) => void = () => {}
  const pending = new Promise<Response>((resolve) => {
    release = resolve
  })
  renderLogin(vi.fn(() => pending))

  fillAndSubmit('op01', 'devpass')

  // 두 번 눌러 세션이 두 개 생기는 것을 막는다.
  await waitFor(() => {
    expect(screen.getByRole('button', { name: '로그인 중…' })).toBeDisabled()
  })

  release(jsonResponse(200, { user_id: 'op01', display_name: '작업자1', roles: ['OPERATOR'] }))
})
