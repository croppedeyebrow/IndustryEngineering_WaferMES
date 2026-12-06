// 파일: internal/masterdata/handlers.go
// 목적: 라우팅과 장비를 화면이 그대로 그릴 수 있는 JSON 으로 돌려주는 조회 핸들러를 둔다.
// 기능:
//   - RouteView, StepView, SpecView, TransitionView, QTimeView, EquipmentView: 응답 형식
//   - Service.HandleActiveRoute: GET /api/v1/routes/active
//   - Service.HandleRoute: GET /api/v1/routes/{routeRevID}
//   - Service.HandleEquipment: GET /api/v1/equipment
//   - NewRouteView: 모델 → 응답 형식
// 연관:
//   - internal/masterdata/doc.go — 패키지 문서 주석
//   - internal/masterdata/load.go — 읽는 서비스 (캐시 포함)
//   - internal/masterdata/model.go — 바꿔 담는 모델
//   - internal/app/app.go — 이 핸들러를 라우트에 등록하는 쪽 (권한: 로그인한 누구나)
//   - internal/app/masterdata_handlers_test.go — 응답 형식·권한·캐시 적중 시험
//   - internal/platform/httpx/response.go — WriteJSON·WriteProblem
//   - internal/platform/apperr/apperr.go — Validation (400)·NotFound (404)
//   - web/src/features/route/api.ts — 같은 형식을 읽는 화면 (형식이 바뀌면 둘 다 고친다)
//   - web/src/features/route/RoutePage.tsx — 이 응답을 그리는 화면
//   - web/src/components/RouteFlow.tsx — steps·transitions 로 흐름도를 그린다
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-01, FR-MD-02

package masterdata

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/httpx"
)

// routeIDPathValue 는 /api/v1/routes/{routeRevID} 의 경로 변수 이름이다.
const routeIDPathValue = "routeRevID"

// SpecView 는 계측 항목 하나의 합격 범위다.
type SpecView struct {
	Item string  `json:"item"`
	LSL  float64 `json:"lsl"`
	USL  float64 `json:"usl"`
	Unit string  `json:"unit"`
}

// StepView 는 단계 하나다. 화면의 단계 상세 패널이 이 값만으로 그려진다.
type StepView struct {
	StepCode    string `json:"step_code"`
	Seq         int    `json:"seq"`
	Name        string `json:"name"`
	ProcessCode string `json:"process_code"`
	// Recipe 는 사람이 읽는 레시피 표시다 ("thk-r1" = 코드 thk 의 개정 1).
	// 코드와 개정을 따로 보내면 화면마다 다르게 이어 붙이게 된다.
	Recipe        string     `json:"recipe"`
	Evidence      string     `json:"evidence"`
	ReworkOnly    bool       `json:"rework_only"`
	NeedsMaterial bool       `json:"needs_material"`
	Specs         []SpecView `json:"specs"`
	// SampleSlots 는 계측할 슬롯 번호다. SampleAll 이 true 면 비어 있다.
	SampleSlots []int32 `json:"sample_slots"`
	// SampleAll 은 전수 계측인지다. 계측 단계가 아니면 false 이고 SampleSlots 도 빈 배열이다.
	SampleAll          bool     `json:"sample_all"`
	QualifiedEquipment []string `json:"qualified_equipment"`
}

// TransitionView 는 이동 규칙 하나다.
type TransitionView struct {
	From       string `json:"from"`
	Judgement  string `json:"judgement"`
	Condition  string `json:"condition"`
	Kind       string `json:"kind"`
	To         string `json:"to"`
	HoldReason string `json:"hold_reason"`
}

// QTimeView 는 Q-time 규칙 하나다.
type QTimeView struct {
	From         string  `json:"from"`
	To           string  `json:"to"`
	LimitMinutes int     `json:"limit_minutes"`
	WarnRatio    float64 `json:"warn_ratio"`
	RecleanLimit int     `json:"reclean_limit"`
}

// RouteView 는 라우팅 한 벌이다. 화면은 이 한 번의 응답으로 흐름도와 단계 상세를 모두 그린다.
type RouteView struct {
	RouteRevID  int64            `json:"route_rev_id"`
	ProductCode string           `json:"product_code"`
	Code        string           `json:"code"`
	Rev         int              `json:"rev"`
	Status      string           `json:"status"`
	ReworkLimit int              `json:"rework_limit"`
	Steps       []StepView       `json:"steps"`
	Transitions []TransitionView `json:"transitions"`
	QTime       []QTimeView      `json:"q_time"`
}

// EquipmentView 는 장비 하나다.
type EquipmentView struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	State     string   `json:"state"`
	Processes []string `json:"processes"`
}

// HandleActiveRoute 는 활성 제품의 활성 라우팅을 돌려준다.
// 호출: GET /api/v1/routes/active (로그인한 누구나 — 작업자도 자기 다음 단계를 봐야 한다).
// 오류: 승인된 라우팅이 없으면 404 (시드를 돌리지 않은 상태).
func (s *Service) HandleActiveRoute(w http.ResponseWriter, r *http.Request) {
	route, err := s.ActiveRoute(r.Context())
	if err != nil {
		httpx.WriteProblem(w, r, err)
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, NewRouteView(route))
}

