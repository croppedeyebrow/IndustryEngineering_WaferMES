/**
 * 파일: web/src/components/RouteFlow.tsx
 * 목적: 라우팅 한 벌을 와이어프레임의 공정 흐름도로 그린다 (정상 흐름 가로, 재작업 아래, 보류는 꼬리표).
 * 기능:
 *   - RouteFlowProps: route·highlight·current·selected·onSelect
 *   - RouteFlow: 흐름도 본체
 *   - StepBox: 단계 박스 하나 (onSelect 가 있으면 단추, 없으면 읽기 전용)
 *   - holdsByStep, qTimeByStep, reworkPath: 꼬리표에 쓸 자료 정리 (내부)
 * 연관:
 *   - web/src/components/RouteFlow.test.tsx — 시험
 *   - web/src/features/route/RoutePage.tsx — 이 컴포넌트를 쓰는 화면
 *   - web/src/features/route/api.ts — RouteView·StepView 타입의 출처
 *   - web/src/features/route/fixtures.ts — 시험·시연용 라우팅 자료
 *   - web/src/index.css — .flow* 스타일 (순수 CSS, 그래프 라이브러리 없음)
 *   - internal/masterdata/handlers.go — 이 형식을 만드는 서버
 *   - (예정 W02-02) web/src/features/lots/LotDetailPage.tsx — current 로 LOT 위치를 표시해 재사용
 *   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
 *   - 요구사항: FR-MD-01
 */

import type { RouteView, StepView, TransitionView } from '../features/route/api'

/** RouteFlowProps 는 흐름도가 받는 값이다. */
export type RouteFlowProps = {
  /** 그릴 라우팅 한 벌. */
  route: RouteView
  /** 강조할 단계 코드 (예: 계측 단계, Q-time 위험 구간). */
  highlight?: string[]
  /** LOT 이 지금 있는 단계. 한 번에 하나뿐이므로 배열이 아니다. */
  current?: string
  /** 상세 패널이 보여주는 단계. 선택은 화면이 들고 있고 흐름도는 표시만 한다. */
  selected?: string
  /** 단계를 눌렀을 때 부른다. 없으면 단계를 누를 수 없다 (읽기 전용 재사용). */
  onSelect?: (step: StepView) => void
}

/**
 * RouteFlow 는 라우팅을 흐름도로 그린다.
 * 호출: RoutePage, 그리고 LOT 상세(W02-02 이후)가 current 를 주고 읽기 전용으로 재사용한다.
 *
 * 재작업 전용 단계를 정상 흐름 줄에서 빼는 이유: 흐름이 실제보다 한 단계 길어 보이고,
 * 작업자가 모든 LOT 이 R45 를 지난다고 오해하게 된다.
 * 그래프 라이브러리를 쓰지 않는다 — 단계가 열 개 안쪽이고, 배치가 고정이라 CSS 로 충분하다.
 */
export function RouteFlow({ route, highlight = [], current, selected, onSelect }: RouteFlowProps) {
  const mainSteps = route.steps.filter((step) => !step.rework_only)
  const reworkSteps = route.steps.filter((step) => step.rework_only)
  const holds = holdsByStep(route.transitions)
  const qTimes = qTimeByStep(route)
  const hasEnd = route.transitions.some((transition) => transition.kind === 'END')

  return (
    <div className="flow" data-testid="route-flow">
      <ol className="flow-row flow-main">
        {mainSteps.map((step, index) => (
          <li className="flow-cell" data-testid="flow-step" data-step={step.step_code} key={step.step_code}>
            <StepBox
              step={step}
              isCurrent={step.step_code === current}
              isHighlighted={highlight.includes(step.step_code)}
              isSelected={step.step_code === selected}
              onSelect={onSelect}
            />

            {qTimes.has(step.step_code) ? (
              <span className="flow-tail flow-tail-qtime" data-testid={`flow-qtime-${step.step_code}`}>
                {qTimes.get(step.step_code)}
              </span>
            ) : null}

            {holds.has(step.step_code) ? (
              <span className="flow-tail flow-tail-hold" data-testid={`flow-hold-${step.step_code}`}>
                {holds.get(step.step_code)}
              </span>
            ) : null}

            {index < mainSteps.length - 1 || hasEnd ? (
              <span className="flow-arrow" aria-hidden="true">
                →
              </span>
            ) : null}
          </li>
        ))}

        {hasEnd ? (
          <li className="flow-cell flow-cell-end">
            <span className="flow-terminal">완료</span>
          </li>
        ) : null}
      </ol>

      {reworkSteps.length > 0 ? (
        <ul className="flow-row flow-rework">
          {reworkSteps.map((step) => (
            <li className="flow-cell" data-testid="flow-rework" key={step.step_code}>
              <StepBox
                step={step}
                isCurrent={step.step_code === current}
                isHighlighted={highlight.includes(step.step_code)}
                isSelected={step.step_code === selected}
                onSelect={onSelect}
              />
              <span className="flow-tail flow-tail-rework">{reworkPath(route.transitions, step.step_code)}</span>
            </li>
          ))}
        </ul>
      ) : null}
    </div>
  )
}

