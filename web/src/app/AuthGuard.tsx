/**
 * 파일: web/src/app/AuthGuard.tsx
 * 목적: 로그인하지 않은 사용자가 업무 화면을 보지 못하게 하고 /login 으로 보낸다.
 * 기능: AuthGuard — 확인 중·미로그인·오류·통과의 네 상태
 * 연관:
 *   - web/src/features/auth/useMe.ts — 로그인 여부 판단
 *   - web/src/features/auth/LoginPage.tsx — 보내는 대상 화면
 *   - web/src/app/routes.tsx — 이 가드를 두는 라우트 표
 *   - web/src/app/AuthGuard.test.tsx — 이 가드의 시험
 *   - web/src/index.css — 안내 문구 스타일
 *   - internal/platform/auth/middleware.go — 서버 쪽 실제 차단
 *   - internal/app/auth_handlers.go — /me 의 401 응답
 *   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
 *   - 요구사항: FR-SEC-02
 */

import { Navigate, useLocation } from 'react-router-dom'
import type { ReactNode } from 'react'

import { useMe } from '../features/auth/useMe'

/**
 * AuthGuard 는 로그인한 사용자에게만 children 을 보여준다.
 * 호출: web/src/app/routes.tsx.
 *
 * 이 가드는 편의일 뿐이다 — 실제 차단은 서버의 라우트 권한이 하고,
 * 화면을 건너뛰어도 API 가 401·403 으로 막는다.
 */
export function AuthGuard({ children }: { children: ReactNode }) {
  const { isChecking, isUnauthenticated, error } = useMe()
  const location = useLocation()

  if (isChecking) {
    // 확인이 끝나기 전에 본문을 그리면, 로그인하지 않은 사람에게 화면이 한 번 스쳐 보인다.
    return <p className="placeholder">확인 중…</p>
  }

  if (isUnauthenticated) {
    const next = encodeURIComponent(location.pathname + location.search)
    return <Navigate to={`/login?next=${next}`} replace />
  }

  if (error) {
    return (
      <p className="placeholder" role="alert">
        로그인 상태를 확인할 수 없습니다. 잠시 뒤 새로 고쳐 주세요.
      </p>
    )
  }

  return <>{children}</>
}
