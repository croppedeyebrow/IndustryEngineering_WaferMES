/**
 * 파일: web/src/App.tsx
 * 목적: 화면의 최상위 컴포넌트. 공급자와 레이아웃을 붙이고 본문 자리를 남겨 둔다.
 * 기능: App — Providers + AppShell + 본문 자리
 * 연관:
 *   - web/src/main.tsx — 이 컴포넌트를 #root 에 붙인다
 *   - web/src/app/providers.tsx — 쿼리 캐시·이벤트 스트림 공급자
 *   - web/src/app/AppShell.tsx — 상태 표시줄이 고정된 레이아웃
 *   - web/src/App.test.tsx — 이 컴포넌트의 시험
 *   - web/src/index.css — 기본 스타일
 *   - (예정 W01-03) web/src/features/auth/LoginPage.tsx — 본문에 들어올 첫 화면
 *   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
 *   - 요구사항: 없음 (기반 코드)
 */

import { AppShell } from './app/AppShell'
import { Providers } from './app/providers'

/**
 * App 은 앱의 최상위 화면이다.
 * 호출: web/src/main.tsx 의 createRoot().render().
 * 본문은 아직 비어 있다 — W01-03 부터 기능 화면이 이 자리에 들어온다.
 */
export default function App() {
  return (
    <Providers>
      <AppShell>
        <section className="placeholder">
          <h1>기반 슬라이스 동작 중</h1>
          <p>
            위 상태 표시줄이 DB·실시간 연결·캐시·서버 시각을 보여줍니다. 기능 화면은 다음 작업부터 이
            자리에 들어옵니다.
          </p>
        </section>
      </AppShell>
    </Providers>
  )
}
