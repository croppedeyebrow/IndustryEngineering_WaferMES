// 파일: internal/masterdata/validate.go
// 목적: 사람이 YAML 에 적은 라우팅이 LOT 을 끝까지 흘릴 수 있는 모양인지 넣기 전에 검사한다.
// 기능:
//   - Issue* 상수: 검사 항목 코드
//   - Issue: 문제 하나 (코드·단계·설명)
//   - ValidateRoute: 라우팅 하나를 전부 검사해 Issue 목록을 돌려준다
// 연관:
//   - internal/masterdata/doc.go — 패키지 문서 주석
//   - internal/masterdata/model.go — 검사하는 모델
//   - internal/masterdata/validate_test.go — 항목별 시험 (TC-MD-005)
//   - internal/seed/apply.go — Issue 가 있으면 시드를 전체 롤백하는 쪽
//   - db/migrations/0003_masterdata.up.sql — 한 줄짜리 모양은 DB 제약이 막는다 (여기는 흐름 전체)
//   - seed/master.yaml — 검사 대상이 되는 실제 라우팅
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-05 / TC-MD-005

package masterdata

import (
	"fmt"
	"slices"
	"sort"
)

// 검사 항목 코드. DB 제약은 행 하나의 모양만 보므로, 흐름 전체의 모순은 여기서 잡는다.
const (
	// IssueNoStart 는 LOT 을 놓을 시작 단계가 없다는 것이다.
	IssueNoStart = "NO_START"
	// IssueUnreachableStep 은 시작 단계에서 도달할 수 없는 단계다.
	IssueUnreachableStep = "UNREACHABLE_STEP"
	// IssueMissingPass 는 합격했을 때 갈 곳이 없는 단계다.
	IssueMissingPass = "MISSING_PASS"
	// IssueAmbiguousTransition 은 같은 판정에 어느 이동을 쓸지 알 수 없는 상태다.
	IssueAmbiguousTransition = "AMBIGUOUS_TRANSITION"
	// IssueNoEnd 는 라우팅을 끝내는 이동이 없다는 것이다.
	IssueNoEnd = "NO_END"
	// IssueUnboundedCycle 은 빠져나갈 조건이 없는 순환이다.
	IssueUnboundedCycle = "UNBOUNDED_CYCLE"
	// IssueQTimeStepUnknown 은 Q-time 규칙이 없는 단계를 가리키는 것이다.
	IssueQTimeStepUnknown = "QTIME_STEP_UNKNOWN"
	// IssueSampleWithoutSpec 은 샘플 계획만 있고 합격 기준이 없는 단계다.
	IssueSampleWithoutSpec = "SAMPLE_WITHOUT_SPEC"
)

// Issue 는 검사기가 찾은 문제 하나다.
type Issue struct {
	// Code 는 Issue* 상수 중 하나다.
	Code string
	// StepCode 는 문제가 있는 단계다. 라우팅 전체의 문제면 빈 문자열이다.
	StepCode string
	// Detail 은 사람이 읽는 설명이다.
	Detail string
}

// Error 는 Issue 를 한 줄 문자열로 만든다 (시드 오류 메시지에 쓴다).
func (i Issue) Error() string {
	if i.StepCode == "" {
		return fmt.Sprintf("%s: %s", i.Code, i.Detail)
	}
	return fmt.Sprintf("%s(%s): %s", i.Code, i.StepCode, i.Detail)
}

// ValidateRoute 는 라우팅 하나를 검사해 문제를 전부 돌려준다 (없으면 길이 0).
// 호출: 시드, 그리고 라우팅을 읽은 뒤의 자기 점검.
// 문제를 하나만 돌려주면 YAML 을 고치고 다시 돌릴 때마다 한 건씩 나와 느리므로 전부 모아 준다.
//
// 검사 순서는 코드 순이 아니라 '없으면 다음 검사가 무의미한 것' 순이다 —
// 시작 단계가 없으면 도달 가능성을 따질 수 없다.
func ValidateRoute(route *Route) []Issue {
	var issues []Issue

	start, hasStart := startStep(route)
	if !hasStart {
		issues = append(issues, Issue{
			Code:   IssueNoStart,
			Detail: "재작업 전용이 아닌 단계가 없어 LOT 을 투입할 자리가 없다",
		})
	}

	issues = append(issues, checkTransitionShape(route)...)
	if hasStart {
		issues = append(issues, checkReachability(route, start)...)
	}
	issues = append(issues, checkEnd(route)...)
	issues = append(issues, checkCycles(route)...)
	issues = append(issues, checkQTime(route)...)
	issues = append(issues, checkSampling(route)...)

	return issues
}

