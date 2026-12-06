-- 파일: db/queries/masterdata.sql
-- 목적: 라우팅·레시피·규격·샘플·Q-time·장비를 읽고 시드가 넣는 SQL 을 손으로 쓴다 (ORM·쿼리 빌더 없음).
-- 기능:
--   - GetActiveRouteRevID: 활성 제품의 활성 라우팅 개정 id
--   - GetRouteRevision: 라우팅 개정 머리글
--   - ListRouteSteps: 단계 + 레시피 + 규격·샘플·자격 장비 (한 번에)
--   - ListRouteTransitions: 이동 규칙
--   - ListQTimeRules: Q-time 규칙
--   - ListEquipment: 장비와 자격 공정
--   - 시드용: InsertProductRevision, InsertRecipeRevision, InsertRouteRevision, InsertRouteStep,
--     InsertRouteTransition, InsertSpecLimit, InsertSamplingPlan, InsertQTimeRule,
--     InsertEquipment, InsertEquipmentCapability, ApproveProductRevision, ApproveRecipeRevision,
--     ApproveRouteRevision, GetProductRevisionByCode, GetRecipeRevisionByCode, GetRouteRevisionByCode,
--     GetEquipmentByID
-- 연관:
--   - db/migrations/0003_masterdata.up.sql — 이 쿼리가 보는 스키마
--   - internal/masterdata/load.go — 조회 쿼리를 쓰는 쪽
--   - internal/seed/apply.go — 삽입·승인 쿼리를 쓰는 쪽
--   - internal/platform/db/gen/masterdata.sql.go — 생성된 코드 (task gen)
--   - sqlc.yaml — 생성 설정
--   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
--   - 요구사항: FR-MD-01, FR-MD-02

-- 용도: 활성 제품의 활성 라우팅 개정 id. 승인 개정은 제품·라우팅 코드당 하나이므로 한 줄만 나온다.
-- name: GetActiveRouteRevID :one
SELECT rr.id
FROM route_revision rr
         JOIN product_revision pr ON pr.id = rr.product_rev_id
WHERE rr.status = 'APPROVED'
  AND pr.status = 'APPROVED'
ORDER BY rr.code
LIMIT 1;

-- 용도: 라우팅 개정 머리글 (제품 코드까지).
-- name: GetRouteRevision :one
SELECT rr.id,
       rr.code,
       rr.rev,
       rr.status,
       rr.rework_limit,
       pr.product_code
FROM route_revision rr
         JOIN product_revision pr ON pr.id = rr.product_rev_id
WHERE rr.id = $1;

-- 용도: 라우팅의 단계 전부를 레시피·규격·샘플·자격 장비까지 한 번에 읽는다.
-- 단계마다 따로 질의하면 Track-out 한 번에 열 번 왕복하게 된다.
-- name: ListRouteSteps :many
SELECT rs.id,
       rs.step_code,
       rs.seq,
       rs.process_code,
       rs.name,
       rs.rework_only,
       rs.completion_evidence,
       rs.needs_material,
       rec.code AS recipe_code,
       rec.rev  AS recipe_rev,
       rec.params AS recipe_params,
       sp.slots AS sample_slots,
       -- 샘플 계획 행이 아예 없는 단계(계측 아님)와 빈 배열(전수)을 구별해야 한다.
       (sp.step_id IS NOT NULL)::boolean AS has_sampling,
       COALESCE(
               (SELECT array_agg(sl.item ORDER BY sl.item)
                FROM spec_limit sl
                WHERE sl.step_id = rs.id),
               '{}'
       )::text[] AS spec_items,
       COALESCE(
               (SELECT array_agg(sl.lsl ORDER BY sl.item)
                FROM spec_limit sl
                WHERE sl.step_id = rs.id),
               '{}'
       )::numeric[] AS spec_lsls,
       COALESCE(
               (SELECT array_agg(sl.usl ORDER BY sl.item)
                FROM spec_limit sl
                WHERE sl.step_id = rs.id),
               '{}'
       )::numeric[] AS spec_usls,
       COALESCE(
               (SELECT array_agg(sl.unit ORDER BY sl.item)
                FROM spec_limit sl
                WHERE sl.step_id = rs.id),
               '{}'
       )::text[] AS spec_units,
       COALESCE(
               (SELECT array_agg(ec.equipment_id ORDER BY ec.equipment_id)
                FROM equipment_capability ec
                WHERE ec.process_code = rs.process_code),
               '{}'
       )::text[] AS qualified_equipment
FROM route_step rs
         LEFT JOIN recipe_revision rec ON rec.id = rs.recipe_rev_id
         LEFT JOIN sampling_plan sp ON sp.step_id = rs.id
WHERE rs.route_rev_id = $1
ORDER BY rs.seq;

-- 용도: 이동 규칙. 단계 코드로 돌려주므로 응용 코드가 id 를 다시 풀 필요가 없다.
-- name: ListRouteTransitions :many
SELECT t.judgement,
       t.condition,
       t.kind,
       t.hold_reason,
       f.step_code AS from_step_code,
       COALESCE(s.step_code, '') AS to_step_code
FROM route_transition t
         JOIN route_step f ON f.id = t.from_step_id
         LEFT JOIN route_step s ON s.id = t.to_step_id
WHERE t.route_rev_id = $1
ORDER BY f.seq, t.judgement, t.condition;

