/**
 * 파일: web/src/app/Home.tsx
 * 목적: 로그인 뒤 첫 화면 자리를 지킨다. 기능 화면이 들어오기 전까지의 안내만 둔다.
 * 기능: Home — 로그인 성공 안내와 다음 작업 예고
 * 연관:
 *   - web/src/app/routes.tsx — / 라우트가 이 화면을 그린다
 *   - web/src/app/AppShell.tsx — 이 화면을 감싸는 레이아웃
 *   - web/src/app/Nav.tsx — '준비 중'으로 적힌 메뉴 목록
 *   - web/src/index.css — placeholder 스타일
 *   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
 *   - 요구사항: FR-SEC-02
 */

/**
 * Home 은 로그인 뒤 첫 화면이다.
 * 호출: web/src/app/routes.tsx. W02-01 의 LOT 목록이 들어오면 이 자리를 넘긴다.
 */
export function Home() {
  return (
    <section className="placeholder">
      <h1>로그인되었습니다</h1>
      <p>
        위 상태 표시줄이 DB·실시간 연결·캐시·서버 시각을 보여줍니다. 메뉴에 '준비 중'으로 적힌
        화면은 다음 작업부터 차례로 들어옵니다.
      </p>
    </section>
  )
}