// startStep 은 LOT 이 처음 놓이는 단계를 고른다 (재작업 전용이 아닌 것 중 seq 최소).
func startStep(route *Route) (string, bool) {
	best := -1
	code := ""
	for _, step := range route.Steps {
		if step.ReworkOnly {
			continue
		}
		if best < 0 || step.Seq < best {
			best = step.Seq
			code = step.StepCode
		}
	}
	return code, code != ""
}

// checkTransitionShape 은 단계마다 판정별 이동이 빠짐없고 겹치지 않는지 본다.
func checkTransitionShape(route *Route) []Issue {
	var issues []Issue

	for _, step := range route.Steps {
		byJudgement := map[Judgement][]Transition{}
		for _, transition := range route.TransitionList {
			if transition.FromStepCode == step.StepCode {
				byJudgement[transition.Judgement] = append(byJudgement[transition.Judgement], transition)
			}
		}

		if len(byJudgement[JudgementPass]) == 0 {
			issues = append(issues, Issue{
				Code:     IssueMissingPass,
				StepCode: step.StepCode,
				Detail:   "합격했을 때 갈 곳이 없다 (PASS 이동 없음)",
			})
		}

		for judgement, transitions := range byJudgement {
			issues = append(issues, checkConditionSet(step.StepCode, judgement, transitions)...)
		}
	}

	sortIssues(issues)
	return issues
}

// checkConditionSet 은 한 (단계, 판정)의 조건 집합이 뜻이 분명한지 본다.
// 쓸 수 있는 집합은 {ALWAYS} 하나이거나 {REWORK_LT_LIMIT, REWORK_AT_LIMIT} 짝 하나다 —
// LT 만 있으면 한도에 닿은 LOT 이 갈 곳이 없고, AT 만 있으면 재작업을 아예 못 한다.
func checkConditionSet(stepCode string, judgement Judgement, transitions []Transition) []Issue {
	var hasAlways, hasLt, hasAt bool
	for _, transition := range transitions {
		switch transition.Condition {
		case ConditionAlways:
			hasAlways = true
		case ConditionReworkLtLimit:
			hasLt = true
		case ConditionReworkAtLimit:
			hasAt = true
		}
	}

	switch {
	case hasAlways && (hasLt || hasAt):
		return []Issue{{
			Code:     IssueAmbiguousTransition,
			StepCode: stepCode,
			Detail: fmt.Sprintf("%s 판정에 ALWAYS 와 재작업 조건이 섞여 있어 어느 쪽을 쓸지 알 수 없다",
				judgement),
		}}
	case hasLt != hasAt:
		missing := "REWORK_AT_LIMIT"
		if hasAt {
			missing = "REWORK_LT_LIMIT"
		}
		return []Issue{{
			Code:     IssueAmbiguousTransition,
			StepCode: stepCode,
			Detail:   fmt.Sprintf("%s 판정에 %s 이동이 없어 짝이 맞지 않는다", judgement, missing),
		}}
	}
	return nil
}

// checkReachability 는 시작 단계에서 모든 단계에 닿을 수 있는지 본다.
// 닿을 수 없는 단계는 적어 둔 사람의 의도와 다르게 영원히 쓰이지 않는다.
func checkReachability(route *Route, start string) []Issue {
	seen := map[string]bool{start: true}
	queue := []string{start}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, transition := range route.TransitionList {
			if transition.FromStepCode != current || transition.ToStepCode == "" {
				continue
			}
			if !seen[transition.ToStepCode] {
				seen[transition.ToStepCode] = true
				queue = append(queue, transition.ToStepCode)
			}
		}
	}

	var issues []Issue
	for _, step := range route.Steps {
		if !seen[step.StepCode] {
			issues = append(issues, Issue{
				Code:     IssueUnreachableStep,
				StepCode: step.StepCode,
				Detail:   fmt.Sprintf("시작 단계 %s 에서 닿을 수 없다", start),
			})
		}
	}
	return issues
}

// checkEnd 는 라우팅을 끝내는 이동이 있는지 본다.
func checkEnd(route *Route) []Issue {
	for _, transition := range route.TransitionList {
		if transition.Kind == KindEnd {
			return nil
		}
	}
	return []Issue{{Code: IssueNoEnd, Detail: "완료(END) 이동이 없어 LOT 이 끝날 수 없다"}}
}

