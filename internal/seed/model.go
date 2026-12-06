// 파일: internal/seed/model.go
// 목적: seed/master.yaml 의 모양을 Go 구조체로 정의하고, 기준정보 모델로 바꾼다.
// 기능:
//   - File, Product, Recipe, RouteSpec, Step, SpecLimit, Transition, QTime, Equipment, User, ServiceToken
//   - Step.SampleSlots: 숫자 목록 또는 all 을 받는 사용자 정의 YAML 해석
//   - File.Parse: YAML 바이트열 → File
//   - File.RouteModel: 검사기에 넘길 masterdata.Route (id 없이 내용만)
// 연관:
//   - internal/seed/doc.go — 패키지 문서 주석
//   - internal/seed/apply.go — 이 구조체를 DB 에 넣는 쪽
//   - seed/master.yaml — 이 구조체가 읽는 파일
//   - internal/masterdata/model.go — 바꿔 담는 대상 모델
//   - internal/masterdata/validate.go — 넣기 전 검사
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-01, FR-MD-05

package seed

import (
	"bytes"
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/masterdata"
)

// File 은 시드 YAML 한 벌이다.
type File struct {
	Product       Product        `yaml:"product"`
	Recipes       []Recipe       `yaml:"recipes"`
	Route         RouteSpec      `yaml:"route"`
	Equipment     []Equipment    `yaml:"equipment"`
	Users         []User         `yaml:"users"`
	ServiceTokens []ServiceToken `yaml:"service_tokens"`
}

// Product 는 제품 개정이다.
type Product struct {
	Code string `yaml:"code"`
	Rev  int    `yaml:"rev"`
}

// Recipe 는 공정 레시피 개정이다.
type Recipe struct {
	Process string         `yaml:"process"`
	Code    string         `yaml:"code"`
	Rev     int            `yaml:"rev"`
	Params  map[string]any `yaml:"params"`
}

// RouteSpec 은 라우팅 개정과 그 내용이다.
type RouteSpec struct {
	Code        string       `yaml:"code"`
	Rev         int          `yaml:"rev"`
	ReworkLimit int          `yaml:"rework_limit"`
	Steps       []Step       `yaml:"steps"`
	Transitions []Transition `yaml:"transitions"`
	QTime       []QTime      `yaml:"q_time"`
}

// Step 은 라우팅 단계다.
type Step struct {
	Code          string      `yaml:"code"`
	Seq           int         `yaml:"seq"`
	Process       string      `yaml:"process"`
	Name          string      `yaml:"name"`
	Evidence      string      `yaml:"evidence"`
	ReworkOnly    bool        `yaml:"rework_only"`
	NeedsMaterial bool        `yaml:"needs_material"`
	Specs         []SpecLimit `yaml:"specs"`
	SampleSlots   SampleSlots `yaml:"sample_slots"`
}

// SpecLimit 은 계측 항목의 합격 범위다.
type SpecLimit struct {
	Item string  `yaml:"item"`
	LSL  float64 `yaml:"lsl"`
	USL  float64 `yaml:"usl"`
	Unit string  `yaml:"unit"`
}

// SampleSlots 는 샘플 슬롯 지정이다.
// YAML 에서 `[1, 7, 13]` 숫자 목록이나 `all`(전수)을 받는다 —
// 전수를 1..25 로 펼쳐 적으면 LOT 크기가 달라지는 순간 기준정보가 조용히 틀려지기 때문이다.
type SampleSlots struct {
	// Present 는 샘플 계획이 적혀 있는지다 (계측 단계가 아니면 false).
	Present bool
	// All 은 전수인지다.
	All bool
	// Slots 는 적힌 슬롯 번호다 (All 이면 비어 있다).
	Slots []int32
}

// UnmarshalYAML 은 숫자 목록과 `all` 을 모두 받아들인다.
func (s *SampleSlots) UnmarshalYAML(node *yaml.Node) error {
	s.Present = true

	if node.Kind == yaml.ScalarNode {
		var text string
		if err := node.Decode(&text); err != nil {
			return fmt.Errorf("sample_slots 를 읽을 수 없다: %w", err)
		}
		if text != "all" {
			return fmt.Errorf("sample_slots 는 숫자 목록이거나 all 이어야 한다 (받은 값: %q)", text)
		}
		s.All = true
		return nil
	}

	var slots []int32
	if err := node.Decode(&slots); err != nil {
		return fmt.Errorf("sample_slots 숫자 목록을 읽을 수 없다: %w", err)
	}
	if len(slots) == 0 {
		return fmt.Errorf("sample_slots 가 빈 목록이다 — 전수라면 all 로 적는다")
	}
	s.Slots = slots
	return nil
}

