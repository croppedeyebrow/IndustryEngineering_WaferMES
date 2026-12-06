// 파일: internal/masterdata/load.go
// 목적: 라우팅 한 벌을 DB 에서 읽어 모델로 만들고, 승인 개정은 만료 없이 캐시한다.
// 기능:
//   - Service, NewService: 풀·시계·로거·캐시 묶음
//   - Service.ActiveRoute: 활성 제품의 활성 라우팅
//   - Service.Route: 개정 id 로 라우팅 (승인 개정만 캐시)
//   - Service.Equipment: 장비와 자격 공정
//   - Service.CacheStat: 캐시 통계 (시험·상태 API 확인용)
//   - LoadRoute: 임의의 질의자(풀 또는 트랜잭션)로 라우팅을 읽는다
// 연관:
//   - internal/masterdata/doc.go — 패키지 문서 주석
//   - internal/masterdata/model.go — 채우는 모델
//   - internal/masterdata/validate.go — 읽은 라우팅을 검사하는 쪽
//   - internal/masterdata/handlers.go — 이 서비스를 쓰는 조회 API
//   - internal/masterdata/load_test.go — 로더·캐시 시험
//   - db/queries/masterdata.sql — 쓰는 쿼리
//   - db/migrations/0003_masterdata.up.sql — 읽는 표
//   - internal/platform/db/gen/masterdata.sql.go — 생성된 쿼리
//   - internal/platform/cache/cache.go — route 캐시 (ttl 0, 만료 없음)
//   - internal/platform/apperr/apperr.go — NotFound
//   - internal/seed/apply.go — 넣은 뒤 같은 로더로 검사하는 쪽
//   - docs/ai-tasks/01-아키텍처.md — 3장 서버 캐시 표 (route:{id})
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-01, FR-MD-02

package masterdata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/cache"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/clock"
	platformdb "github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/db"
	dbgen "github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/db/gen"
)

// routeCacheName 은 상태 API 에 보이는 캐시 이름이다 (01-아키텍처 3장의 route:{id}).
const routeCacheName = "route"

// Service 는 기준정보를 읽는다.
// 캐시를 인스턴스마다 하나씩 두는 이유는, 시험이 서로의 캐시를 보지 않게 하기 위해서다.
type Service struct {
	pool   *pgxpool.Pool
	clk    clock.Clock
	logger *slog.Logger
	routes *cache.Cache[int64, *Route]
}

// NewService 는 기준정보 서비스를 만든다.
// 호출: internal/app 의 New, 그리고 시험.
// 캐시 수명은 0(만료 없음)이다 — 승인 개정은 바뀌지 않으므로 무효화할 일이 없다.
func NewService(pool *pgxpool.Pool, clk clock.Clock, logger *slog.Logger) *Service {
	return &Service{
		pool:   pool,
		clk:    clk,
		logger: logger,
		routes: cache.New[int64, *Route](routeCacheName, 0, clk),
	}
}

// ActiveRoute 는 활성 제품의 활성 라우팅을 돌려준다.
// 호출: 조회 API, LOT 투입 (W02-02).
// 오류: 승인된 라우팅이 없으면 apperr.NotFound (시드를 돌리지 않은 상태).
//
// 개정 id 를 찾는 질의는 캐시하지 않는다 — 새 개정이 승인되면 바로 그쪽을 봐야 하기 때문이다.
// 찾은 뒤의 내용 읽기는 Route 가 캐시한다.
func (s *Service) ActiveRoute(ctx context.Context) (*Route, error) {
	routeRevID, err := dbgen.New(s.pool).GetActiveRouteRevID(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.NotFound("활성 라우팅").
				WithDetail("hint", "wafermes seed 를 먼저 실행한다")
		}
		return nil, platformdb.MapError(err)
	}
	return s.Route(ctx, routeRevID)
}

