/**
 * 파일: web/src/features/route/RoutePage.tsx
 * 목적: 활성 라우팅의 공정 흐름과 선택한 단계의 상세(규격·샘플·자격 장비·이동 규칙)를 보여준다.
 * 기능:
 *   - RoutePage: 머리글 + 흐름도 + 단계 상세 패널
 *   - StepDetail: 선택한 단계 상세 (내부)
 *   - transitionLabel, samplingLabel, specLabel: 화면 문구 만들기 (내부)
 * 연관:
 *   - web/src/features/route/RoutePage.test.tsx — 시험
 *   - web/src/features/route/api.ts — fetchActiveRoute·타입·EVIDENCE_LABELS
 *   - web/src/features/route/fixtures.ts — 시험용 같은 자료
 *   - web/src/components/RouteFlow.tsx — 흐름도
 *   - web/src/lib/queryKeys.ts — ['route','active'] 키
 *   - web/src/lib/api.ts — ApiError (오류 문구 분기)
 *   - web/src/app/routes.tsx — /master/route 경로
 *   - web/src/app/Nav.tsx — 기준정보 메뉴가 이 화면을 가리킨다
 *   - web/src/index.css — .route-* · .step-detail 스타일
 *   - internal/masterdata/handlers.go — 이 응답을 만드는 서버
 *   - internal/app/masterdata_handlers_test.go — 서버 쪽 같은 형식 시험
 *   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
 *   - 요구사항: FR-MD-01, FR-MD-02
 */

import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'

import { RouteFlow } from '../../components/RouteFlow'
import { queryKeys } from '../../lib/queryKeys'
import {
  EVIDENCE_LABELS,
  fetchActiveRoute,
  type RouteView,
  type SpecView,
  type StepView,
  type TransitionView,
} from './api'

/** 재작업 조건을 화면 문구로 바꾼다. ALWAYS 는 조건이 없으므로 적지 않는다. */
const CONDITION_LABELS: Record<string, string> = {
  REWORK_LT_LIMIT: '재작업 한도 미만',
  REWORK_AT_LIMIT: '재작업 한도 도달',
}

/**
 * RoutePage 는 /master/route 화면이다.
 * 호출: web/src/app/routes.tsx. 모든 역할이 볼 수 있다 — 작업자도 자기 다음 단계를 알아야 한다.
 *
 * 선택한 단계를 화면이 들고 있고 흐름도는 표시만 한다. 처음에는 첫 단계를 고른다 —
 * 빈 상세 패널을 보여주면 화면이 반쯤 비어 보이고, 무엇을 눌러야 하는지도 알기 어렵다.
 */
export function RoutePage() {
  const [picked, setPicked] = useState<string | null>(null)
  const { data: route, isPending, isError } = useQuery({
    queryKey: queryKeys.route.active(),
    queryFn: ({ signal }) => fetchActiveRoute(signal),
  })

  if (isPending) {
    return <p className="route-loading">공정 흐름을 불러오는 중…</p>
  }

  if (isError || !route) {
    return (
      <p className="route-error" role="alert">
        공정 흐름을 불러올 수 없습니다. 기준정보가 들어갔는지 확인해 주세요 (wafermes seed).
      </p>
    )
  }

  const selectedCode = picked ?? route.steps[0]?.step_code ?? ''
  const selectedStep = route.steps.find((step) => step.step_code === selectedCode)

  return (
    <section className="route-page" aria-label="공정 흐름">
      <header className="route-header" data-testid="route-header">
        <h2 className="route-title">
          <span className="route-code">{route.code}</span>
          <span className="route-rev">r{route.rev}</span>
        </h2>
        {/* 와이어프레임의 머리글 한 줄: 제품 · 상태 · 재작업 한도.
            dt/dd 로 쪼개면 "재작업 한도"와 숫자가 붙어 읽히므로 한 덩어리로 적는다. */}
        <ul className="route-chips">
          <li className="route-chip">{route.product_code}</li>
          <li className="route-chip" data-status={route.status}>
            {route.status}
          </li>
          <li className="route-chip">{`재작업 한도 ${route.rework_limit}`}</li>
        </ul>
      </header>

      <RouteFlow route={route} selected={selectedCode} onSelect={(step) => setPicked(step.step_code)} />

      {selectedStep ? <StepDetail route={route} step={selectedStep} /> : null}
    </section>
  )
}