// checkCycles 는 순환마다 빠져나갈 조건이 있는지 본다.
// 재작업 순환(S40 → S50 → R45 → S40)은 정상이지만, 한도 조건이 없으면 LOT 이 영원히 돈다.
// 강연결요소를 구해, 그 안의 간선 중 REWORK_LT_LIMIT 가 하나도 없으면 한도가 없는 순환이다.
func checkCycles(route *Route) []Issue {
	components := stronglyConnected(route)

	var issues []Issue
	for _, component := range components {
		inComponent := make(map[string]bool, len(component))
		for _, code := range component {
			inComponent[code] = true
		}

		bounded := false
		cyclic := len(component) > 1
		for _, transition := range route.TransitionList {
			if !inComponent[transition.FromStepCode] || !inComponent[transition.ToStepCode] {
				continue
			}
			if transition.FromStepCode == transition.ToStepCode {
				cyclic = true
			}
			if transition.Condition == ConditionReworkLtLimit {
				bounded = true
			}
		}

		if cyclic && !bounded {
			sorted := slices.Clone(component)
			sort.Strings(sorted)
			issues = append(issues, Issue{
				Code:     IssueUnboundedCycle,
				StepCode: sorted[0],
				Detail: fmt.Sprintf("순환 %v 에 재작업 한도 조건(REWORK_LT_LIMIT)이 없어 LOT 이 영원히 돈다",
					sorted),
			})
		}
	}
	return issues
}

// stronglyConnected 는 단계 그래프의 강연결요소를 구한다 (Tarjan).
// 외부 그래프 라이브러리를 쓰지 않는다 — 단계는 수십 개 수준이고, 의존을 하나 늘릴 값이 없다.
func stronglyConnected(route *Route) [][]string {
	type state struct {
		index   int
		lowlink int
		onStack bool
	}

	next := 0
	states := map[string]*state{}
	var stack []string
	var components [][]string

	edges := map[string][]string{}
	for _, transition := range route.TransitionList {
		if transition.ToStepCode == "" {
			continue
		}
		edges[transition.FromStepCode] = append(edges[transition.FromStepCode], transition.ToStepCode)
	}

	var strongConnect func(code string)
	strongConnect = func(code string) {
		current := &state{index: next, lowlink: next, onStack: true}
		states[code] = current
		next++
		stack = append(stack, code)

		for _, to := range edges[code] {
			switch target, visited := states[to]; {
			case !visited:
				strongConnect(to)
				if states[to].lowlink < current.lowlink {
					current.lowlink = states[to].lowlink
				}
			case target.onStack:
				if target.index < current.lowlink {
					current.lowlink = target.index
				}
			}
		}

		if current.lowlink != current.index {
			return
		}
		var component []string
		for {
			last := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			states[last].onStack = false
			component = append(component, last)
			if last == code {
				break
			}
		}
		components = append(components, component)
	}

	for _, step := range route.Steps {
		if _, visited := states[step.StepCode]; !visited {
			strongConnect(step.StepCode)
		}
	}
	return components
}

// checkQTime 은 Q-time 규칙이 가리키는 단계가 실제로 있는지 본다.
func checkQTime(route *Route) []Issue {
	var issues []Issue
	for _, rule := range route.QTimeRules {
		for _, code := range []string{rule.FromStepCode, rule.ToStepCode} {
			if _, ok := route.ByCode[code]; !ok {
				issues = append(issues, Issue{
					Code:     IssueQTimeStepUnknown,
					StepCode: code,
					Detail: fmt.Sprintf("Q-time 규칙 %s → %s 가 없는 단계를 가리킨다",
						rule.FromStepCode, rule.ToStepCode),
				})
			}
		}
	}
	return issues
}

// checkSampling 은 샘플 계획이 있는 단계에 합격 기준이 있는지 본다.
// 어느 슬롯을 재라고 적어 두고 규격이 없으면 판정을 내릴 수 없다.
func checkSampling(route *Route) []Issue {
	var issues []Issue
	for _, step := range route.Steps {
		if step.Sampling != nil && len(step.Specs) == 0 {
			issues = append(issues, Issue{
				Code:     IssueSampleWithoutSpec,
				StepCode: step.StepCode,
				Detail:   "샘플 계획은 있는데 규격(spec_limit)이 없어 판정할 수 없다",
			})
		}
	}
	return issues
}

// sortIssues 는 Issue 를 단계·코드 순으로 정렬한다 (오류 메시지를 읽기 쉽게).
func sortIssues(issues []Issue) {
	sort.SliceStable(issues, func(i, j int) bool {
		if issues[i].StepCode != issues[j].StepCode {
			return issues[i].StepCode < issues[j].StepCode
		}
		return issues[i].Code < issues[j].Code
	})
}