// Route 는 라우팅 개정 하나를 돌려준다.
// 호출: 조회 API, 그리고 LOT 이 고정한 개정을 읽는 모든 곳.
// 오류: 없는 개정이면 apperr.NotFound.
//
// 승인 개정만 캐시한다. DRAFT 는 계속 바뀌므로 캐시에 굳으면 고친 내용이 반영되지 않는다.
func (s *Service) Route(ctx context.Context, routeRevID int64) (*Route, error) {
	route, err := s.routes.GetOrLoad(ctx, routeRevID, func(ctx context.Context) (*Route, error) {
		return LoadRoute(ctx, dbgen.New(s.pool), routeRevID)
	})
	if err != nil {
		return nil, err
	}

	// 승인 개정만 남긴다. 담은 뒤에 버리는 까닭은, 상태를 알려면 먼저 읽어야 하고,
	// 읽기는 GetOrLoad 안에서 해야 동시에 들어온 미스가 한 번만 DB 를 보기 때문이다.
	if route.Status != StatusApproved {
		s.routes.Invalidate(routeRevID)
	}
	return route, nil
}

// Equipment 는 장비 목록과 자격 공정을 돌려준다.
// 호출: 조회 API, Track-in 자격 검사 (W04-01).
// 캐시하지 않는다 — 장비 상태(E10)는 Track-in/out 이 계속 바꾸고, 판정이 이것을 본다.
func (s *Service) Equipment(ctx context.Context) ([]Equipment, error) {
	rows, err := dbgen.New(s.pool).ListEquipment(ctx)
	if err != nil {
		return nil, platformdb.MapError(err)
	}

	list := make([]Equipment, 0, len(rows))
	for _, row := range rows {
		list = append(list, Equipment{
			ID:        row.ID,
			Name:      row.Name,
			State:     row.State,
			Version:   row.Version,
			Processes: emptyIfNil(row.Processes),
		})
	}
	return list, nil
}

// CacheStat 은 라우팅 캐시의 현재 통계다.
// 호출: 시험. 상태 API 는 cache.Stats() 로 등록된 모든 캐시를 한 번에 본다.
func (s *Service) CacheStat() cache.Stat {
	return s.routes.Stat()
}

// LoadRoute 는 라우팅 한 벌을 읽어 모델로 만든다.
// 호출: Service.Route, 그리고 시드가 트랜잭션 안에서 자기 결과를 검사할 때.
// 질의자를 받는 이유는, 시드가 아직 커밋하지 않은 자기 트랜잭션을 읽어야 하기 때문이다.
// 오류: 없는 개정이면 apperr.NotFound.
func LoadRoute(ctx context.Context, queries *dbgen.Queries, routeRevID int64) (*Route, error) {
	header, err := queries.GetRouteRevision(ctx, routeRevID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.NotFound("라우팅 개정").WithDetail("route_rev_id", routeRevID)
		}
		return nil, platformdb.MapError(err)
	}

	stepRows, err := queries.ListRouteSteps(ctx, routeRevID)
	if err != nil {
		return nil, platformdb.MapError(err)
	}
	transitionRows, err := queries.ListRouteTransitions(ctx, routeRevID)
	if err != nil {
		return nil, platformdb.MapError(err)
	}
	qTimeRows, err := queries.ListQTimeRules(ctx, routeRevID)
	if err != nil {
		return nil, platformdb.MapError(err)
	}

	steps := make([]Step, 0, len(stepRows))
	for _, row := range stepRows {
		step, stepErr := stepFromRow(row)
		if stepErr != nil {
			return nil, stepErr
		}
		steps = append(steps, step)
	}

	transitions := make([]Transition, 0, len(transitionRows))
	for _, row := range transitionRows {
		transitions = append(transitions, Transition{
			FromStepCode: row.FromStepCode,
			Judgement:    Judgement(row.Judgement),
			Condition:    Condition(row.Condition),
			Kind:         TransitionKind(row.Kind),
			ToStepCode:   row.ToStepCode,
			HoldReason:   row.HoldReason.String,
		})
	}

	rules := make([]QTimeRule, 0, len(qTimeRows))
	for _, row := range qTimeRows {
		ratio, ratioErr := numericToFloat(row.WarnRatio)
		if ratioErr != nil {
			return nil, fmt.Errorf("q_time %s → %s 의 warn_ratio: %w",
				row.FromStepCode, row.ToStepCode, ratioErr)
		}
		rules = append(rules, QTimeRule{
			FromStepCode: row.FromStepCode,
			ToStepCode:   row.ToStepCode,
			LimitMinutes: int(row.LimitMinutes),
			WarnRatio:    ratio,
			RecleanLimit: int(row.RecleanLimit),
		})
	}

	return NewRoute(RouteHeader{
		ID:          header.ID,
		ProductCode: header.ProductCode,
		Code:        header.Code,
		Rev:         int(header.Rev),
		Status:      Status(header.Status),
		ReworkLimit: int(header.ReworkLimit),
	}, steps, transitions, rules), nil
}

