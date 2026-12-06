// 파일: internal/masterdata/validate_test.go
// 목적: 라우팅 검사기가 사람이 YAML 에서 저지르는 실수를 항목별로 잡아내는지 확인한다.
// 기능:
//   - TestValidateRoute_ValidRouteHasNoIssue: 시드와 같은 모양은 문제 없음
//   - TestValidateRoute_NoStart: 시작 단계가 없다
//   - TestValidateRoute_UnreachableStep: 도달할 수 없는 단계
//   - TestValidateRoute_MissingPass: PASS 이동이 없는 단계
//   - TestValidateRoute_AmbiguousTransition: 재작업 한도 조건이 짝을 이루지 않음
//   - TestValidateRoute_NoEnd: 끝나는 이동이 없다
//   - TestValidateRoute_UnboundedCycle: 한도 없는 순환
//   - TestValidateRoute_QTimeStepUnknown: Q-time 규칙이 없는 단계를 가리킴
//   - TestValidateRoute_SampleWithoutSpec: 샘플 계획만 있고 규격이 없음
// 연관:
//   - internal/masterdata/validate.go — 검사 대상 (ValidateRoute, Issue)
//   - internal/masterdata/model.go — Route·Step·Transition·NewRoute
//   - internal/seed/apply.go — Issue 가 있으면 시드를 전체 롤백하는 쪽
//   - seed/master.yaml — 이 시험이 흉내 내는 실제 라우팅
//   - docs/ai-tasks/w02/W02-01-route-view.md — 검사기 항목 목록
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-05 / TC-MD-005

package masterdata_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/masterdata"
)

// step 은 시험용 단계를 간단히 만든다.
func step(code string, seq int, process string) masterdata.Step {
	return masterdata.Step{
		StepCode:    code,
		Seq:         seq,
		ProcessCode: process,
		Name:        code,
		Evidence:    masterdata.EvidenceSimulator,
	}
}

// pass 는 PASS → 다음 단계 이동을 만든다.
func pass(from, to string) masterdata.Transition {
	return masterdata.Transition{
		FromStepCode: from,
		Judgement:    masterdata.JudgementPass,
		Condition:    masterdata.ConditionAlways,
		Kind:         masterdata.KindNormal,
		ToStepCode:   to,
	}
}

// end 는 PASS → 완료 이동을 만든다.
func end(from string) masterdata.Transition {
	return masterdata.Transition{
		FromStepCode: from,
		Judgement:    masterdata.JudgementPass,
		Condition:    masterdata.ConditionAlways,
		Kind:         masterdata.KindEnd,
	}
}

// hold 는 FAIL → 보류 이동을 만든다.
func hold(from, reason string, condition masterdata.Condition) masterdata.Transition {
	return masterdata.Transition{
		FromStepCode: from,
		Judgement:    masterdata.JudgementFail,
		Condition:    condition,
		Kind:         masterdata.KindHold,
		HoldReason:   reason,
	}
}

// rework 는 FAIL → 재작업 단계 이동을 만든다.
func rework(from, to string, condition masterdata.Condition) masterdata.Transition {
	return masterdata.Transition{
		FromStepCode: from,
		Judgement:    masterdata.JudgementFail,
		Condition:    condition,
		Kind:         masterdata.KindRework,
		ToStepCode:   to,
	}
}

