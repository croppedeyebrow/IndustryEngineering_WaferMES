/**
 * 파일: web/src/App.test.tsx
 * 목적: 프론트 시험 환경(Vitest + jsdom + Testing Library)이 실제로 도는지 증명한다.
 * 기능: "제목을 그린다" — App 을 렌더링하고 제목 "WaferMES" 가 보이는지 확인
 * 연관:
 *   - web/src/App.tsx — 시험 대상
 *   - web/vite.config.ts — test.environment jsdom 설정
 *   - web/package.json — npm test (vitest run)
 *   - .github/workflows/ci.yml — web job 이 실행
 *   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
 *   - 요구사항: 없음 (기반 코드)
 */

import '@testing-library/jest-dom/vitest'
import { render, screen } from '@testing-library/react'
import { expect, test } from 'vitest'
import App from './App'

test('제목을 그린다', () => {
  render(<App />)
  expect(screen.getByRole('heading', { name: 'WaferMES' })).toBeInTheDocument()
})
