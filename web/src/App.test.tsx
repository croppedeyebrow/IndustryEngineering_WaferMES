/**
 * 파일: web/src/App.test.tsx
 * 목적: 최상위 화면이 공급자·레이아웃·상태 표시줄까지 한 번에 그려지는지 확인한다.
 * 기능:
 *   - "제품 이름과 본문을 그린다"
 *   - "상태 표시줄이 언제나 함께 그려진다"
 * 연관:
 *   - web/src/App.tsx — 시험 대상
 *   - web/src/app/AppShell.tsx — 레이아웃
 *   - web/src/app/providers.tsx — 공급자 (jsdom 에는 EventSource 가 없어 '끊김'으로 뜬다)
 *   - web/src/components/StatusBar.tsx — 함께 그려지는 상태 표시줄
 *   - web/src/components/StatusBar.test.tsx — 상태별 표시는 그쪽에서 확인
 *   - web/vite.config.ts — test.environment jsdom 설정
 *   - web/package.json — npm test (vitest run)
 *   - .github/workflows/ci.yml — web job 이 실행
 *   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
 *   - 요구사항: 없음 (기반 코드)
 */

import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import App from './App'

// Vitest 를 globals 없이 쓰므로 Testing Library 의 자동 정리가 등록되지 않는다 — 직접 비운다.
afterEach(cleanup)

beforeEach(() => {
  // 상태 API 호출이 시험에서 네트워크를 타지 않게 한다.
  vi.stubGlobal('fetch', vi.fn(() => Promise.reject(new Error('시험에서는 네트워크를 쓰지 않는다'))))
})

test('제품 이름과 본문을 그린다', () => {
  render(<App />)

  expect(screen.getByText('WaferMES')).toBeInTheDocument()
  expect(screen.getByRole('heading', { name: '기반 슬라이스 동작 중' })).toBeInTheDocument()
})

test('상태 표시줄이 언제나 함께 그려진다', () => {
  render(<App />)

  // jsdom 에는 EventSource 가 없으므로 실시간은 '끊김'으로 뜬다.
  expect(screen.getByRole('status')).toBeInTheDocument()
  expect(screen.getByText('실시간 끊김')).toBeInTheDocument()
})
