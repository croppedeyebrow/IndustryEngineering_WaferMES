/**
 * 파일: web/src/App.tsx
 * 목적: 화면의 최상위 컴포넌트. 공급자와 라우터를 붙인다.
 * 기능: App — Providers + BrowserRouter + AppRoutes
 * 연관:
 *   - web/src/main.tsx — 이 컴포넌트를 #root 에 붙인다
 *   - web/src/app/providers.tsx — 쿼리 캐시·이벤트 스트림 공급자
 *   - web/src/app/routes.tsx — 경로와 화면을 잇는 표
 *   - web/src/app/AppShell.tsx — 상태 표시줄이 고정된 레이아웃 (가드 안쪽)
 *   - web/src/features/auth/LoginPage.tsx — /login 화면
 *   - web/src/App.test.tsx — 이 컴포넌트의 시험
 *   - web/src/index.css — 기본 스타일
 *   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
 *   - 요구사항: FR-SEC-02
 */

import { BrowserRouter } from 'react-router-dom'

import { Providers } from './app/providers'
import { AppRoutes } from './app/routes'

/**
 * App 은 앱의 최상위 화면이다.
 * 호출: web/src/main.tsx 의 createRoot().render().
 * 레이아웃은 라우트 표 안에 있다 — 로그인 화면은 상태 표시줄·메뉴 밖에 있어야 하기 때문이다.
 */
export default function App() {
  return (
    <Providers>
      <BrowserRouter>
        <AppRoutes />
      </BrowserRouter>
    </Providers>
  )
}
