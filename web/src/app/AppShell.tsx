/**
 * 파일: web/src/app/AppShell.tsx
 * 목적: 모든 화면이 공유하는 레이아웃을 둔다 — 맨 위에 상태 표시줄이 고정되고 아래가 본문이다.
 * 기능: AppShell — 제품 이름, StatusBar, 본문 영역
 * 연관:
 *   - web/src/components/StatusBar.tsx — 맨 위에 고정되는 상태 표시줄
 *   - web/src/app/providers.tsx — 이 레이아웃을 감싸는 공급자
 *   - web/src/App.tsx — AppShell 을 쓰는 쪽
 *   - web/src/index.css — 레이아웃 스타일
 *   - web/src/App.test.tsx — 레이아웃이 그려지는지 시험
 *   - (예정 W01-03) web/src/features/auth/LoginPage.tsx — 본문에 들어올 첫 화면
 *   - docs/ai-tasks/w01/W01-02-system-status.md — 와이어프레임
 *   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
 *   - 요구사항: 없음 (기반 코드)
 */

import type { ReactNode } from 'react'

import { StatusBar } from '../components/StatusBar'

/**
 * AppShell 은 상태 표시줄을 맨 위에 고정하고 그 아래에 본문을 그린다.
 * 호출: web/src/App.tsx. 현장 단말에서 작업자가 연결 상태를 언제나 볼 수 있게 하기 위해
 * 상태 표시줄은 어떤 화면에서도 사라지지 않는다.
 */
export function AppShell({ children }: { children: ReactNode }) {
  return (
    <div className="app-shell">
      <header className="app-header">
        <span className="app-brand">WaferMES</span>
        <StatusBar />
      </header>
      <main className="app-main">{children}</main>
    </div>
  )
}
