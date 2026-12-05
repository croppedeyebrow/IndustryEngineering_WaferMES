/**
 * 파일: web/src/app/routes.tsx
 * 목적: 화면 경로를 한 곳에 모아, 어떤 화면이 로그인 뒤에 있는지 한눈에 보이게 한다.
 * 기능: AppRoutes — /login 과 / (가드 안쪽)
 * 연관:
 *   - web/src/App.tsx — 이 라우트 표를 그린다
 *   - web/src/app/AuthGuard.tsx — / 아래를 감싸는 가드
 *   - web/src/features/auth/LoginPage.tsx — /login
 *   - web/src/app/AppShell.tsx — 가드 안쪽의 레이아웃
 *   - web/src/app/Nav.tsx — 메뉴가 가리킬 경로가 여기 늘어난다
 *   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
 *   - 요구사항: FR-SEC-02
 */

import { Navigate, Route, Routes } from 'react-router-dom'

import { LoginPage } from '../features/auth/LoginPage'
import { AppShell } from './AppShell'
import { AuthGuard } from './AuthGuard'
import { Home } from './Home'

/**
 * AppRoutes 는 경로와 화면을 잇는다.
 * 호출: web/src/App.tsx.
 *
 * 지금은 /login 과 / 둘뿐이다 — 메뉴에 '준비 중'으로 적힌 화면들은
 * 빈 자리 라우트를 미리 만들지 않고, 각 화면이 들어오는 작업에서 여기 추가한다.
 * 로그인 화면은 레이아웃(상태 표시줄·메뉴) 밖에 둔다: 로그인하지 않은 사람에게
 * 보여줄 메뉴가 없고, 상태 표시줄의 /me 호출이 401 을 반복하게 되기 때문이다.
 */
export function AppRoutes() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route
        path="/"
        element={
          <AuthGuard>
            <AppShell>
              <Home />
            </AppShell>
          </AuthGuard>
        }
      />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