/** StepBoxProps 는 단계 박스 하나가 받는 값이다. */
type StepBoxProps = {
  step: StepView
  isCurrent: boolean
  isHighlighted: boolean
  isSelected: boolean
  onSelect?: (step: StepView) => void
}

/**
 * StepBox 는 단계 하나를 그린다.
 * onSelect 가 없으면 단추가 아니라 글상자로 그린다 — 누를 수 없는 것이 단추처럼 보이면
 * 읽기 전용 화면에서 작업자가 눌러 보고 아무 일도 일어나지 않는다.
 * 현재 단계는 색뿐 아니라 접근 이름에도 적는다 (색만으로는 읽어 주지 못한다).
 */
function StepBox({ step, isCurrent, isHighlighted, isSelected, onSelect }: StepBoxProps) {
  const label = isCurrent ? `${step.step_code} ${step.name} · 현재 단계` : `${step.step_code} ${step.name}`
  const body = (
    <>
      <span className="flow-step-code">{step.step_code}</span>
      <span className="flow-step-name">{step.name}</span>
    </>
  )

  if (!onSelect) {
    return (
      <div
        className="flow-step"
        data-testid={`flow-step-${step.step_code}`}
        data-current={String(isCurrent)}
        data-highlight={String(isHighlighted)}
        data-selected={String(isSelected)}
        aria-label={label}
      >
        {body}
      </div>
    )
  }

  return (
    <button
      className="flow-step"
      type="button"
      data-testid={`flow-step-${step.step_code}`}
      data-current={String(isCurrent)}
      data-highlight={String(isHighlighted)}
      data-selected={String(isSelected)}
      aria-label={label}
      aria-pressed={isSelected}
      onClick={() => onSelect(step)}
    >
      {body}
    </button>
  )
}

/**
 * holdsByStep 은 단계별 보류 꼬리표 문구를 만든다.
 * 보류를 흐름 박스로 그리지 않는 이유: 보류는 공정이 아니라 멈춘 상태이고,
 * 박스로 그리면 모든 LOT 이 거쳐 가는 단계처럼 보인다.
 */
function holdsByStep(transitions: TransitionView[]): Map<string, string> {
  const labels = new Map<string, string[]>()

  for (const transition of transitions) {
    if (transition.kind !== 'HOLD') continue
    const parts = labels.get(transition.from) ?? []
    parts.push(`${transition.judgement} → 보류(${transition.hold_reason})`)
    labels.set(transition.from, parts)
  }

  return new Map([...labels].map(([stepCode, parts]) => [stepCode, parts.join(' · ')]))
}

/** qTimeByStep 은 Q-time 구간을 출발 단계의 꼬리표 문구로 만든다. */
function qTimeByStep(route: RouteView): Map<string, string> {
  const labels = new Map<string, string>()

  for (const rule of route.q_time) {
    labels.set(rule.from, `⏱ ${rule.limit_minutes}분 → ${rule.to}`)
  }

  return labels
}

/**
 * reworkPath 는 재작업 단계가 어디서 들어오고 어디로 나가는지 한 줄로 만든다.
 * 재작업 단계만 그리면 "왜 여기 있는지"를 알 수 없다.
 */
function reworkPath(transitions: TransitionView[], stepCode: string): string {
  const entry = transitions.find((transition) => transition.kind === 'REWORK' && transition.to === stepCode)
  const exit = transitions.find(
    (transition) => transition.from === stepCode && transition.kind === 'NORMAL',
  )

  const from = entry ? `${entry.from} ${entry.judgement === 'FAIL' ? '불합격' : '합격'}` : '재작업'
  const to = exit ? exit.to : '완료'
  return `${from} → ${to} 로 복귀`
}
