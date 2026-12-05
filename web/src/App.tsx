/**
 * 파일: web/src/App.tsx
 * 목적: 화면의 최상위 컴포넌트. 지금은 제목만 있는 빈 앱이다.
 * 기능: App — 제목 "WaferMES" 를 그린다
 * 연관:
 *   - web/src/main.tsx — 이 컴포넌트를 #root 에 붙인다
 *   - web/src/App.test.tsx — 이 컴포넌트의 시험
 *   - web/src/index.css — 기본 스타일
 *   - (예정 W01-02) web/src/features/status/StatusBar.tsx — 상태 표시줄이 여기에 들어온다
 *   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
 *   - 요구사항: 없음 (기반 코드)
 */

/**
 * App 은 앱의 최상위 화면이다.
 * 호출: web/src/main.tsx 의 createRoot().render().
 * W01-02 에서 이 아래에 시스템 상태 표시줄이 들어간다.
 */
export default function App() {
  return (
    <main>
      <h1>WaferMES</h1>
    </main>
  )
}
