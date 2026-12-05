/**
 * 파일: web/src/app/AppShell.tsx
 * 목적: 모든 화면이 공유하는 레이아웃을 둔다 — 맨 위에 상태 표시줄이 고정되고 아래가 본문이다.
 * 기능: AppShell — 제품 이름, StatusBar, 역할별 메뉴, 본문 영역
 * 연관:
 *   - web/src/components/StatusBar.tsx — 맨 위에 고정되는 상태 표시줄
 *   - web/src/app/providers.tsx — 이 레이아웃을 감싸는 공급자
 *   - web/src/app/Nav.tsx — 역할별 메뉴와 로그아웃
 *   - web/src/app/routes.tsx — AppShell 을 쓰는 쪽 (가드 안쪽)
 *   - web/src/app/AuthGuard.tsx — 이 레이아웃 앞에서 로그인을 확인한다
 *   - web/src/index.css — 레이아웃 스타일
 *   - web/src/App.test.tsx — 레이아웃이 그려지는지 시험
 *   - docs/ai-tasks/w01/W01-02-system-status.md — 와이어프레임
 *   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
 *   - 요구사항: FR-SEC-02
 */

import type { ReactNode } from 'react'

import { StatusBar } from '../components/StatusBar'
import { Nav } from './Nav'

/**
 * AppShell 은 상태 표시줄을 맨 위에 고정하고 그 아래에 메뉴와 본문을 그린다.
 * 호출: web/src/app/routes.tsx (로그인 가드 안쪽). 현장 단말에서 작업자가 연결 상태를
 * 언제나 볼 수 있게 하기 위해 상태 표시줄은 어떤 화면에서도 사라지지 않는다.
 */
export function AppShell({ children }: { children: ReactNode }) {
  return (
    <div className="app-shell">
      <header className="app-header">
        <span className="app-brand">WaferMES</span>
        <StatusBar />
      </header>
      <Nav />
      <main className="app-main">{children}</main>
    </div>
  )
}
