/**
 * 파일: web/src/components/RouteFlow.test.tsx
 * 목적: 공정 흐름도가 정상 흐름·재작업·보류를 그리고, 현재 단계와 강조 단계를 표시하는지 확인한다.
 * 기능:
 *   - "정상 흐름 단계를 seq 순서로 그린다"
 *   - "재작업 전용 단계는 재작업 줄에 따로 그린다"
 *   - "보류로 가는 판정은 단계 아래 꼬리표로 보여준다"
 *   - "Q-time 구간을 출발 단계에 표시한다"
 *   - "current 단계를 현재로 표시한다"
 *   - "highlight 단계를 강조한다"
 *   - "단계를 누르면 onSelect 가 그 단계를 받는다"
 * 연관:
 *   - web/src/components/RouteFlow.tsx — 시험 대상
 *   - web/src/features/route/RoutePage.tsx — 이 컴포넌트를 쓰는 화면
 *   - web/src/features/route/api.ts — RouteView 타입의 출처
 *   - internal/masterdata/handlers.go — 이 타입의 서버 쪽 출처
 *   - web/src/index.css — 흐름도 스타일
 *   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
 *   - 요구사항: FR-MD-01
 */

import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'

import { RouteFlow } from './RouteFlow'
import { DEMO_ROUTE } from '../features/route/fixtures'

afterEach(cleanup)

test('정상 흐름 단계를 seq 순서로 그린다', () => {
  render(<RouteFlow route={DEMO_ROUTE} />)

  const names = screen.getAllByTestId('flow-step').map((node) => node.getAttribute('data-step'))
  expect(names).toEqual(['S10', 'S20', 'S30', 'S40', 'S50', 'S60', 'S70'])
  expect(screen.getByText('세정')).toBeInTheDocument()
  expect(screen.getByText('완료')).toBeInTheDocument()
})

test('재작업 전용 단계는 재작업 줄에 따로 그린다', () => {
  render(<RouteFlow route={DEMO_ROUTE} />)

  const rework = screen.getByTestId('flow-rework')
  expect(rework).toHaveTextContent('R45')
  expect(rework).toHaveTextContent('감광막 제거')
  // 정상 흐름 줄에 R45 가 끼면 흐름이 실제보다 한 단계 길어 보인다.
  expect(screen.getAllByTestId('flow-step').map((n) => n.getAttribute('data-step'))).not.toContain('R45')
})

test('보류로 가는 판정은 단계 아래 꼬리표로 보여준다', () => {
  render(<RouteFlow route={DEMO_ROUTE} />)

  expect(screen.getByTestId('flow-hold-S30')).toHaveTextContent('THK_OOS')
  expect(screen.getByTestId('flow-hold-S50')).toHaveTextContent('REWORK_LIMIT')
  expect(screen.getByTestId('flow-hold-S70')).toHaveTextContent('DEFECT')
})

test('Q-time 구간을 출발 단계에 표시한다', () => {
  render(<RouteFlow route={DEMO_ROUTE} />)

  expect(screen.getByTestId('flow-qtime-S10')).toHaveTextContent('240분')
})

test('current 단계를 현재로 표시한다', () => {
  render(<RouteFlow route={DEMO_ROUTE} current="S40" />)

  const s40 = screen.getByTestId('flow-step-S40')
  expect(s40).toHaveAttribute('data-current', 'true')
  expect(s40).toHaveAccessibleName(/현재 단계/)
  expect(screen.getByTestId('flow-step-S10')).toHaveAttribute('data-current', 'false')
})

test('highlight 단계를 강조한다', () => {
  render(<RouteFlow route={DEMO_ROUTE} highlight={['S30', 'S50']} />)

  expect(screen.getByTestId('flow-step-S30')).toHaveAttribute('data-highlight', 'true')
  expect(screen.getByTestId('flow-step-S50')).toHaveAttribute('data-highlight', 'true')
  expect(screen.getByTestId('flow-step-S20')).toHaveAttribute('data-highlight', 'false')
})

test('단계를 누르면 onSelect 가 그 단계를 받는다', () => {
  const onSelect = vi.fn()
  render(<RouteFlow route={DEMO_ROUTE} onSelect={onSelect} />)

  fireEvent.click(screen.getByTestId('flow-step-S30'))
  expect(onSelect).toHaveBeenCalledTimes(1)
  expect(onSelect.mock.calls[0][0]).toMatchObject({ step_code: 'S30', name: '두께 계측' })
})

test('onSelect 가 없으면 단계는 누를 수 없다', () => {
  render(<RouteFlow route={DEMO_ROUTE} />)

  // LOT 상세에서 읽기 전용으로 재사용하므로, 누를 수 없을 때는 버튼으로 보이지 않아야 한다.
  expect(screen.queryAllByRole('button')).toHaveLength(0)
})
