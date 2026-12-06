// 파일: internal/seed/apply.go
// 목적: 시드 YAML 을 한 트랜잭션으로 DB 에 넣고, 검사기를 통과하지 못하면 한 줄도 남기지 않는다.
// 기능:
//   - Options, Result: 시드 입력(비밀번호)과 결과(만든 것·경고·비밀번호·토큰)
//   - Apply: 시드 한 벌을 넣는다 (두 번 돌려도 행이 늘지 않는다)
//   - applier: 트랜잭션 하나 안에서 단계별로 넣는 내부 구조체
//   - routeSignature: 이미 있는 라우팅과 YAML 내용이 다른지 비교하는 서명
// 연관:
//   - internal/seed/doc.go — 패키지 문서 주석
//   - internal/seed/model.go — 읽어 들인 YAML 구조체
//   - internal/seed/apply_test.go — 두 번 실행·롤백·경고 시험
//   - seed/master.yaml — 넣는 자료
//   - seed/embed.go — master.yaml 을 embed 로 안고 있는 쪽
//   - internal/masterdata/validate.go — 넣은 뒤 검사 (Issue 가 있으면 롤백)
//   - internal/masterdata/load.go — 트랜잭션 안에서 다시 읽는 LoadRoute
//   - internal/platform/db/tx.go — InTx (트랜잭션 경계는 서비스 계층)
//   - internal/platform/auth/password.go — 사용자 비밀번호 해시
//   - internal/platform/auth/session.go — 서비스 토큰 생성 (NewSessionToken)
//   - internal/platform/auth/actor.go — 역할 이름 확인
//   - internal/platform/db/gen/masterdata.sql.go — 삽입·승인 쿼리
//   - internal/platform/db/gen/auth.sql.go — 사용자·서비스 토큰 쿼리
//   - db/queries/masterdata.sql — 쿼리 원본
//   - db/queries/auth.sql — 사용자·토큰 쿼리 원본
//   - cmd/wafermes/seed.go — wafermes seed 명령
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-01, FR-MD-05 / TC-MD-001, TC-MD-002, TC-MD-005

package seed

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/masterdata"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/auth"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/clock"
	platformdb "github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/db"
	dbgen "github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/db/gen"
)

// seedActor 는 시드가 넣은 행의 created_by·approved_by 에 적는 이름이다.
// 사람 아이디를 적으면 감사 기록에서 사람이 승인한 것과 구별할 수 없다.
const seedActor = "seed"

// passwordBytes 는 비밀번호를 지정하지 않았을 때 만드는 무작위 바이트 수다
// (base64url 로 22자 — 지시문서의 "16자 이상"을 넘긴다).
const passwordBytes = 16

// Options 는 시드 실행 설정이다.
type Options struct {
	// Password 는 새로 만드는 사용자 전원에게 줄 비밀번호다.
	// 비우면 무작위로 만들어 Result.Password 로 알려준다 — 모든 환경에 같은 기본 비밀번호를
	// 박아 두면 그것이 사실상 공개 비밀번호가 되기 때문이다.
	Password string
}

// Result 는 시드가 무엇을 했는지다. 명령이 사람에게 그대로 보여준다.
type Result struct {
	// Created 는 이번 실행에서 새로 만든 것들의 설명이다 (아무것도 없으면 길이 0).
	Created []string
	// Warnings 는 자연키가 같은데 내용이 다른 것들이다. 승인된 기준정보는 덮어쓸 수 없으므로
	// 시드는 멈추지 않고 사람에게 알린다 (개정을 올리는 것은 사람의 판단이다).
	Warnings []string
	// Password 는 이번 실행에서 사용자를 만들었을 때만 채워진다.
	Password string
	// ServiceTokens 는 이번 실행에서 만든 서비스 토큰의 평문이다 (아이디 → 토큰).
	// DB 에는 해시만 저장되므로 이 값은 다시 볼 수 없다.
	ServiceTokens map[string]string
}

