/**
 * 파일: web/src/lib/queryKeys.ts
 * 목적: TanStack Query 의 쿼리 키를 한 곳에서만 만들어, 무효화할 때 키가 어긋나지 않게 한다.
 * 기능:
 *   - queryKeys.system.status — ['system','status']
 *   - queryKeys.auth.me — ['auth','me']
 *   - queryKeys.route.active — ['route','active']
 *   - queryKeys.route.byId — ['route', routeRevId]
 * 연관:
 *   - web/src/components/StatusBar.tsx — 이 키로 상태를 읽는다
 *   - web/src/features/auth/useMe.ts — 이 키로 로그인한 사용자를 읽는다
 *   - web/src/app/AuthGuard.tsx — 로그인 여부 판단
 *   - web/src/app/Nav.tsx — 역할별 메뉴
 *   - web/src/features/route/RoutePage.tsx — 이 키로 활성 라우팅을 읽는다
 *   - web/src/features/route/api.ts — 같은 경로를 호출하는 쪽
 *   - web/src/lib/api.ts — 같은 경로를 호출하는 쪽
 *   - web/src/app/providers.tsx — QueryClient 설정
 *   - (예정 W02-02) web/src/lib/eventInvalidation.ts — 이벤트 → 이 키 무효화 연결
 *   - docs/ai-tasks/01-아키텍처.md — 3장 브라우저 캐시 표 (키·staleTime·무효화 이벤트)
 *   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
 *   - 요구사항: 없음 (기반 코드)
 */

/**
 * queryKeys 는 화면이 쓰는 모든 쿼리 키의 유일한 출처다.
 * 키를 문자열 배열로 직접 쓰지 않는다 — 무효화하는 쪽과 읽는 쪽이 조용히 어긋나는 것을 막기 위해서다.
 * 뒤 작업에서 키가 늘어날 때마다 01-아키텍처 3장 표와 함께 이 파일에 추가한다.
 */
export const queryKeys = {
  system: {
    /** 상태 표시줄이 10초마다 읽는 시스템 상태. */
    status: () => ['system', 'status'] as const,
  },
  auth: {
    /** 로그인한 사용자. 로그인·로그아웃이 직접 갱신하므로 staleTime 을 길게 둔다. */
    me: () => ['auth', 'me'] as const,
  },
  route: {
    /**
     * 활성 라우팅. 승인 개정은 바뀌지 않으므로 무효화할 일이 없다 —
     * 새 개정이 승인될 때만 바뀌고, 그것은 이 작업 범위가 아니다 (기준정보 편집 화면 없음).
     */
    active: () => ['route', 'active'] as const,
    /** 개정을 지정한 라우팅. LOT 이 고정한 개정을 그릴 때 쓴다 (W02-02 이후). */
    byId: (routeRevId: number) => ['route', routeRevId] as const,
  },
} as const