/** StepDetailProps 는 상세 패널이 받는 값이다. */
type StepDetailProps = {
  route: RouteView
  step: StepView
}

/**
 * StepDetail 은 선택한 단계의 공정·레시피·증거·자격 장비·규격·샘플·이동 규칙을 보여준다.
 * 와이어프레임의 '선택한 단계' 칸이며, 작업자가 Track-in 전에 확인해야 하는 값이 모두 여기 있다.
 */
function StepDetail({ route, step }: StepDetailProps) {
  const transitions = route.transitions.filter((transition) => transition.from === step.step_code)
  const qTime = route.q_time.filter((rule) => rule.from === step.step_code)

  return (
    <section className="step-detail" data-testid="step-detail" aria-label="선택한 단계">
      <h3 className="step-detail-title">{`${step.step_code} ${step.name}`}</h3>

      <dl className="step-detail-grid">
        <dt>공정</dt>
        <dd>{step.process_code}</dd>

        <dt>레시피</dt>
        <dd>{step.recipe || '없음'}</dd>

        <dt>완료 증거</dt>
        <dd>{EVIDENCE_LABELS[step.evidence] ?? step.evidence}</dd>

        <dt>자격 장비</dt>
        <dd>{step.qualified_equipment.length > 0 ? step.qualified_equipment.join(', ') : '없음'}</dd>

        <dt>규격</dt>
        <dd>
          {step.specs.length > 0 ? (
            <ul className="step-detail-list">
              {step.specs.map((spec) => (
                <li key={spec.item}>{specLabel(spec)}</li>
              ))}
            </ul>
          ) : (
            '계측 없음'
          )}
        </dd>

        <dt>샘플</dt>
        <dd>{samplingLabel(step)}</dd>

        <dt>자재</dt>
        <dd>{step.needs_material ? '사용 (차감 대상)' : '사용하지 않음'}</dd>

        <dt>이동</dt>
        <dd>
          <ul className="step-detail-list">
            {transitions.map((transition) => (
              <li key={`${transition.judgement}-${transition.condition}`}>{transitionLabel(transition)}</li>
            ))}
          </ul>
        </dd>

        {step.rework_only ? (
          <>
            <dt>구분</dt>
            <dd>재작업 전용 단계 (정상 흐름에서는 지나지 않는다)</dd>
          </>
        ) : null}

        {qTime.length > 0 ? (
          <>
            <dt>Q-time</dt>
            <dd>
              <ul className="step-detail-list">
                {qTime.map((rule) => (
                  <li key={`${rule.from}-${rule.to}`}>
                    {`${rule.to} 까지 ${rule.limit_minutes}분 · 경고 ${Math.round(rule.warn_ratio * 100)}% · 재세정 한도 ${rule.reclean_limit}`}
                  </li>
                ))}
              </ul>
            </dd>
          </>
        ) : null}
      </dl>
    </section>
  )
}

/** specLabel 은 규격 한 줄을 만든다 (경계값은 합격이다). */
function specLabel(spec: SpecView): string {
  return `${spec.item} ${spec.lsl} ~ ${spec.usl} ${spec.unit}`
}

/**
 * samplingLabel 은 샘플 계획을 한 줄로 만든다.
 * '계측 없음'(계획 자체가 없음)과 '전수'(계획이 있고 전부)는 다른 뜻이므로 다르게 적는다.
 */
function samplingLabel(step: StepView): string {
  if (step.sample_all) return '전수'
  if (step.sample_slots.length > 0) return `슬롯 ${step.sample_slots.join(', ')}`
  return '계측 없음'
}

/** transitionLabel 은 이동 규칙 한 줄을 만든다 (보류는 사유, 완료는 끝). */
function transitionLabel(transition: TransitionView): string {
  const target =
    transition.kind === 'HOLD'
      ? `보류(${transition.hold_reason})`
      : transition.kind === 'END'
        ? '완료'
        : transition.to

  const condition = CONDITION_LABELS[transition.condition]
  const suffix = condition ? ` · ${condition}` : ''
  return `${transition.judgement} → ${target}${suffix}`
}