// validRoute 는 시드와 같은 모양의 올바른 라우팅이다 (S10~S70 + R45).
// 각 시험은 이 라우팅에서 한 군데만 망가뜨려, 검사기가 그 항목만 짚는지 본다.
func validRoute() *masterdata.Route {
	steps := []masterdata.Step{
		step("S10", 10, "CLN"),
		step("S20", 20, "OXD"),
		step("S30", 30, "THK"),
		step("S40", 40, "PHO"),
		step("R45", 45, "STRIP"),
		step("S50", 50, "PCD"),
		step("S60", 60, "ETC"),
		step("S70", 70, "INS"),
	}
	steps[4].ReworkOnly = true
	steps[2].Specs = []masterdata.Spec{{Item: "THK_NM", LSL: 95, USL: 105, Unit: "nm"}}
	steps[2].Sampling = &masterdata.Sampling{Slots: []int32{1, 7, 13, 19, 25}}
	steps[5].Specs = []masterdata.Spec{{Item: "CD_NM", LSL: 240, USL: 260, Unit: "nm"}}
	steps[5].Sampling = &masterdata.Sampling{Slots: []int32{1, 7, 13, 19, 25}}
	steps[7].Specs = []masterdata.Spec{{Item: "DEFECT_COUNT", LSL: 0, USL: 3, Unit: "ea"}}
	steps[7].Sampling = &masterdata.Sampling{Slots: nil} // 빈 슬롯 = 전수

	transitions := []masterdata.Transition{
		pass("S10", "S20"),
		pass("S20", "S30"),
		pass("S30", "S40"),
		hold("S30", "THK_OOS", masterdata.ConditionAlways),
		pass("S40", "S50"),
		pass("S50", "S60"),
		rework("S50", "R45", masterdata.ConditionReworkLtLimit),
		hold("S50", "REWORK_LIMIT", masterdata.ConditionReworkAtLimit),
		pass("R45", "S40"),
		pass("S60", "S70"),
		end("S70"),
		hold("S70", "DEFECT", masterdata.ConditionAlways),
	}

	qTime := []masterdata.QTimeRule{
		{FromStepCode: "S10", ToStepCode: "S20", LimitMinutes: 240, WarnRatio: 0.8, RecleanLimit: 1},
	}

	return masterdata.NewRoute(masterdata.RouteHeader{
		ID: 1, ProductCode: "WAFER-DEMO", Code: "R-WAFER-DEMO", Rev: 1,
		Status: masterdata.StatusApproved, ReworkLimit: 2,
	}, steps, transitions, qTime)
}

// codes 는 Issue 목록에서 코드만 뽑는다.
func codes(issues []masterdata.Issue) []string {
	out := make([]string, 0, len(issues))
	for _, issue := range issues {
		out = append(out, issue.Code)
	}
	return out
}

// TestValidateRoute_ValidRouteHasNoIssue 는 올바른 라우팅에 거짓 경보가 없는지 본다.
// 거짓 경보가 나면 시드가 아예 돌지 않으므로, 이 시험이 나머지 전부의 전제다.
func TestValidateRoute_ValidRouteHasNoIssue(t *testing.T) {
	issues := masterdata.ValidateRoute(validRoute())
	require.Empty(t, issues, "올바른 라우팅: %v", codes(issues))
}

// TestValidateRoute_NoStart 는 시작 단계가 없을 때를 본다.
// 재작업 전용 단계만 있으면 LOT 을 어디에 놓을지 정할 수 없다.
func TestValidateRoute_NoStart(t *testing.T) {
	r := validRoute()
	for _, s := range r.Steps {
		r.ByCode[s.StepCode].ReworkOnly = true
	}
	r = masterdata.NewRoute(r.RouteHeader, r.Steps, r.TransitionList, r.QTimeRules)

	require.Contains(t, codes(masterdata.ValidateRoute(r)), masterdata.IssueNoStart)
}

// TestValidateRoute_UnreachableStep 은 어디서도 못 가는 단계를 본다.
func TestValidateRoute_UnreachableStep(t *testing.T) {
	r := validRoute()
	steps := append(r.Steps, step("S80", 80, "XXX"))
	transitions := append(r.TransitionList, end("S80"))
	broken := masterdata.NewRoute(r.RouteHeader, steps, transitions, r.QTimeRules)

	issues := masterdata.ValidateRoute(broken)
	require.Contains(t, codes(issues), masterdata.IssueUnreachableStep)
	for _, issue := range issues {
		if issue.Code == masterdata.IssueUnreachableStep {
			require.Equal(t, "S80", issue.StepCode)
		}
	}
}

// TestValidateRoute_MissingPass 는 PASS 이동이 없는 단계를 본다.
// 합격했는데 갈 곳이 없으면 Track-out 이 거기서 멈춘다.
func TestValidateRoute_MissingPass(t *testing.T) {
	r := validRoute()
	var kept []masterdata.Transition
	for _, tr := range r.TransitionList {
		if tr.FromStepCode == "S60" && tr.Judgement == masterdata.JudgementPass {
			continue
		}
		kept = append(kept, tr)
	}
	broken := masterdata.NewRoute(r.RouteHeader, r.Steps, kept, r.QTimeRules)

	issues := masterdata.ValidateRoute(broken)
	require.Contains(t, codes(issues), masterdata.IssueMissingPass)
}

