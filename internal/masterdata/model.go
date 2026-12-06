// 파일: internal/masterdata/model.go
// 목적: 라우팅 한 벌을 판정·화면이 함께 쓸 수 있는 모양으로 정의하고, 조회용 색인을 만든다.
// 기능:
//   - Status, Judgement, Condition, TransitionKind, Evidence: 기준정보 열거 값
//   - Spec, Sampling, Step: 단계와 그 계측 조건
//   - TransitionKey, Transition: 이동 규칙과 그 조회 키
//   - QTimeRule: Q-time 규칙
//   - Equipment: 장비와 자격 공정
//   - RouteHeader, Route: 라우팅 한 벌
//   - NewRoute: 단계·이동·Q-time 목록에서 Route 와 색인을 만든다
//   - Route.Step, Route.Transition: 색인 조회
// 연관:
//   - internal/masterdata/doc.go — 패키지 문서 주석
//   - internal/masterdata/load.go — DB 에서 이 모델을 채우는 쪽
//   - internal/masterdata/validate.go — 이 모델을 검사하는 쪽
//   - internal/masterdata/handlers.go — 이 모델을 JSON 으로 내보내는 쪽
//   - internal/masterdata/validate_test.go — 모델을 손으로 조립해 검사기를 시험
//   - internal/masterdata/load_test.go — 로더가 채운 모델을 시험
//   - db/migrations/0003_masterdata.up.sql — 같은 값 목록을 검사 제약으로 둔 쪽
//   - internal/seed/model.go — YAML 에서 같은 값을 읽는 쪽
//   - web/src/features/route/api.ts — 같은 모양을 읽는 화면
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-01, FR-MD-02

package masterdata

import "slices"

// Status 는 개정 상태다. DRAFT 만 고칠 수 있고, 승인 뒤에는 RETIRED 로만 내려간다.
type Status string

const (
	// StatusDraft 는 아직 승인되지 않은 개정이다 (고칠 수 있다).
	StatusDraft Status = "DRAFT"
	// StatusApproved 는 승인된 개정이다 (바꿀 수 없다).
	StatusApproved Status = "APPROVED"
	// StatusRetired 는 폐기된 개정이다.
	StatusRetired Status = "RETIRED"
)

// Judgement 는 단계를 마친 결과다.
type Judgement string

const (
	// JudgementPass 는 합격이다.
	JudgementPass Judgement = "PASS"
	// JudgementFail 은 불합격이다.
	JudgementFail Judgement = "FAIL"
)

// Condition 은 같은 판정 안에서 어느 이동을 쓸지 가르는 조건이다.
type Condition string

const (
	// ConditionAlways 는 조건 없이 늘 쓰는 이동이다.
	ConditionAlways Condition = "ALWAYS"
	// ConditionReworkLtLimit 은 재작업 횟수가 한도 미만일 때 쓴다.
	ConditionReworkLtLimit Condition = "REWORK_LT_LIMIT"
	// ConditionReworkAtLimit 은 재작업 횟수가 한도에 닿았을 때 쓴다.
	ConditionReworkAtLimit Condition = "REWORK_AT_LIMIT"
)

// TransitionKind 는 이동이 무엇을 하는지다.
type TransitionKind string

const (
	// KindNormal 은 다음 단계로 간다.
	KindNormal TransitionKind = "NORMAL"
	// KindRework 는 재작업 단계로 간다.
	KindRework TransitionKind = "REWORK"
	// KindHold 는 보류로 간다 (사람이 결정할 때까지 멈춘다).
	KindHold TransitionKind = "HOLD"
	// KindEnd 는 라우팅을 끝낸다.
	KindEnd TransitionKind = "END"
)

// Evidence 는 단계를 무엇으로 완료 처리하는지다.
type Evidence string

const (
	// EvidenceSimulator 는 가상 장비의 보고로 완료한다.
	EvidenceSimulator Evidence = "SIMULATOR"
	// EvidenceOperator 는 작업자 확인으로 완료한다.
	EvidenceOperator Evidence = "OPERATOR"
)

// Spec 은 계측 항목 하나의 합격 범위다. 판정은 LSL ≤ 값 ≤ USL (경계는 합격).
type Spec struct {
	Item string
	LSL  float64
	USL  float64
	Unit string
}

// Sampling 은 단계의 샘플 계획이다.
// Step.Sampling 이 nil 이면 계측 단계가 아니고, Slots 가 비면 전수다 — 둘은 다른 뜻이다.
type Sampling struct {
	Slots []int32
}

// All 은 전수 검사인지 본다 (슬롯을 적지 않았으면 전수).
func (s *Sampling) All() bool {
	return s != nil && len(s.Slots) == 0
}