// HandleRoute 는 개정을 지정해 라우팅을 돌려준다.
// 호출: GET /api/v1/routes/{routeRevID}. LOT 이 고정한 개정을 화면이 그릴 때 쓴다.
// 오류: 경로 변수가 숫자가 아니면 400, 없는 개정이면 404.
func (s *Service) HandleRoute(w http.ResponseWriter, r *http.Request) {
	raw := r.PathValue(routeIDPathValue)
	routeRevID, convErr := strconv.ParseInt(raw, 10, 64)
	if convErr != nil {
		httpx.WriteProblem(w, r, apperr.Validation("라우팅 개정 id 는 숫자여야 한다").
			WithDetail("route_rev_id", raw))
		return
	}

	route, err := s.Route(r.Context(), routeRevID)
	if err != nil {
		httpx.WriteProblem(w, r, err)
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, NewRouteView(route))
}

// HandleEquipment 는 장비 목록과 자격 공정을 돌려준다.
// 호출: GET /api/v1/equipment. 자격 없는 장비도 나온다 — 화면에서 "왜 못 쓰는지"를 보여준다.
// W04-01 에서 상태 변경 이벤트로 실시간 갱신을 붙인다.
func (s *Service) HandleEquipment(w http.ResponseWriter, r *http.Request) {
	list, err := s.Equipment(r.Context())
	if err != nil {
		httpx.WriteProblem(w, r, err)
		return
	}

	views := make([]EquipmentView, 0, len(list))
	for _, equipment := range list {
		views = append(views, EquipmentView{
			ID:        equipment.ID,
			Name:      equipment.Name,
			State:     equipment.State,
			Processes: equipment.Processes,
		})
	}
	httpx.WriteJSON(w, r, http.StatusOK, views)
}

// NewRouteView 는 라우팅 모델을 응답 형식으로 바꾼다.
// 호출: 이 패키지의 핸들러. 빈 목록은 nil 이 아니라 길이 0 으로 만든다 —
// JSON 에서 null 이 되면 화면이 목록마다 null 검사를 해야 한다.
func NewRouteView(route *Route) RouteView {
	steps := make([]StepView, 0, len(route.Steps))
	for _, step := range route.Steps {
		specs := make([]SpecView, 0, len(step.Specs))
		for _, spec := range step.Specs {
			// 칸이 같은 두 타입이므로 변환으로 옮긴다 — 한쪽에 칸이 늘면 컴파일이 막아 준다.
			specs = append(specs, SpecView(spec))
		}

		slots := []int32{}
		sampleAll := false
		if step.Sampling != nil {
			sampleAll = step.Sampling.All()
			if !sampleAll {
				slots = step.Sampling.Slots
			}
		}

		steps = append(steps, StepView{
			StepCode:           step.StepCode,
			Seq:                step.Seq,
			Name:               step.Name,
			ProcessCode:        step.ProcessCode,
			Recipe:             recipeLabel(step.RecipeCode, step.RecipeRev),
			Evidence:           string(step.Evidence),
			ReworkOnly:         step.ReworkOnly,
			NeedsMaterial:      step.NeedsMaterial,
			Specs:              specs,
			SampleSlots:        slots,
			SampleAll:          sampleAll,
			QualifiedEquipment: step.QualifiedEquipment,
		})
	}

	transitions := make([]TransitionView, 0, len(route.TransitionList))
	for _, transition := range route.TransitionList {
		transitions = append(transitions, TransitionView{
			From:       transition.FromStepCode,
			Judgement:  string(transition.Judgement),
			Condition:  string(transition.Condition),
			Kind:       string(transition.Kind),
			To:         transition.ToStepCode,
			HoldReason: transition.HoldReason,
		})
	}

	rules := make([]QTimeView, 0, len(route.QTimeRules))
	for _, rule := range route.QTimeRules {
		rules = append(rules, QTimeView{
			From:         rule.FromStepCode,
			To:           rule.ToStepCode,
			LimitMinutes: rule.LimitMinutes,
			WarnRatio:    rule.WarnRatio,
			RecleanLimit: rule.RecleanLimit,
		})
	}

	return RouteView{
		RouteRevID:  route.ID,
		ProductCode: route.ProductCode,
		Code:        route.Code,
		Rev:         route.Rev,
		Status:      string(route.Status),
		ReworkLimit: route.ReworkLimit,
		Steps:       steps,
		Transitions: transitions,
		QTime:       rules,
	}
}

// recipeLabel 은 레시피 코드와 개정을 사람이 읽는 한 덩어리로 만든다 (와이어프레임의 "레시피 thk-r1").
// 레시피가 없는 단계는 빈 문자열이다.
func recipeLabel(code string, rev int) string {
	if code == "" {
		return ""
	}
	return fmt.Sprintf("%s-r%d", code, rev)
}