// stepFromRow 는 단계 한 줄을 모델로 바꾼다 (규격 배열을 항목별로 풀어 담는다).
func stepFromRow(row dbgen.ListRouteStepsRow) (Step, error) {
	specs := make([]Spec, 0, len(row.SpecItems))
	for i, item := range row.SpecItems {
		if i >= len(row.SpecLsls) || i >= len(row.SpecUsls) || i >= len(row.SpecUnits) {
			return Step{}, fmt.Errorf("단계 %s 의 규격 배열 길이가 맞지 않는다", row.StepCode)
		}
		lsl, err := numericToFloat(row.SpecLsls[i])
		if err != nil {
			return Step{}, fmt.Errorf("단계 %s 규격 %s 의 lsl: %w", row.StepCode, item, err)
		}
		usl, err := numericToFloat(row.SpecUsls[i])
		if err != nil {
			return Step{}, fmt.Errorf("단계 %s 규격 %s 의 usl: %w", row.StepCode, item, err)
		}
		specs = append(specs, Spec{Item: item, LSL: lsl, USL: usl, Unit: row.SpecUnits[i]})
	}

	var sampling *Sampling
	if row.HasSampling {
		sampling = &Sampling{Slots: row.SampleSlots}
	}

	var params map[string]any
	if len(row.RecipeParams) > 0 {
		if err := json.Unmarshal(row.RecipeParams, &params); err != nil {
			return Step{}, fmt.Errorf("단계 %s 의 레시피 params: %w", row.StepCode, err)
		}
	}

	return Step{
		ID:                 row.ID,
		StepCode:           row.StepCode,
		Seq:                int(row.Seq),
		ProcessCode:        row.ProcessCode,
		Name:               row.Name,
		ReworkOnly:         row.ReworkOnly,
		Evidence:           Evidence(row.CompletionEvidence),
		RecipeCode:         row.RecipeCode.String,
		RecipeRev:          int(row.RecipeRev.Int32),
		RecipeParams:       params,
		NeedsMaterial:      row.NeedsMaterial,
		Specs:              specs,
		Sampling:           sampling,
		QualifiedEquipment: emptyIfNil(row.QualifiedEquipment),
	}, nil
}

// numericToFloat 는 PostgreSQL numeric 을 float64 로 바꾼다.
// 규격·비율은 화면과 판정에서 실수로 쓰므로, 읽는 자리에서 한 번만 바꾼다.
func numericToFloat(value pgtype.Numeric) (float64, error) {
	if !value.Valid {
		return 0, errors.New("numeric 값이 NULL 이다")
	}
	converted, err := value.Float64Value()
	if err != nil {
		return 0, fmt.Errorf("numeric 을 실수로 바꿀 수 없다: %w", err)
	}
	return converted.Float64, nil
}

// emptyIfNil 은 nil 슬라이스를 길이 0 슬라이스로 바꾼다 (JSON 에서 null 대신 [] 로 나가게).
func emptyIfNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
