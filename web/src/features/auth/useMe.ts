/**
 * 파일: web/src/features/auth/useMe.ts
 * 목적: 로그인한 사용자를 한 곳에서 읽어, 화면마다 /me 를 따로 부르지 않게 한다.
 * 기능:
 *   - ME_STALE_MS: /me 를 다시 읽지 않는 시간
 *   - useMe: 로그인한 사용자 쿼리 (로딩·미로그인 구분)
 * 연관:
 *   - web/src/features/auth/api.ts — fetchMe
 *   - web/src/lib/queryKeys.ts — ['auth','me'] 키
 *   - web/src/lib/api.ts — ApiError (401 판단)
 *   - web/src/app/AuthGuard.tsx — 이 훅으로 로그인 여부를 본다
 *   - web/src/app/Nav.tsx — 이 훅으로 역할별 메뉴를 고른다
 *   - web/src/features/auth/LoginPage.tsx — 로그인 성공 뒤 이 캐시를 채운다
 *   - web/src/app/AuthGuard.test.tsx — 미로그인 전환 시험
 *   - docs/ai-tasks/01-아키텍처.md — 3장 브라우저 캐시 정책
 *   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
 *   - 요구사항: FR-SEC-02
 */

import { useQuery } from '@tanstack/react-query'

import { ApiError } from '../../lib/api'
import { queryKeys } from '../../lib/queryKeys'
import { fetchMe } from './api'
import type { Me } from './api'

/**
 * ME_STALE_MS 는 /me 를 다시 읽지 않는 시간이다 (5분).
 * 세션이 바뀌는 사건(로그인·로그아웃)은 코드가 직접 캐시를 갱신하므로 자주 읽을 이유가 없다.
 * 세션 만료는 다음 업무 호출의 401 로 드러난다.
 */
export const ME_STALE_MS = 5 * 60 * 1000

/**
 * useMe 는 로그인한 사용자를 읽는다.
 * 호출: AuthGuard, Nav. 401 은 "로그인하지 않음"이라는 답이므로 다시 시도하지 않는다 —
 * 재시도하면 로그인 화면이 뜨기까지 그만큼 늦어진다.
 */
export function useMe() {
  const query = useQuery<Me, ApiError>({
    queryKey: queryKeys.auth.me(),
    queryFn: ({ signal }) => fetchMe(signal),
    staleTime: ME_STALE_MS,
    retry: (_failureCount, error) => error.status !== 401 && _failureCount < 1,
  })

  return {
    /** 로그인한 사용자. 아직 모르거나 로그인하지 않았으면 undefined. */
    me: query.data,
    /** 첫 확인이 끝나지 않았다 — 이때 본문을 그리면 화면이 스쳐 보인다. */
    isChecking: query.isPending,
    /** 서버가 401 로 답했다 (로그인하지 않음). */
    isUnauthenticated: query.isError && query.error.status === 401,
    /** 401 이 아닌 오류 (서버·네트워크 문제). */
    error: query.isError && query.error.status !== 401 ? query.error : undefined,
  }
}
