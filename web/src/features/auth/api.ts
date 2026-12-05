/**
 * 파일: web/src/features/auth/api.ts
 * 목적: 로그인·로그아웃·내 정보 API 호출을 한 곳에 모은다.
 * 기능:
 *   - Me: /api/v1/me 응답 타입
 *   - login, logout, fetchMe: 인증 API 호출
 * 연관:
 *   - web/src/lib/api.ts — apiGet·apiPostWithoutKey·ApiError
 *   - web/src/features/auth/useMe.ts — fetchMe 를 쿼리로 감싼다
 *   - web/src/features/auth/LoginPage.tsx — login 사용처
 *   - web/src/app/Nav.tsx — logout 사용처
 *   - web/src/lib/queryKeys.ts — ['auth','me'] 키
 *   - internal/app/auth_handlers.go — 이 타입의 출처 (응답 형식이 바뀌면 둘 다 고친다)
 *   - internal/app/auth_handlers_test.go — 서버 쪽 같은 형식 시험
 *   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
 *   - 요구사항: FR-SEC-02
 */

import { apiGet, apiPostWithoutKey } from '../../lib/api'

/** Me 는 지금 로그인한 사용자다. 역할은 메뉴를 고르는 데만 쓰고, 차단은 서버가 한다. */
export type Me = {
  user_id: string
  display_name: string
  roles: string[]
}

/**
 * login 은 아이디·비밀번호를 보내고 세션 쿠키를 받는다.
 * 호출: 로그인 화면. 쿠키는 HttpOnly 라 코드가 읽지 않는다 — 성공 여부는 이 응답으로만 안다.
 * 오류: 실패하면 ApiError (401 UNAUTHENTICATED). 사용자 없음과 비밀번호 틀림은 구별되지 않는다.
 */
export function login(userId: string, password: string): Promise<Me> {
  return apiPostWithoutKey<Me>('/auth/login', { user_id: userId, password })
}

/**
 * logout 은 서버 세션을 끊고 쿠키를 비운다.
 * 호출: 상단 막대의 로그아웃 단추. 쿠키만 지우면 서버 세션이 남으므로 반드시 이 API 를 부른다.
 */
export function logout(): Promise<void> {
  return apiPostWithoutKey<void>('/auth/logout', {})
}

/**
 * fetchMe 는 지금 로그인한 사용자를 읽는다.
 * 호출: useMe 의 queryFn. 로그인하지 않았으면 ApiError(401) 가 던져진다 — 가드가 그것으로 판단한다.
 */
export function fetchMe(signal?: AbortSignal): Promise<Me> {
  return apiGet<Me>('/me', signal)
}
