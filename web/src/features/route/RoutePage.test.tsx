/**
 * 파일: web/src/features/route/RoutePage.test.tsx
 * 목적: 공정 흐름 화면이 라우팅 머리글·흐름도·선택 단계 상세를 와이어프레임대로 보여주는지 확인한다.
 * 기능:
 *   - "라우팅 코드·개정·상태·재작업 한도를 머리글에 보여준다"
 *   - "첫 단계를 처음 선택해 상세를 보여준다"
 *   - "다른 단계를 누르면 상세가 그 단계로 바뀐다"
 *   - "규격·샘플 슬롯·자격 장비·이동 규칙을 보여준다"
 *   - "전수 검사 단계는 샘플을 전수로 보여준다"
 *   - "불러오는 중과 실패를 구분해 보여준다"
 * 연관:
 *   - web/src/features/route/RoutePage.tsx — 시험 대상
 *   - web/src/features/route/api.ts — fetchActiveRoute (fetch 를 가로채 확인)
 *   - web/src/features/route/fixtures.ts — 시험·시연용 라우팅 자료
 *   - web/src/components/RouteFlow.tsx — 화면이 쓰는 흐름도
 *   - web/src/lib/queryKeys.ts — ['route','active'] 키
 *   - internal/masterdata/handlers.go — 이 응답의 서버 쪽 출처
 *   - internal/app/masterdata_handlers_test.go — 서버 쪽 같은 형식 시험
 *   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
 *   - 요구사항: FR-MD-01, FR-MD-02
 */

import '@testing-library/jest-dom/vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'

import { RoutePage } from './RoutePage'
import { DEMO_ROUTE } from './fixtures'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

function renderRoutePage(answer: { status: number; body: unknown }) {
  vi.stubGlobal(
    'fetch',
    vi.fn(() =>
      Promise.resolve(
        new Response(JSON.stringify(answer.body), {
          status: answer.status,
          headers: {
            'Content-Type': answer.status >= 400 ? 'application/problem+json' : 'application/json',
          },
        }),
      ),
    ),
  )
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  render(
    <QueryClientProvider client={client}>
      <RoutePage />
    </QueryClientProvider>,
  )
}

test('불러오는 중과 실패를 구분해 보여준다', async () => {
  renderRoutePage({ status: 200, body: DEMO_ROUTE })
  expect(screen.getByText('공정 흐름을 불러오는 중…')).toBeInTheDocument()
  expect(await screen.findByText('R-WAFER-DEMO')).toBeInTheDocument()

  cleanup()
  renderRoutePage({
    status: 404,
    body: { type: 'about:blank', title: '대상을 찾을 수 없습니다', status: 404, code: 'NOT_FOUND' },
  })
  expect(await screen.findByRole('alert')).toHaveTextContent('공정 흐름을 불러올 수 없습니다')
})

test('라우팅 코드·개정·상태·재작업 한도를 머리글에 보여준다', async () => {
  renderRoutePage({ status: 200, body: DEMO_ROUTE })

  expect(await screen.findByText('R-WAFER-DEMO')).toBeInTheDocument()
  const header = screen.getByTestId('route-header')
  expect(header).toHaveTextContent('r1')
  expect(header).toHaveTextContent('APPROVED')
  expect(header).toHaveTextContent('재작업 한도 2')
})

test('첫 단계를 처음 선택해 상세를 보여준다', async () => {
  renderRoutePage({ status: 200, body: DEMO_ROUTE })

  // 아무것도 선택되지 않은 빈 패널을 보여주면 화면이 반쯤 비어 보인다.
  expect(await screen.findByTestId('step-detail')).toHaveTextContent('S10 세정')
})

test('다른 단계를 누르면 상세가 그 단계로 바뀐다', async () => {
  renderRoutePage({ status: 200, body: DEMO_ROUTE })
  await screen.findByTestId('step-detail')

  fireEvent.click(screen.getByTestId('flow-step-S30'))

  const detail = screen.getByTestId('step-detail')
  expect(detail).toHaveTextContent('S30 두께 계측')
  expect(screen.getByTestId('flow-step-S30')).toHaveAttribute('data-selected', 'true')
})

test('규격·샘플 슬롯·자격 장비·이동 규칙을 보여준다', async () => {
  renderRoutePage({ status: 200, body: DEMO_ROUTE })
  await screen.findByTestId('step-detail')

  fireEvent.click(screen.getByTestId('flow-step-S30'))
  const detail = screen.getByTestId('step-detail')

  expect(detail).toHaveTextContent('THK')
  expect(detail).toHaveTextContent('thk-r1')
  expect(detail).toHaveTextContent('작업자 확인')
  expect(detail).toHaveTextContent('MET-01')
  expect(detail).toHaveTextContent('THK_NM 95 ~ 105 nm')
  expect(detail).toHaveTextContent('슬롯 1, 7, 13, 19, 25')
  expect(detail).toHaveTextContent('PASS → S40')
  expect(detail).toHaveTextContent('FAIL → 보류(THK_OOS)')
})

test('전수 검사 단계는 샘플을 전수로 보여준다', async () => {
  renderRoutePage({ status: 200, body: DEMO_ROUTE })
  await screen.findByTestId('step-detail')

  fireEvent.click(screen.getByTestId('flow-step-S70'))
  expect(screen.getByTestId('step-detail')).toHaveTextContent('전수')
})