-- 용도: Q-time 규칙. 역시 단계 코드로 돌려준다.
-- name: ListQTimeRules :many
SELECT q.limit_minutes,
       q.warn_ratio,
       q.reclean_limit,
       f.step_code AS from_step_code,
       s.step_code AS to_step_code
FROM q_time_rule q
         JOIN route_step f ON f.id = q.from_step_id
         JOIN route_step s ON s.id = q.to_step_id
WHERE q.route_rev_id = $1
ORDER BY f.seq;

-- 용도: 장비 목록과 자격 공정. 자격 없는 장비도 나온다 (화면에서 '왜 못 쓰는지'를 보여준다).
-- name: ListEquipment :many
SELECT e.id,
       e.name,
       e.state,
       e.version,
       COALESCE(
               (SELECT array_agg(ec.process_code ORDER BY ec.process_code)
                FROM equipment_capability ec
                WHERE ec.equipment_id = e.id),
               '{}'
       )::text[] AS processes
FROM equipment e
ORDER BY e.id;

-- 용도: 시드가 제품 개정이 이미 있는지 본다.
-- name: GetProductRevisionByCode :one
SELECT id, product_code, rev, status
FROM product_revision
WHERE product_code = $1
  AND rev = $2;

-- 용도: 시드가 레시피 개정이 이미 있는지 본다.
-- name: GetRecipeRevisionByCode :one
SELECT id, process_code, code, rev, status, params
FROM recipe_revision
WHERE code = $1
  AND rev = $2;

-- 용도: 시드가 라우팅 개정이 이미 있는지 본다.
-- name: GetRouteRevisionByCode :one
SELECT id, code, rev, status, rework_limit
FROM route_revision
WHERE code = $1
  AND rev = $2;

-- 용도: 시드가 장비가 이미 있는지 본다.
-- name: GetEquipmentByID :one
SELECT id, name, state, version
FROM equipment
WHERE id = $1;

-- 용도: 시드가 제품 개정을 DRAFT 로 넣는다 (승인은 내용을 다 넣은 뒤에 한다).
-- name: InsertProductRevision :one
INSERT INTO product_revision (product_code, rev, status, created_by)
VALUES ($1, $2, 'DRAFT', $3)
RETURNING id;

-- 용도: 시드가 레시피 개정을 DRAFT 로 넣는다.
-- name: InsertRecipeRevision :one
INSERT INTO recipe_revision (process_code, code, rev, status, params, created_by)
VALUES ($1, $2, $3, 'DRAFT', $4, $5)
RETURNING id;

-- 용도: 시드가 라우팅 개정을 DRAFT 로 넣는다.
-- name: InsertRouteRevision :one
INSERT INTO route_revision (product_rev_id, code, rev, status, rework_limit, created_by)
VALUES ($1, $2, $3, 'DRAFT', $4, $5)
RETURNING id;

-- 용도: 시드가 단계를 넣는다.
-- name: InsertRouteStep :one
INSERT INTO route_step (route_rev_id, step_code, seq, process_code, name, rework_only,
                        completion_evidence, recipe_rev_id, needs_material)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id;

-- 용도: 시드가 이동 규칙을 넣는다.
-- name: InsertRouteTransition :exec
INSERT INTO route_transition (route_rev_id, from_step_id, judgement, condition, kind, to_step_id, hold_reason)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- 용도: 시드가 규격을 넣는다.
-- name: InsertSpecLimit :exec
INSERT INTO spec_limit (step_id, item, lsl, usl, unit)
VALUES ($1, $2, $3, $4, $5);

-- 용도: 시드가 샘플 계획을 넣는다. 빈 배열은 전수를 뜻한다.
-- name: InsertSamplingPlan :exec
INSERT INTO sampling_plan (step_id, slots)
VALUES ($1, sqlc.arg(slots)::int[]);

-- 용도: 시드가 Q-time 규칙을 넣는다.
-- name: InsertQTimeRule :exec
INSERT INTO q_time_rule (route_rev_id, from_step_id, to_step_id, limit_minutes, warn_ratio, reclean_limit)
VALUES ($1, $2, $3, $4, $5, $6);

-- 용도: 시드가 장비를 넣는다.
-- name: InsertEquipment :exec
INSERT INTO equipment (id, name)
VALUES ($1, $2);

-- 용도: 시드가 장비 자격을 넣는다.
-- name: InsertEquipmentCapability :exec
INSERT INTO equipment_capability (equipment_id, process_code)
VALUES ($1, $2);

-- 용도: 시드가 제품 개정을 승인한다 (내용을 다 넣은 뒤 한 번).
-- name: ApproveProductRevision :exec
UPDATE product_revision
SET status      = 'APPROVED',
    approved_by = $2,
    approved_at = $3
WHERE id = $1;

-- 용도: 시드가 레시피 개정을 승인한다.
-- name: ApproveRecipeRevision :exec
UPDATE recipe_revision
SET status      = 'APPROVED',
    approved_by = $2,
    approved_at = $3
WHERE id = $1;

-- 용도: 시드가 라우팅 개정을 승인한다. 이 뒤로는 단계·이동을 바꿀 수 없다.
-- name: ApproveRouteRevision :exec
UPDATE route_revision
SET status      = 'APPROVED',
    approved_by = $2,
    approved_at = $3
WHERE id = $1;