// Transition 은 이동 규칙이다.
type Transition struct {
	From       string `yaml:"from"`
	Judgement  string `yaml:"judgement"`
	Condition  string `yaml:"condition"`
	Kind       string `yaml:"kind"`
	To         string `yaml:"to"`
	HoldReason string `yaml:"hold_reason"`
}

// QTime 은 Q-time 규칙이다.
type QTime struct {
	From         string  `yaml:"from"`
	To           string  `yaml:"to"`
	LimitMinutes int     `yaml:"limit_minutes"`
	WarnRatio    float64 `yaml:"warn_ratio"`
	RecleanLimit int     `yaml:"reclean_limit"`
}

// Equipment 는 장비와 자격 공정이다.
type Equipment struct {
	ID        string   `yaml:"id"`
	Name      string   `yaml:"name"`
	Processes []string `yaml:"processes"`
}

// User 는 개발·시연용 사용자다.
type User struct {
	ID    string   `yaml:"id"`
	Name  string   `yaml:"name"`
	Roles []string `yaml:"roles"`
}

// ServiceToken 은 기계 호출자용 토큰이다.
type ServiceToken struct {
	ID    string   `yaml:"id"`
	Roles []string `yaml:"roles"`
}

// Parse 는 시드 YAML 을 읽는다.
// 호출: Apply. 모르는 칸이 있으면 오류다 — 오타 난 칸이 조용히 무시되면 시드가 반만 들어간다.
func Parse(data []byte) (File, error) {
	var file File
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&file); err != nil {
		return File{}, fmt.Errorf("시드 YAML 을 읽을 수 없다: %w", err)
	}
	return file, nil
}

// RouteModel 은 검사기에 넘길 기준정보 모델로 바꾼다 (DB id 는 아직 없다).
// 호출: Apply — 넣기 전에 이것으로 ValidateRoute 를 돌려, 문제가 있으면 한 줄도 넣지 않는다.
func (f File) RouteModel() *masterdata.Route {
	recipeByProcess := make(map[string]Recipe, len(f.Recipes))
	for _, recipe := range f.Recipes {
		recipeByProcess[recipe.Process] = recipe
	}

	steps := make([]masterdata.Step, 0, len(f.Route.Steps))
	for _, step := range f.Route.Steps {
		recipe := recipeByProcess[step.Process]

		specs := make([]masterdata.Spec, 0, len(step.Specs))
		for _, spec := range step.Specs {
			specs = append(specs, masterdata.Spec{
				Item: spec.Item, LSL: spec.LSL, USL: spec.USL, Unit: spec.Unit,
			})
		}

		var sampling *masterdata.Sampling
		if step.SampleSlots.Present {
			sampling = &masterdata.Sampling{Slots: step.SampleSlots.Slots}
		}

		steps = append(steps, masterdata.Step{
			StepCode:      step.Code,
			Seq:           step.Seq,
			ProcessCode:   step.Process,
			Name:          step.Name,
			ReworkOnly:    step.ReworkOnly,
			Evidence:      masterdata.Evidence(step.Evidence),
			RecipeCode:    recipe.Code,
			RecipeRev:     recipe.Rev,
			RecipeParams:  recipe.Params,
			NeedsMaterial: step.NeedsMaterial,
			Specs:         specs,
			Sampling:      sampling,
		})
	}

	transitions := make([]masterdata.Transition, 0, len(f.Route.Transitions))
	for _, transition := range f.Route.Transitions {
		condition := masterdata.Condition(transition.Condition)
		if condition == "" {
			condition = masterdata.ConditionAlways
		}
		transitions = append(transitions, masterdata.Transition{
			FromStepCode: transition.From,
			Judgement:    masterdata.Judgement(transition.Judgement),
			Condition:    condition,
			Kind:         masterdata.TransitionKind(transition.Kind),
			ToStepCode:   transition.To,
			HoldReason:   transition.HoldReason,
		})
	}

	rules := make([]masterdata.QTimeRule, 0, len(f.Route.QTime))
	for _, rule := range f.Route.QTime {
		rules = append(rules, masterdata.QTimeRule{
			FromStepCode: rule.From,
			ToStepCode:   rule.To,
			LimitMinutes: rule.LimitMinutes,
			WarnRatio:    rule.WarnRatio,
			RecleanLimit: rule.RecleanLimit,
		})
	}

	return masterdata.NewRoute(masterdata.RouteHeader{
		ProductCode: f.Product.Code,
		Code:        f.Route.Code,
		Rev:         f.Route.Rev,
		Status:      masterdata.StatusDraft,
		ReworkLimit: f.Route.ReworkLimit,
	}, steps, transitions, rules)
}
