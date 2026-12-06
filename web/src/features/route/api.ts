/**
 * 파일: web/src/features/route/api.ts
 * 목적: 기준정보 조회 API 의 응답 타입과 호출을 한 곳에 모아, 서버 형식과 화면이 어긋나지 않게 한다.
 * 기능:
 *   - SpecView, StepView, TransitionView, QTimeView, RouteView: 라우팅 응답 타입
 *   - EquipmentView: 장비 응답 타입
 *   - fetchActiveRoute, fetchRoute, fetchEquipment: 조회 API 호출
 *   - EVIDENCE_LABELS: 완료 증거 → 화면 문구
 * 연관:
 *   - web/src/lib/api.ts — apiGet·ApiError
 *   - web/src/lib/queryKeys.ts — ['route','active']·['route', id] 키
 *   - web/src/features/route/RoutePage.tsx — 이 호출을 쿼리로 감싸는 화면
 *   - web/src/features/route/fixtures.ts — 같은 타입의 시험·시연 자료
 *   - web/src/components/RouteFlow.tsx — RouteView 를 그리는 흐름도
 *   - internal/masterdata/handlers.go — 이 타입의 출처 (형식이 바뀌면 둘 다 고친다)
 *   - internal/app/masterdata_handlers_test.go — 서버 쪽 같은 형식 시험
 *   - internal/masterdata/load.go — 응답을 만드는 서비스
 *   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
 *   - 요구사항: FR-MD-01, FR-MD-02
 */

import { apiGet } from '../../lib/api'

/** SpecView 는 계측 항목 하나의 합격 범위다. 경계값은 합격이다 (LSL ≤ 값 ≤ USL). */
export type SpecView = {
  item: string
  lsl: number
  usl: number
  unit: string
}

/** StepView 는 라우팅 단계 하나다. 단계 상세 패널이 이 값만으로 그려진다. */
export type StepView = {
  step_code: string
  seq: number
  name: string
  process_code: string
  /** recipe 는 사람이 읽는 표시다 ("thk-r1" = 코드 thk 의 개정 1). */
  recipe: string
  evidence: string
  rework_only: boolean
  needs_material: boolean
  specs: SpecView[]
  /** sample_slots 는 계측할 슬롯 번호다. sample_all 이면 비어 있다. */
  sample_slots: number[]
  /** sample_all 은 전수 계측인지다. 계측 단계가 아니면 false 이고 슬롯도 비어 있다. */
  sample_all: boolean
  qualified_equipment: string[]
}

/** TransitionView 는 이동 규칙 하나다. kind 가 HOLD 면 to 가 비고 hold_reason 이 찬다. */
export type TransitionView = {
  from: string
  judgement: string
  condition: string
  kind: string
  to: string
  hold_reason: string
}

/** QTimeView 는 두 단계 사이에 허용되는 대기 시간이다. */
export type QTimeView = {
  from: string
  to: string
  limit_minutes: number
  warn_ratio: number
  reclean_limit: number
}

/** RouteView 는 라우팅 한 벌이다. 한 번의 응답으로 흐름도와 단계 상세를 모두 그린다. */
export type RouteView = {
  route_rev_id: number
  product_code: string
  code: string
  rev: number
  status: string
  rework_limit: number
  steps: StepView[]
  transitions: TransitionView[]
  q_time: QTimeView[]
}

/** EquipmentView 는 장비 하나와 그 자격 공정이다. */
export type EquipmentView = {
  id: string
  name: string
  state: string
  processes: string[]
}

/** EVIDENCE_LABELS 는 완료 증거를 화면 문구로 바꾼다 (내부 이름을 작업자에게 보이지 않게). */
export const EVIDENCE_LABELS: Record<string, string> = {
  SIMULATOR: '장비 보고',
  OPERATOR: '작업자 확인',
}

/**
 * fetchActiveRoute 는 활성 제품의 활성 라우팅을 읽는다.
 * 호출: RoutePage 의 queryFn. 시드를 돌리지 않았으면 ApiError(404) 가 던져진다.
 */
export function fetchActiveRoute(signal?: AbortSignal): Promise<RouteView> {
  return apiGet<RouteView>('/routes/active', signal)
}

/**
 * fetchRoute 는 개정을 지정해 라우팅을 읽는다.
 * 호출: LOT 이 고정한 개정을 그리는 화면 (W02-02 이후). 없는 개정은 ApiError(404) 다.
 */
export function fetchRoute(routeRevId: number, signal?: AbortSignal): Promise<RouteView> {
  return apiGet<RouteView>(`/routes/${routeRevId}`, signal)
}

/**
 * fetchEquipment 는 장비 목록과 자격 공정을 읽는다.
 * 호출: 장비 선택 화면 (W04-01). 자격 없는 장비도 나온다 — '왜 못 쓰는지'를 보여주기 때문이다.
 */
export function fetchEquipment(signal?: AbortSignal): Promise<EquipmentView[]> {
  return apiGet<EquipmentView[]>('/equipment', signal)
}
