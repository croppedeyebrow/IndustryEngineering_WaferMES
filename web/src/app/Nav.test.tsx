/**
 * 파일: web/src/app/Nav.test.tsx
 * 목적: 메뉴가 역할별로만 나오고, 아직 없는 화면은 클릭할 수 없는 '준비 중'으로 보이는지 확인한다.
 * 기능:
 *   - "작업자에게는 작업 콘솔·LOT 목록·WIP 만 보여준다"
 *   - "생산 관리자에게는 기준정보까지 보여준다"
 *   - "품질 승인자에게는 보류함을 보여준다"
 *   - "기준정보 관리자에게는 기준정보를 먼저 보여준다"
 *   - "그 외 역할에게는 LOT 목록·WIP 만 보여준다"
 *   - "화면이 있는 메뉴만 링크이고 나머지는 준비 중 배지다"
 *   - "사용자 이름과 역할, 로그아웃 단추를 보여준다"
 * 연관:
 *   - web/src/app/Nav.tsx — 시험 대상
 *   - web/src/features/auth/useMe.ts — 로그인한 사용자 정보
 *   - web/src/features/auth/api.ts — 로그아웃 호출
 *   - web/src/app/AppShell.tsx — Nav 를 두는 레이아웃
 *   - web/src/app/routes.tsx — 기준정보 메뉴가 가리키는 /master/route
 *   - web/src/features/route/RoutePage.tsx — 그 화면
 *   - docs/ai-tasks/w01/W01-03-login.md — 역할별 메뉴 표
 *   - docs/ai-tasks/w02/W02-01-route-view.md — 기준정보 메뉴를 보는 역할
 *   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
 *   - 요구사항: FR-SEC-02, FR-MD-01
 */

import '@testing-library/jest-dom/vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, expect, test, vi } from 'vitest'

import { Nav } from './Nav'
import type { Me } from '../features/auth/api'
import { queryKeys } from '../lib/queryKeys'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

function renderNav(me: Me) {
  vi.stubGlobal('fetch', vi.fn(() => Promise.reject(new Error('시험에서는 네트워크를 쓰지 않는다'))))
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  client.setQueryData(queryKeys.auth.me(), me)

  render(
    <QueryClientProvider client={client}>
      <MemoryRouter>
        <Nav />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

/** menuNames 는 화면에 보이는 메뉴 이름을 순서대로 모은다. */
function menuNames(): string[] {
  return screen
    .getAllByTestId('nav-item')
    .map((item) => item.textContent?.replace('준비 중', '').trim() ?? '')
}

test('작업자에게는 작업 콘솔·LOT 목록·WIP 만 보여준다', () => {
  renderNav({ user_id: 'op01', display_name: '작업자1', roles: ['OPERATOR'] })

  expect(menuNames()).toEqual(['작업 콘솔', 'LOT 목록', 'WIP'])
  expect(screen.queryByText('기준정보')).not.toBeInTheDocument()
  expect(screen.queryByText('보류함')).not.toBeInTheDocument()
})

test('생산 관리자에게는 기준정보까지 보여준다', () => {
  renderNav({ user_id: 'pm01', display_name: '관리자1', roles: ['PRODUCTION_MANAGER'] })

  expect(menuNames()).toEqual(['LOT 목록', 'WIP', '작업 콘솔', '기준정보'])
})

test('품질 승인자에게는 보류함을 보여준다', () => {
  renderNav({ user_id: 'qa01', display_name: '승인자1', roles: ['QUALITY_APPROVER'] })

  expect(menuNames()).toEqual(['보류함', 'LOT 목록', 'WIP'])
})

test('기준정보 관리자에게는 기준정보를 먼저 보여준다', () => {
  renderNav({ user_id: 'md01', display_name: '기준정보1', roles: ['MASTERDATA_ADMIN'] })

  // W02-01 와이어프레임: 기준정보 화면 메뉴는 기준정보 관리자·생산 관리자가 본다.
  expect(menuNames()).toEqual(['기준정보', 'LOT 목록', 'WIP'])
})

test('그 외 역할에게는 LOT 목록·WIP 만 보여준다', () => {
  renderNav({ user_id: 'aud01', display_name: '감사1', roles: ['AUDITOR'] })

  expect(menuNames()).toEqual(['LOT 목록', 'WIP'])
})

test('화면이 있는 메뉴만 링크이고 나머지는 준비 중 배지다', () => {
  renderNav({ user_id: 'op01', display_name: '작업자1', roles: ['OPERATOR'] })

  // 화면이 들어오기 전에 링크를 만들어 두면 빈 화면으로 들어가 버린다 — 눌리지 않게 둔다.
  expect(screen.queryAllByRole('link')).toHaveLength(0)
  expect(screen.getAllByText('준비 중')).toHaveLength(3)

  cleanup()
  renderNav({ user_id: 'md01', display_name: '기준정보1', roles: ['MASTERDATA_ADMIN'] })

  // 기준정보 화면은 W02-01 에서 들어왔으므로 이것만 링크다.
  const links = screen.getAllByRole('link')
  expect(links).toHaveLength(1)
  expect(links[0]).toHaveTextContent('기준정보')
  expect(links[0]).toHaveAttribute('href', '/master/route')
  expect(screen.getAllByText('준비 중')).toHaveLength(2)
})

test('사용자 이름과 역할, 로그아웃 단추를 보여준다', () => {
  renderNav({ user_id: 'op01', display_name: '작업자1', roles: ['OPERATOR'] })

  expect(screen.getByText('작업자1')).toBeInTheDocument()
  expect(screen.getByText('작업자')).toBeInTheDocument()
  expect(screen.getByRole('button', { name: '로그아웃' })).toBeInTheDocument()
})