// Apply 는 시드 YAML 을 DB 에 넣는다.
// 호출: cmd/wafermes/seed.go, 그리고 기준정보를 필요로 하는 시험.
//
// 트랜잭션 하나로 묶는 이유: 라우팅은 단계·이동·규격·샘플·Q-time 이 모두 맞아야 쓸 수 있고,
// 절반만 들어간 기준정보는 아무 LOT 도 돌릴 수 없으면서 고치기는 더 어렵다.
// 검사기(masterdata.ValidateRoute)가 Issue 를 하나라도 찾으면 전체를 되돌린다.
//
// 두 번 돌려도 행이 늘지 않는다 — 자연키(코드·개정·아이디)로 이미 있는 것을 건너뛴다.
// 이미 있는 사용자의 비밀번호는 덮어쓰지 않는다 (시드를 돌릴 때마다 현장 단말이 막히면 안 된다).
//
// 잠금: 새 행만 넣으므로 업무 표를 잠그지 않는다. 트랜잭션 안에서 네트워크 호출은 하지 않는다.
// 오류: YAML 오류, 모르는 역할 이름, 검사기 Issue(문구에 Issue 코드가 들어간다), DB 오류.
func Apply(ctx context.Context, pool *pgxpool.Pool, clk clock.Clock, data []byte, opts Options) (Result, error) {
	file, err := Parse(data)
	if err != nil {
		return Result{}, err
	}

	var result Result
	err = platformdb.InTx(ctx, pool, func(ctx context.Context, tx pgx.Tx) error {
		worker := &applier{queries: dbgen.New(tx), clk: clk, file: file, opts: opts}
		if runErr := worker.run(ctx); runErr != nil {
			return runErr
		}
		result = worker.result
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	return result, nil
}

// applier 는 트랜잭션 하나 안에서 시드를 넣는다. 단계마다 상태를 들고 다녀야 해서 구조체로 둔다.
type applier struct {
	queries *dbgen.Queries
	clk     clock.Clock
	file    File
	opts    Options
	result  Result
}

// run 은 시드 한 벌을 순서대로 넣는다.
// 순서가 정해진 이유: 레시피가 있어야 단계가 레시피를 가리킬 수 있고,
// 단계가 있어야 이동·Q-time 이 단계를 가리킬 수 있고, 내용이 다 들어간 뒤에야 승인할 수 있다.
func (a *applier) run(ctx context.Context) error {
	productRevID, newProduct, err := a.applyProduct(ctx)
	if err != nil {
		return err
	}

	recipeIDs, newRecipeIDs, err := a.applyRecipes(ctx)
	if err != nil {
		return err
	}

	routeRevID, newRoute, err := a.applyRoute(ctx, productRevID, recipeIDs)
	if err != nil {
		return err
	}

	if err := a.applyEquipment(ctx); err != nil {
		return err
	}
	if err := a.applyUsers(ctx); err != nil {
		return err
	}
	if err := a.applyServiceTokens(ctx); err != nil {
		return err
	}

	// 넣은 결과를 그대로 다시 읽어 검사한다. YAML 을 검사하는 것보다 강한데,
	// 넣는 과정에서 생긴 잘못(단계를 빠뜨렸다거나)까지 같이 잡히기 때문이다.
	// 아직 커밋 전이므로 같은 트랜잭션의 질의자로 읽는다.
	route, err := masterdata.LoadRoute(ctx, a.queries, routeRevID)
	if err != nil {
		return err
	}
	if issues := masterdata.ValidateRoute(route); len(issues) > 0 {
		return fmt.Errorf("라우팅 %s rev %d 이 검사를 통과하지 못해 시드를 되돌렸다:\n%s",
			route.Code, route.Rev, formatIssues(issues))
	}

	return a.approve(ctx, productRevID, newProduct, newRecipeIDs, routeRevID, newRoute)
}

// applyProduct 는 제품 개정을 넣는다 (이미 있으면 그 id 를 쓴다).
func (a *applier) applyProduct(ctx context.Context) (int64, bool, error) {
	product := a.file.Product

	existing, err := a.queries.GetProductRevisionByCode(ctx, dbgen.GetProductRevisionByCodeParams{
		ProductCode: product.Code,
		Rev:         int32(product.Rev),
	})
	if err == nil {
		return existing.ID, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, false, platformdb.MapError(err)
	}

	id, err := a.queries.InsertProductRevision(ctx, dbgen.InsertProductRevisionParams{
		ProductCode: product.Code,
		Rev:         int32(product.Rev),
		CreatedBy:   seedActor,
	})
	if err != nil {
		return 0, false, fmt.Errorf("제품 %s rev %d: %w", product.Code, product.Rev, platformdb.MapError(err))
	}
	a.created("제품 %s rev %d", product.Code, product.Rev)
	return id, true, nil
}

// applyRecipes 는 레시피 개정을 넣고, 공정 코드 → 개정 id 를 돌려준다.
// 두 번째 돌려주는 값은 이번에 새로 만든 개정 id 들이다 (승인 대상).
func (a *applier) applyRecipes(ctx context.Context) (map[string]int64, []int64, error) {
	byProcess := make(map[string]int64, len(a.file.Recipes))
	var newIDs []int64

	for _, recipe := range a.file.Recipes {
		params, err := marshalParams(recipe.Params)
		if err != nil {
			return nil, nil, fmt.Errorf("레시피 %s params: %w", recipe.Code, err)
		}

		existing, err := a.queries.GetRecipeRevisionByCode(ctx, dbgen.GetRecipeRevisionByCodeParams{
			Code: recipe.Code,
			Rev:  int32(recipe.Rev),
		})
		if err == nil {
			a.warnIfDifferent(fmt.Sprintf("레시피 %s rev %d", recipe.Code, recipe.Rev),
				recipeSignature(recipe.Process, params), recipeSignature(existing.ProcessCode, existing.Params))
			byProcess[recipe.Process] = existing.ID
			continue
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, platformdb.MapError(err)
		}

		id, err := a.queries.InsertRecipeRevision(ctx, dbgen.InsertRecipeRevisionParams{
			ProcessCode: recipe.Process,
			Code:        recipe.Code,
			Rev:         int32(recipe.Rev),
			Params:      params,
			CreatedBy:   seedActor,
		})
		if err != nil {
			return nil, nil, fmt.Errorf("레시피 %s rev %d: %w", recipe.Code, recipe.Rev, platformdb.MapError(err))
		}
		a.created("레시피 %s rev %d (%s)", recipe.Code, recipe.Rev, recipe.Process)
		byProcess[recipe.Process] = id
		newIDs = append(newIDs, id)
	}

	return byProcess, newIDs, nil
}

// applyRoute 는 라우팅 개정과 그 단계·이동·규격·샘플·Q-time 을 넣는다.
// 이미 있으면 내용만 비교해 경고하고, 한 줄도 바꾸지 않는다 (승인된 개정은 DB 트리거가 막는다).
func (a *applier) applyRoute(ctx context.Context, productRevID int64, recipeIDs map[string]int64) (int64, bool, error) {
	spec := a.file.Route

	existing, err := a.queries.GetRouteRevisionByCode(ctx, dbgen.GetRouteRevisionByCodeParams{
		Code: spec.Code,
		Rev:  int32(spec.Rev),
	})
	if err == nil {
		stored, loadErr := masterdata.LoadRoute(ctx, a.queries, existing.ID)
		if loadErr != nil {
			return 0, false, loadErr
		}
		a.warnIfDifferent(fmt.Sprintf("라우팅 %s rev %d", spec.Code, spec.Rev),
			routeSignature(a.file.RouteModel()), routeSignature(stored))
		return existing.ID, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, false, platformdb.MapError(err)
	}

	routeRevID, err := a.queries.InsertRouteRevision(ctx, dbgen.InsertRouteRevisionParams{
		ProductRevID: productRevID,
		Code:         spec.Code,
		Rev:          int32(spec.Rev),
		ReworkLimit:  int32(spec.ReworkLimit),
		CreatedBy:    seedActor,
	})
	if err != nil {
		return 0, false, fmt.Errorf("라우팅 %s rev %d: %w", spec.Code, spec.Rev, platformdb.MapError(err))
	}

	stepIDs, err := a.insertSteps(ctx, routeRevID, recipeIDs)
	if err != nil {
		return 0, false, err
	}
	if err := a.insertTransitions(ctx, routeRevID, stepIDs); err != nil {
		return 0, false, err
	}
	if err := a.insertQTimeRules(ctx, routeRevID, stepIDs); err != nil {
		return 0, false, err
	}

	a.created("라우팅 %s rev %d (단계 %d · 이동 %d · Q-time %d)",
		spec.Code, spec.Rev, len(spec.Steps), len(spec.Transitions), len(spec.QTime))
	return routeRevID, true, nil
}

// insertSteps 는 단계와 그 규격·샘플 계획을 넣고, 단계 코드 → 단계 id 를 돌려준다.
func (a *applier) insertSteps(ctx context.Context, routeRevID int64, recipeIDs map[string]int64) (map[string]int64, error) {
	stepIDs := make(map[string]int64, len(a.file.Route.Steps))

	for _, step := range a.file.Route.Steps {
		recipeRevID := pgtype.Int8{}
		if id, ok := recipeIDs[step.Process]; ok {
			recipeRevID = pgtype.Int8{Int64: id, Valid: true}
		}

		stepID, err := a.queries.InsertRouteStep(ctx, dbgen.InsertRouteStepParams{
			RouteRevID:         routeRevID,
			StepCode:           step.Code,
			Seq:                int32(step.Seq),
			ProcessCode:        step.Process,
			Name:               step.Name,
			ReworkOnly:         step.ReworkOnly,
			CompletionEvidence: step.Evidence,
			RecipeRevID:        recipeRevID,
			NeedsMaterial:      step.NeedsMaterial,
		})
		if err != nil {
			return nil, fmt.Errorf("단계 %s: %w", step.Code, platformdb.MapError(err))
		}
		stepIDs[step.Code] = stepID

		for _, spec := range step.Specs {
			lsl, err := toNumeric(spec.LSL)
			if err != nil {
				return nil, fmt.Errorf("단계 %s 규격 %s lsl: %w", step.Code, spec.Item, err)
			}
			usl, err := toNumeric(spec.USL)
			if err != nil {
				return nil, fmt.Errorf("단계 %s 규격 %s usl: %w", step.Code, spec.Item, err)
			}
			if err := a.queries.InsertSpecLimit(ctx, dbgen.InsertSpecLimitParams{
				StepID: stepID, Item: spec.Item, Lsl: lsl, Usl: usl, Unit: spec.Unit,
			}); err != nil {
				return nil, fmt.Errorf("단계 %s 규격 %s: %w", step.Code, spec.Item, platformdb.MapError(err))
			}
		}

		if step.SampleSlots.Present {
			// 전수는 빈 배열로 넣는다 (슬롯 행이 아예 없는 것 = 계측 단계가 아님 과 구별된다).
			slots := step.SampleSlots.Slots
			if slots == nil {
				slots = []int32{}
			}
			if err := a.queries.InsertSamplingPlan(ctx, dbgen.InsertSamplingPlanParams{
				StepID: stepID, Slots: slots,
			}); err != nil {
				return nil, fmt.Errorf("단계 %s 샘플 계획: %w", step.Code, platformdb.MapError(err))
			}
		}
	}

	return stepIDs, nil
}

// insertTransitions 는 이동 규칙을 넣는다. 모르는 단계 코드를 가리키면 거기서 멈춘다 —
// DB 외래키도 막지만, 어느 줄이 틀렸는지 알려주는 쪽이 고치기 쉽다.
func (a *applier) insertTransitions(ctx context.Context, routeRevID int64, stepIDs map[string]int64) error {
	for _, transition := range a.file.Route.Transitions {
		fromID, ok := stepIDs[transition.From]
		if !ok {
			return fmt.Errorf("이동의 from 단계 %q 가 라우팅에 없다", transition.From)
		}

		toID := pgtype.Int8{}
		if transition.To != "" {
			id, found := stepIDs[transition.To]
			if !found {
				return fmt.Errorf("이동 %s → %q 의 도착 단계가 라우팅에 없다", transition.From, transition.To)
			}
			toID = pgtype.Int8{Int64: id, Valid: true}
		}

		holdReason := pgtype.Text{}
		if transition.HoldReason != "" {
			holdReason = pgtype.Text{String: transition.HoldReason, Valid: true}
		}

		condition := transition.Condition
		if condition == "" {
			condition = string(masterdata.ConditionAlways)
		}

		if err := a.queries.InsertRouteTransition(ctx, dbgen.InsertRouteTransitionParams{
			RouteRevID: routeRevID,
			FromStepID: fromID,
			Judgement:  transition.Judgement,
			Condition:  condition,
			Kind:       transition.Kind,
			ToStepID:   toID,
			HoldReason: holdReason,
		}); err != nil {
			return fmt.Errorf("이동 %s %s %s: %w",
				transition.From, transition.Judgement, condition, platformdb.MapError(err))
		}
	}
	return nil
}

// insertQTimeRules 는 Q-time 규칙을 넣는다.
func (a *applier) insertQTimeRules(ctx context.Context, routeRevID int64, stepIDs map[string]int64) error {
	for _, rule := range a.file.Route.QTime {
		fromID, ok := stepIDs[rule.From]
		if !ok {
			return fmt.Errorf("q_time 의 from 단계 %q 가 라우팅에 없다", rule.From)
		}
		toID, ok := stepIDs[rule.To]
		if !ok {
			return fmt.Errorf("q_time 의 to 단계 %q 가 라우팅에 없다", rule.To)
		}

		warnRatio, err := toNumeric(rule.WarnRatio)
		if err != nil {
			return fmt.Errorf("q_time %s → %s 의 warn_ratio: %w", rule.From, rule.To, err)
		}

		if err := a.queries.InsertQTimeRule(ctx, dbgen.InsertQTimeRuleParams{
			RouteRevID:   routeRevID,
			FromStepID:   fromID,
			ToStepID:     toID,
			LimitMinutes: int32(rule.LimitMinutes),
			WarnRatio:    warnRatio,
			RecleanLimit: int32(rule.RecleanLimit),
		}); err != nil {
			return fmt.Errorf("q_time %s → %s: %w", rule.From, rule.To, platformdb.MapError(err))
		}
	}
	return nil
}

// applyEquipment 는 장비와 자격 공정을 넣는다.
// 장비는 개정 대상이 아니라 상태를 가진 설비이므로, 이미 있으면 상태를 건드리지 않고 내용만 비교한다.
func (a *applier) applyEquipment(ctx context.Context) error {
	rows, err := a.queries.ListEquipment(ctx)
	if err != nil {
		return platformdb.MapError(err)
	}
	existing := make(map[string]dbgen.ListEquipmentRow, len(rows))
	for _, row := range rows {
		existing[row.ID] = row
	}

	for _, equipment := range a.file.Equipment {
		if found, ok := existing[equipment.ID]; ok {
			a.warnIfDifferent(fmt.Sprintf("장비 %s", equipment.ID),
				equipmentSignature(equipment.Name, equipment.Processes),
				equipmentSignature(found.Name, found.Processes))
			continue
		}

		if err := a.queries.InsertEquipment(ctx, dbgen.InsertEquipmentParams{
			ID: equipment.ID, Name: equipment.Name,
		}); err != nil {
			return fmt.Errorf("장비 %s: %w", equipment.ID, platformdb.MapError(err))
		}
		for _, process := range equipment.Processes {
			if err := a.queries.InsertEquipmentCapability(ctx, dbgen.InsertEquipmentCapabilityParams{
				EquipmentID: equipment.ID, ProcessCode: process,
			}); err != nil {
				return fmt.Errorf("장비 %s 자격 %s: %w", equipment.ID, process, platformdb.MapError(err))
			}
		}
		a.created("장비 %s (%s · 자격 %s)", equipment.ID, equipment.Name, processList(equipment.Processes))
	}
	return nil
}

// applyUsers 는 없는 사용자만 만든다.
// 이미 있는 사용자의 비밀번호·역할은 덮어쓰지 않는다 — 시드를 다시 돌릴 때마다
// 현장 단말이 로그인에서 막히면 안 되기 때문이다 (역할을 바꾸려면 wafermes user add 를 쓴다).
func (a *applier) applyUsers(ctx context.Context) error {
	if len(a.file.Users) == 0 {
		return nil
	}

	ids, err := a.queries.ListUserIDs(ctx)
	if err != nil {
		return platformdb.MapError(err)
	}

	password := a.opts.Password
	if password == "" {
		password, err = generatePassword()
		if err != nil {
			return err
		}
	}

	createdAny := false
	for _, user := range a.file.Users {
		if slices.Contains(ids, user.ID) {
			continue
		}
		if err := checkRoles(user.ID, user.Roles); err != nil {
			return err
		}

		hash, hashErr := auth.Hash(password)
		if hashErr != nil {
			return fmt.Errorf("사용자 %s 의 비밀번호를 해시할 수 없다: %w", user.ID, hashErr)
		}
		if err := a.queries.UpsertUser(ctx, dbgen.UpsertUserParams{
			ID:           user.ID,
			DisplayName:  user.Name,
			PasswordHash: hash,
			Roles:        user.Roles,
		}); err != nil {
			return fmt.Errorf("사용자 %s: %w", user.ID, platformdb.MapError(err))
		}
		a.created("사용자 %s (%s · %s)", user.ID, user.Name, processList(user.Roles))
		createdAny = true
	}

	if createdAny {
		a.result.Password = password
	}
	return nil
}

// applyServiceTokens 는 없는 서비스 토큰만 만들고 평문을 Result 로 돌려준다.
// 평문은 DB 에 저장되지 않으므로, 이 결과를 놓치면 토큰을 다시 만들어야 한다.
func (a *applier) applyServiceTokens(ctx context.Context) error {
	if len(a.file.ServiceTokens) == 0 {
		return nil
	}

	ids, err := a.queries.ListServiceTokenIDs(ctx)
	if err != nil {
		return platformdb.MapError(err)
	}

	for _, token := range a.file.ServiceTokens {
		if slices.Contains(ids, token.ID) {
			continue
		}
		if err := checkRoles(token.ID, token.Roles); err != nil {
			return err
		}

		plain, hash, tokenErr := auth.NewSessionToken()
		if tokenErr != nil {
			return fmt.Errorf("서비스 토큰 %s 를 만들 수 없다: %w", token.ID, tokenErr)
		}
		if err := a.queries.UpsertServiceToken(ctx, dbgen.UpsertServiceTokenParams{
			ID: token.ID, TokenHash: hash, Roles: token.Roles,
		}); err != nil {
			return fmt.Errorf("서비스 토큰 %s: %w", token.ID, platformdb.MapError(err))
		}

		if a.result.ServiceTokens == nil {
			a.result.ServiceTokens = make(map[string]string, len(a.file.ServiceTokens))
		}
		a.result.ServiceTokens[token.ID] = plain
		a.created("서비스 토큰 %s (%s)", token.ID, processList(token.Roles))
	}
	return nil
}

// approve 는 이번 실행에서 만든 개정만 승인한다.
// 이미 승인된 개정에 UPDATE 를 다시 쏘면 승인 시각이 바뀌고, DB 트리거가 그것을 막는다.
func (a *applier) approve(ctx context.Context, productRevID int64, newProduct bool,
	newRecipeIDs []int64, routeRevID int64, newRoute bool) error {
	approvedBy := pgtype.Text{String: seedActor, Valid: true}
	approvedAt := pgtype.Timestamptz{Time: a.clk.Now(), Valid: true}

	if newProduct {
		if err := a.queries.ApproveProductRevision(ctx, dbgen.ApproveProductRevisionParams{
			ID: productRevID, ApprovedBy: approvedBy, ApprovedAt: approvedAt,
		}); err != nil {
			return fmt.Errorf("제품 개정 승인: %w", platformdb.MapError(err))
		}
	}
	for _, id := range newRecipeIDs {
		if err := a.queries.ApproveRecipeRevision(ctx, dbgen.ApproveRecipeRevisionParams{
			ID: id, ApprovedBy: approvedBy, ApprovedAt: approvedAt,
		}); err != nil {
			return fmt.Errorf("레시피 개정 승인: %w", platformdb.MapError(err))
		}
	}
	if newRoute {
		if err := a.queries.ApproveRouteRevision(ctx, dbgen.ApproveRouteRevisionParams{
			ID: routeRevID, ApprovedBy: approvedBy, ApprovedAt: approvedAt,
		}); err != nil {
			return fmt.Errorf("라우팅 개정 승인: %w", platformdb.MapError(err))
		}
	}
	return nil
}

// created 는 만든 것을 결과에 적는다.
func (a *applier) created(format string, args ...any) {
	a.result.Created = append(a.result.Created, fmt.Sprintf(format, args...))
}

// warnIfDifferent 는 자연키가 같은데 내용이 다르면 경고만 남긴다 (실패시키지 않는다).
func (a *applier) warnIfDifferent(what, wanted, stored string) {
	if wanted == stored {
		return
	}
	a.result.Warnings = append(a.result.Warnings,
		fmt.Sprintf("%s 는 이미 있고 내용이 시드와 다르다 — 승인된 기준정보는 덮어쓸 수 없으므로 그대로 두었다. "+
			"바꾸려면 rev 를 올린 새 개정을 적는다.", what))
}

// formatIssues 는 검사기 Issue 목록을 사람이 읽는 여러 줄로 만든다.
func formatIssues(issues []masterdata.Issue) string {
	lines := make([]string, 0, len(issues))
	for _, issue := range issues {
		lines = append(lines, "  - "+issue.Error())
	}
	return strings.Join(lines, "\n")
}

// checkRoles 는 역할 이름 오타를 미리 막는다.
// DB 검사 제약도 막지만, 오류 문구가 사람이 읽기 어렵다.
func checkRoles(ownerID string, roles []string) error {
	if len(roles) == 0 {
		return fmt.Errorf("%s 의 역할이 비었다", ownerID)
	}
	for _, role := range roles {
		if !auth.IsValidRole(role) {
			return fmt.Errorf("%s 의 모르는 역할: %q (쓸 수 있는 역할: %s)",
				ownerID, role, strings.Join(auth.AllRoles, " "))
		}
	}
	return nil
}

// generatePassword 는 무작위 비밀번호를 만든다 (base64url 22자).
func generatePassword() (string, error) {
	raw := make([]byte, passwordBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("무작위 비밀번호를 만들 수 없다: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// marshalParams 는 레시피 params 를 jsonb 바이트열로 바꾼다 (비면 빈 객체).
func marshalParams(params map[string]any) ([]byte, error) {
	if params == nil {
		params = map[string]any{}
	}
	return json.Marshal(params)
}

// toNumeric 은 실수를 PostgreSQL numeric 으로 바꾼다.
// 문자열을 거치는 이유는 2 진 부동소수를 10 진 numeric 으로 바꿀 때
// 0.8 이 0.7999… 로 들어가는 것을 막기 위해서다.
func toNumeric(value float64) (pgtype.Numeric, error) {
	var numeric pgtype.Numeric
	if err := numeric.Scan(strconv.FormatFloat(value, 'f', -1, 64)); err != nil {
		return pgtype.Numeric{}, fmt.Errorf("%v 를 numeric 으로 바꿀 수 없다: %w", value, err)
	}
	return numeric, nil
}

// recipeSignature 는 레시피 내용을 비교용 문자열로 만든다.
// params 는 jsonb 가 공백·키 순서를 정규화하므로, 양쪽을 같은 방식으로 다시 쓴 뒤 비교한다.
func recipeSignature(processCode string, params []byte) string {
	return fmt.Sprintf("process=%s params=%s", processCode, canonicalJSON(params))
}

// canonicalJSON 은 JSON 바이트열을 키 순서·공백이 같은 형태로 다시 쓴다.
// 읽을 수 없으면 원문을 그대로 쓴다 (비교에만 쓰므로 오류로 멈출 필요가 없다).
func canonicalJSON(raw []byte) string {
	if len(raw) == 0 {
		return "{}"
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return string(raw)
	}
	rewritten, err := json.Marshal(value)
	if err != nil {
		return string(raw)
	}
	return string(rewritten)
}

// equipmentSignature 는 장비 내용을 비교용 문자열로 만든다 (상태·version 은 제외 — 운영 중 바뀐다).
func equipmentSignature(name string, processes []string) string {
	sorted := slices.Clone(processes)
	slices.Sort(sorted)
	return fmt.Sprintf("name=%s processes=%s", name, processList(sorted))
}

// routeSignature 는 라우팅 내용을 비교용 문자열로 만든다.
// id·상태·자격 장비·레시피 params 는 넣지 않는다 — 라우팅 자체의 내용이 아니거나,
// YAML 쪽에 아직 없는 값이어서 늘 다르게 나오기 때문이다.
func routeSignature(route *masterdata.Route) string {
	var out strings.Builder
	fmt.Fprintf(&out, "product=%s code=%s rev=%d rework_limit=%d\n",
		route.ProductCode, route.Code, route.Rev, route.ReworkLimit)

	steps := slices.Clone(route.Steps)
	sort.Slice(steps, func(i, j int) bool { return steps[i].StepCode < steps[j].StepCode })
	for _, step := range steps {
		fmt.Fprintf(&out, "step %s seq=%d process=%s name=%s rework_only=%t evidence=%s recipe=%s/%d material=%t sampling=%s\n",
			step.StepCode, step.Seq, step.ProcessCode, step.Name, step.ReworkOnly, step.Evidence,
			step.RecipeCode, step.RecipeRev, step.NeedsMaterial, samplingSignature(step.Sampling))

		specs := slices.Clone(step.Specs)
		sort.Slice(specs, func(i, j int) bool { return specs[i].Item < specs[j].Item })
		for _, spec := range specs {
			fmt.Fprintf(&out, "  spec %s %g %g %s\n", spec.Item, spec.LSL, spec.USL, spec.Unit)
		}
	}

	transitions := slices.Clone(route.TransitionList)
	sort.Slice(transitions, func(i, j int) bool {
		left, right := transitions[i], transitions[j]
		if left.FromStepCode != right.FromStepCode {
			return left.FromStepCode < right.FromStepCode
		}
		if left.Judgement != right.Judgement {
			return left.Judgement < right.Judgement
		}
		return left.Condition < right.Condition
	})
	for _, transition := range transitions {
		fmt.Fprintf(&out, "transition %s %s %s kind=%s to=%s hold=%s\n",
			transition.FromStepCode, transition.Judgement, transition.Condition,
			transition.Kind, transition.ToStepCode, transition.HoldReason)
	}

	rules := slices.Clone(route.QTimeRules)
	sort.Slice(rules, func(i, j int) bool {
		if rules[i].FromStepCode != rules[j].FromStepCode {
			return rules[i].FromStepCode < rules[j].FromStepCode
		}
		return rules[i].ToStepCode < rules[j].ToStepCode
	})
	for _, rule := range rules {
		fmt.Fprintf(&out, "qtime %s->%s limit=%d warn=%g reclean=%d\n",
			rule.FromStepCode, rule.ToStepCode, rule.LimitMinutes, rule.WarnRatio, rule.RecleanLimit)
	}

	return out.String()
}

// samplingSignature 는 샘플 계획을 비교용 문자열로 만든다.
// 계획이 없는 것(계측 아님)과 빈 슬롯(전수)은 다른 뜻이므로 다르게 적는다.
func samplingSignature(sampling *masterdata.Sampling) string {
	switch {
	case sampling == nil:
		return "none"
	case sampling.All():
		return "all"
	default:
		slots := make([]string, 0, len(sampling.Slots))
		for _, slot := range sampling.Slots {
			slots = append(slots, strconv.Itoa(int(slot)))
		}
		return strings.Join(slots, ",")
	}
}

// processList 는 문자열 목록을 사람이 읽는 한 줄로 만든다 (비면 '없음').
func processList(values []string) string {
	if len(values) == 0 {
		return "없음"
	}
	return strings.Join(values, ", ")
}