// TestValidateRoute_AmbiguousTransition 은 재작업 한도 조건이 짝을 이루지 않을 때를 본다.
// LT 만 있으면 한도에 닿은 LOT 이 갈 곳이 없고, AT 만 있으면 재작업을 아예 못 한다.
func TestValidateRoute_AmbiguousTransition(t *testing.T) {
	r := validRoute()
	var kept []masterdata.Transition
	for _, tr := range r.TransitionList {
		if tr.FromStepCode == "S50" && tr.Condition == masterdata.ConditionReworkAtLimit {
			continue
		}
		kept = append(kept, tr)
	}
	broken := masterdata.NewRoute(r.RouteHeader, r.Steps, kept, r.QTimeRules)
	require.Contains(t, codes(masterdata.ValidateRoute(broken)), masterdata.IssueAmbiguousTransition)

	// ALWAYS 와 조건부가 같은 (단계, 판정)에 섞여 있어도 어느 쪽이 이기는지 알 수 없다.
	mixed := append(r.TransitionList, hold("S50", "OTHER", masterdata.ConditionAlways))
	require.Contains(t,
		codes(masterdata.ValidateRoute(masterdata.NewRoute(r.RouteHeader, r.Steps, mixed, r.QTimeRules))),
		masterdata.IssueAmbiguousTransition)
}

// TestValidateRoute_NoEnd 는 끝나는 이동이 없을 때를 본다.
func TestValidateRoute_NoEnd(t *testing.T) {
	r := validRoute()
	var kept []masterdata.Transition
	for _, tr := range r.TransitionList {
		if tr.Kind == masterdata.KindEnd {
			continue
		}
		kept = append(kept, tr)
	}
	broken := masterdata.NewRoute(r.RouteHeader, r.Steps, kept, r.QTimeRules)

	require.Contains(t, codes(masterdata.ValidateRoute(broken)), masterdata.IssueNoEnd)
}

// TestValidateRoute_UnboundedCycle 은 한도 없는 순환을 본다.
// S40 → S50 → R45 → S40 순환에 재작업 한도 조건이 없으면 LOT 이 영원히 돈다.
func TestValidateRoute_UnboundedCycle(t *testing.T) {
	r := validRoute()
	var kept []masterdata.Transition
	for _, tr := range r.TransitionList {
		if tr.FromStepCode == "S50" && tr.Judgement == masterdata.JudgementFail {
			continue
		}
		kept = append(kept, tr)
	}
	// 한도 조건 없이 늘 재작업으로 보낸다 → 순환에 빠져나갈 길이 없다.
	kept = append(kept, rework("S50", "R45", masterdata.ConditionAlways))
	broken := masterdata.NewRoute(r.RouteHeader, r.Steps, kept, r.QTimeRules)

	require.Contains(t, codes(masterdata.ValidateRoute(broken)), masterdata.IssueUnboundedCycle)
}

// TestValidateRoute_QTimeStepUnknown 은 Q-time 규칙이 없는 단계를 가리킬 때를 본다.
func TestValidateRoute_QTimeStepUnknown(t *testing.T) {
	r := validRoute()
	rules := []masterdata.QTimeRule{
		{FromStepCode: "S10", ToStepCode: "S99", LimitMinutes: 240, WarnRatio: 0.8},
	}
	broken := masterdata.NewRoute(r.RouteHeader, r.Steps, r.TransitionList, rules)

	require.Contains(t, codes(masterdata.ValidateRoute(broken)), masterdata.IssueQTimeStepUnknown)
}

// TestValidateRoute_SampleWithoutSpec 은 샘플 계획만 있고 규격이 없는 단계를 본다.
// 어느 슬롯을 재라고 적어 두고 합격 기준이 없으면 판정을 내릴 수 없다.
func TestValidateRoute_SampleWithoutSpec(t *testing.T) {
	r := validRoute()
	steps := make([]masterdata.Step, len(r.Steps))
	copy(steps, r.Steps)
	for i := range steps {
		if steps[i].StepCode == "S20" {
			steps[i].Sampling = &masterdata.Sampling{Slots: []int32{1}}
		}
	}
	broken := masterdata.NewRoute(r.RouteHeader, steps, r.TransitionList, r.QTimeRules)

	issues := masterdata.ValidateRoute(broken)
	require.Contains(t, codes(issues), masterdata.IssueSampleWithoutSpec)
}