// Step 은 라우팅의 공정 단계 하나다.
type Step struct {
	ID                 int64
	StepCode           string
	Seq                int
	ProcessCode        string
	Name               string
	ReworkOnly         bool
	Evidence           Evidence
	RecipeCode         string
	RecipeRev          int
	RecipeParams       map[string]any
	NeedsMaterial      bool
	Specs              []Spec
	Sampling           *Sampling
	QualifiedEquipment []string
}

// SpecFor 는 항목 이름으로 규격을 찾는다.
// 호출: 계측 판정 (W05-02). 없으면 ok 가 false 다.
func (s *Step) SpecFor(item string) (Spec, bool) {
	for _, spec := range s.Specs {
		if spec.Item == item {
			return spec, true
		}
	}
	return Spec{}, false
}

// TransitionKey 는 이동 규칙을 찾는 키다 (출발 단계 · 판정 · 조건).
type TransitionKey struct {
	FromStepCode string
	Judgement    Judgement
	Condition    Condition
}

// Transition 은 이동 규칙 하나다.
type Transition struct {
	FromStepCode string
	Judgement    Judgement
	Condition    Condition
	Kind         TransitionKind
	ToStepCode   string
	HoldReason   string
}

// Key 는 이 이동의 조회 키다.
func (t Transition) Key() TransitionKey {
	return TransitionKey{FromStepCode: t.FromStepCode, Judgement: t.Judgement, Condition: t.Condition}
}

// QTimeRule 은 두 단계 사이에 허용되는 대기 시간이다.
type QTimeRule struct {
	FromStepCode string
	ToStepCode   string
	LimitMinutes int
	WarnRatio    float64
	RecleanLimit int
}

// Equipment 는 장비 하나와 그 자격 공정이다.
type Equipment struct {
	ID        string
	Name      string
	State     string
	Version   int32
	Processes []string
}

// CanRun 은 그 공정을 돌릴 자격이 있는지 본다.
// 호출: Track-in 자격 검사 (W04-01). 자격은 공정 코드로만 보며 라우팅 개정과 무관하다.
func (e Equipment) CanRun(processCode string) bool {
	return slices.Contains(e.Processes, processCode)
}

// RouteHeader 는 라우팅 개정의 머리글이다.
type RouteHeader struct {
	ID          int64
	ProductCode string
	Code        string
	Rev         int
	Status      Status
	ReworkLimit int
}

// Route 는 라우팅 한 벌이다. 판정에 필요한 전부가 여기 있어, 단계마다 DB 를 다시 보지 않는다.
//
// Steps·TransitionList 는 화면이 그대로 그릴 순서를 지킨 목록이고,
// ByCode·Transitions 는 같은 자료의 조회용 색인이다 — 둘은 NewRoute 가 함께 만든다.
type Route struct {
	RouteHeader
	Steps          []Step
	ByCode         map[string]*Step
	TransitionList []Transition
	Transitions    map[TransitionKey]Transition
	QTimeRules     []QTimeRule
}

// NewRoute 는 단계·이동·Q-time 목록에서 Route 를 만들고 색인을 채운다.
// 호출: 로더, 시드, 그리고 시험. 색인을 손으로 만들면 목록과 어긋나므로 이 함수만 쓴다.
// Steps 는 넘긴 순서를 지킨다 (로더가 seq 순으로 넘긴다).
func NewRoute(header RouteHeader, steps []Step, transitions []Transition, qTimeRules []QTimeRule) *Route {
	route := &Route{
		RouteHeader:    header,
		Steps:          steps,
		ByCode:         make(map[string]*Step, len(steps)),
		TransitionList: transitions,
		Transitions:    make(map[TransitionKey]Transition, len(transitions)),
		QTimeRules:     qTimeRules,
	}

	for i := range route.Steps {
		route.ByCode[route.Steps[i].StepCode] = &route.Steps[i]
	}
	for _, transition := range transitions {
		route.Transitions[transition.Key()] = transition
	}
	return route
}

// Step 은 단계 코드로 단계를 찾는다.
// 호출: 판정·화면. 없으면 ok 가 false 다.
func (r *Route) Step(stepCode string) (*Step, bool) {
	step, ok := r.ByCode[stepCode]
	return step, ok
}

// Transition 은 출발 단계·판정·조건으로 이동 규칙을 찾는다.
// 호출: Track-out 의 다음 단계 결정 (W05-01). 없으면 ok 가 false 다.
func (r *Route) Transition(key TransitionKey) (Transition, bool) {
	transition, ok := r.Transitions[key]
	return transition, ok
}
