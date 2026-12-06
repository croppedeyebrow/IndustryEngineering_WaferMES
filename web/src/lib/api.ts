/**
 * 파일: web/src/lib/api.ts
 * 목적: 백엔드 호출을 한 곳으로 모아, problem+json 오류를 화면이 다루기 쉬운 예외로 바꾼다.
 * 기능:
 *   - ApiError: 상태·코드·사유 배열을 담은 예외
 *   - Reason, Problem: 서버 오류 본문 타입
 *   - apiGet, apiPost: GET·POST 래퍼 (POST 는 멱등키 헤더)
 *   - apiPostWithoutKey: 멱등키 없는 POST (인증 API 전용)
 * 연관:
 *   - internal/platform/httpx/response.go — 이 코드가 읽는 problem+json 을 쓰는 쪽
 *   - internal/platform/apperr/apperr.go — code·reasons 의 출처
 *   - internal/app/system_handlers.go — 지금 호출하는 유일한 API
 *   - web/src/components/StatusBar.tsx — apiGet 사용처
 *   - web/src/features/auth/api.ts — apiGet·apiPostWithoutKey 사용처
 *   - web/src/features/route/api.ts — apiGet 사용처 (기준정보 조회)
 *   - web/src/lib/queryKeys.ts — 같은 API 의 쿼리 키
 *   - web/vite.config.ts — /api 를 :8080 으로 넘기는 개발 프록시
 *   - (예정 W02-02) web/src/lib/idempotency.ts — 멱등키 생성·보관
 *   - docs/ai-tasks/00-공통규칙.md — 3장 오류 규약
 *   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
 *   - 요구사항: 없음 (기반 코드)
 */

/** API 기본 경로. 개발에서는 Vite 프록시가 :8080 으로 넘긴다. */
const API_BASE = '/api/v1'

/** Reason 은 서버가 돌려준 거절 사유 하나다 (422 응답의 reasons 배열 요소). */
export type Reason = {
  code: string
  message: string
  contact_role?: string
}

/** Problem 은 RFC 9457 오류 본문이다. */
export type Problem = {
  type: string
  title: string
  status: number
  code?: string
  reasons?: Reason[]
  detail?: Record<string, unknown>
  request_id?: string
}

/**
 * ApiError 는 2xx 가 아닌 응답을 예외로 바꾼 것이다.
 * 화면은 code 로 분기하고 reasons 를 목록으로 보여준다 — 위반 사유를 하나만 보여주면
 * 작업자가 고치고 다시 눌렀을 때 또 거절당한다.
 */
export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly reasons: Reason[]
  readonly detail: Record<string, unknown>
  readonly requestId: string

  constructor(problem: Problem) {
    super(problem.title)
    this.name = 'ApiError'
    this.status = problem.status
    this.code = problem.code ?? ''
    this.reasons = problem.reasons ?? []
    this.detail = problem.detail ?? {}
    this.requestId = problem.request_id ?? ''
  }
}

/**
 * apiGet 은 조회 API 를 부른다.
 * 호출: TanStack Query 의 queryFn. 오류는 ApiError 로 throw 하므로 Query 가 알아서 상태를 잡는다.
 */
export async function apiGet<T>(path: string, signal?: AbortSignal): Promise<T> {
  const response = await fetch(API_BASE + path, {
    method: 'GET',
    headers: { Accept: 'application/json' },
    credentials: 'same-origin',
    signal,
  })
  return readResponse<T>(response)
}

/**
 * apiPost 은 쓰기 API 를 부른다.
 * 호출: 화면의 mutation. 쓰기 API 는 멱등키가 필수이므로 키를 반드시 넘긴다 (00-공통규칙 3장).
 */
export async function apiPost<T>(path: string, body: unknown, idempotencyKey: string): Promise<T> {
  const response = await fetch(API_BASE + path, {
    method: 'POST',
    headers: {
      Accept: 'application/json',
      'Content-Type': 'application/json',
      'Idempotency-Key': idempotencyKey,
    },
    credentials: 'same-origin',
    body: JSON.stringify(body),
  })
  return readResponse<T>(response)
}

/**
 * apiPostWithoutKey 는 멱등키 없이 POST 한다 — 인증 API(로그인·로그아웃) 전용이다.
 * 업무 쓰기 API 는 반드시 apiPost 를 쓴다. 이름을 따로 둔 이유는,
 * 멱등키를 빼먹은 쓰기 호출이 코드 검토에서 바로 보이게 하기 위해서다.
 */
export async function apiPostWithoutKey<T>(path: string, body: unknown): Promise<T> {
  const response = await fetch(API_BASE + path, {
    method: 'POST',
    headers: {
      Accept: 'application/json',
      'Content-Type': 'application/json',
    },
    credentials: 'same-origin',
    body: JSON.stringify(body),
  })
  return readResponse<T>(response)
}

/** readResponse 는 응답을 읽어 성공이면 본문을, 실패면 ApiError 를 돌려준다. */
async function readResponse<T>(response: Response): Promise<T> {
  if (response.ok) {
    if (response.status === 204) {
      return undefined as T
    }
    return (await response.json()) as T
  }

  let problem: Problem = {
    type: 'about:blank',
    title: `요청이 실패했습니다 (${response.status})`,
    status: response.status,
  }
  try {
    problem = { ...problem, ...((await response.json()) as Problem) }
  } catch {
    // 본문이 JSON 이 아니면 위의 기본 문구를 쓴다 (예: 프록시가 돌려준 HTML 오류 쪽지).
  }
  throw new ApiError(problem)
}
