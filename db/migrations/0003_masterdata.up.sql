-- 파일: db/migrations/0003_masterdata.up.sql
-- 목적: 라우팅·레시피·규격·샘플·Q-time·장비 기준정보를 넣고, 승인된 개정이 바뀌지 않게 잠근다.
-- 기능:
--   - product_revision, route_revision, recipe_revision: 승인 개정 (DRAFT → APPROVED → RETIRED)
--   - route_step, route_transition, spec_limit, sampling_plan, q_time_rule: 라우팅 내용
--   - equipment, equipment_capability: 장비와 자격 공정 (E10 상태)
--   - forbid_approved_revision_change: 승인 개정은 RETIRED 로만, 폐기 개정은 변경 금지
--   - forbid_approved_route_child / forbid_approved_step_child: 승인 라우팅의 자식 행 변경 금지
-- 연관:
--   - db/migrations/0003_masterdata.down.sql — 되돌리기
--   - db/migrations/0001_platform.up.sql — forbid_mutation (추가 전용 표)
--   - db/migrations/0002_auth.up.sql — 앞선 마이그레이션 (사용자·세션)
--   - db/queries/masterdata.sql — 이 표를 읽는 sqlc 쿼리
--   - db/masterdata_test.go — 제약·트리거 시험
--   - internal/masterdata/load.go — 라우팅을 읽는 쪽
--   - internal/seed/apply.go — 이 표에 넣는 쪽
--   - docs/ai-tasks/01-아키텍처.md — 4장 ERD (기준정보)
--   - docs/ai-tasks/00-공통규칙.md — 3장 장비 상태(E10) 목록
--   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
--   - 요구사항: FR-MD-01, FR-MD-02, FR-MD-05 / TC-MD-001, TC-MD-002, TC-MD-005

-- ── 개정 공통 ────────────────────────────────────────────────────────────────
-- 승인된 기준정보는 바꿀 수 없다. 공정 조건이 소리 없이 바뀌면 지난 LOT 이 어떤 조건으로
-- 돌았는지 영원히 알 수 없고, 그러면 이 시스템이 증명하려는 것이 전부 무의미해진다.
-- 바꾸려면 새 개정을 만들고 옛 개정을 RETIRED 로 내린다.
CREATE FUNCTION forbid_approved_revision_change() RETURNS trigger
    LANGUAGE plpgsql AS $$
DECLARE
    before_status text;
BEGIN
    IF TG_OP = 'DELETE' THEN
        IF OLD.status <> 'DRAFT' THEN
            RAISE EXCEPTION '% id=% 는 % 상태라 삭제할 수 없다', TG_TABLE_NAME, OLD.id, OLD.status
                USING ERRCODE = 'restrict_violation';
        END IF;
        RETURN OLD;
    END IF;

    IF OLD.status = 'DRAFT' THEN
        RETURN NEW; -- 아직 승인 전이면 자유롭게 고친다
    END IF;

    -- APPROVED → RETIRED 한 가지만 열어 둔다. 다른 칸이 함께 바뀌면 거절한다.
    IF OLD.status = 'APPROVED' AND NEW.status = 'RETIRED' THEN
        before_status := NEW.status;
        NEW.status := OLD.status;
        IF to_jsonb(NEW) = to_jsonb(OLD) THEN
            NEW.status := before_status;
            RETURN NEW;
        END IF;
        NEW.status := before_status;
    END IF;

    RAISE EXCEPTION '% id=% 는 % 상태라 바꿀 수 없다 (APPROVED → RETIRED 만 허용)',
        TG_TABLE_NAME, OLD.id, OLD.status
        USING ERRCODE = 'restrict_violation';
END;
$$;

COMMENT ON FUNCTION forbid_approved_revision_change() IS
    '승인 개정은 RETIRED 로만 내릴 수 있고, 폐기 개정은 더 바꿀 수 없다 (TC-MD-001)';

CREATE TABLE product_revision (
    id            bigserial PRIMARY KEY,
    product_code  text NOT NULL,
    rev           int NOT NULL CHECK (rev > 0),
    status        text NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT', 'APPROVED', 'RETIRED')),
    created_by    text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    approved_by   text,
    approved_at   timestamptz,
    UNIQUE (product_code, rev)
);

COMMENT ON TABLE product_revision IS '제품 개정. 라우팅은 제품 개정에 매달린다.';
COMMENT ON COLUMN product_revision.status IS 'DRAFT 만 고칠 수 있다. 승인 뒤에는 RETIRED 로만 내려간다.';

CREATE UNIQUE INDEX product_revision_active_idx
    ON product_revision (product_code) WHERE status = 'APPROVED';

COMMENT ON INDEX product_revision_active_idx IS '제품당 승인 개정은 하나다';

CREATE TRIGGER product_revision_immutable
    BEFORE UPDATE OR DELETE ON product_revision
    FOR EACH ROW EXECUTE FUNCTION forbid_approved_revision_change();

CREATE TABLE recipe_revision (
    id            bigserial PRIMARY KEY,
    process_code  text NOT NULL,
    code          text NOT NULL,
    rev           int NOT NULL CHECK (rev > 0),
    status        text NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT', 'APPROVED', 'RETIRED')),
    params        jsonb NOT NULL DEFAULT '{}',
    created_by    text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    approved_by   text,
    approved_at   timestamptz,
    UNIQUE (code, rev)
);

COMMENT ON TABLE recipe_revision IS '공정 레시피 개정. params 에 자재 소요량 같은 공정 수치를 담는다.';
COMMENT ON COLUMN recipe_revision.params IS '공정 수치 (예: material_ml). 승인 뒤 변경 불가.';

-- 공정당 승인 레시피는 하나여야 한다. 둘이면 Track-in 이 어느 레시피로 돌아야 하는지
-- 코드가 임의로 고르게 되고, 그 선택은 기록에 남지 않는다 (TC-MD-002).
CREATE UNIQUE INDEX recipe_revision_active_idx
    ON recipe_revision (process_code) WHERE status = 'APPROVED';

COMMENT ON INDEX recipe_revision_active_idx IS '공정당 승인 레시피는 하나다 (TC-MD-002)';

CREATE TRIGGER recipe_revision_immutable
    BEFORE UPDATE OR DELETE ON recipe_revision
    FOR EACH ROW EXECUTE FUNCTION forbid_approved_revision_change();

CREATE TABLE route_revision (
    id             bigserial PRIMARY KEY,
    product_rev_id bigint NOT NULL REFERENCES product_revision (id) ON DELETE CASCADE,
    code           text NOT NULL,
    rev            int NOT NULL CHECK (rev > 0),
    status         text NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT', 'APPROVED', 'RETIRED')),
    rework_limit   int NOT NULL CHECK (rework_limit >= 0),
    created_by     text NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    approved_by    text,
    approved_at    timestamptz,
    UNIQUE (code, rev)
);

COMMENT ON TABLE route_revision IS '라우팅 개정. LOT 은 투입 때 이 id 를 고정해 끝까지 같은 개정으로 돈다.';
COMMENT ON COLUMN route_revision.rework_limit IS '같은 단계 재작업 허용 횟수. 넘으면 보류로 간다.';

CREATE UNIQUE INDEX route_revision_active_idx
    ON route_revision (code) WHERE status = 'APPROVED';

COMMENT ON INDEX route_revision_active_idx IS '라우팅 코드당 승인 개정은 하나다';

CREATE TRIGGER route_revision_immutable
    BEFORE UPDATE OR DELETE ON route_revision
    FOR EACH ROW EXECUTE FUNCTION forbid_approved_revision_change();

-- ── 라우팅 내용 ─────────────────────────────────────────────────────────────
CREATE TABLE route_step (
    id                  bigserial PRIMARY KEY,
    route_rev_id        bigint NOT NULL REFERENCES route_revision (id) ON DELETE CASCADE,
    step_code           text NOT NULL,
    seq                 int NOT NULL CHECK (seq > 0),
    process_code        text NOT NULL,
    name                text NOT NULL,
    rework_only         boolean NOT NULL DEFAULT false,
    completion_evidence text NOT NULL CHECK (completion_evidence IN ('SIMULATOR', 'OPERATOR')),
    recipe_rev_id       bigint REFERENCES recipe_revision (id),
    needs_material      boolean NOT NULL DEFAULT false,
    UNIQUE (route_rev_id, step_code),
    UNIQUE (route_rev_id, seq),
    -- 이동 규칙이 다른 개정의 단계를 가리키지 못하게 하는 복합 외래 키의 대상이다.
    UNIQUE (route_rev_id, id)
);

COMMENT ON TABLE route_step IS '라우팅의 공정 단계 하나.';
COMMENT ON COLUMN route_step.step_code IS 'S10~S70, R45 처럼 사람이 읽는 코드. 개정 안에서 유일하다.';
COMMENT ON COLUMN route_step.rework_only IS 'true 면 정상 흐름에 끼지 않고 재작업으로만 들어온다 (R45).';
COMMENT ON COLUMN route_step.completion_evidence IS 'SIMULATOR 면 가상 장비 보고로, OPERATOR 면 작업자 확인으로 완료한다.';
COMMENT ON COLUMN route_step.needs_material IS 'true 면 Track-out 때 자재를 차감한다 (W08-01).';

CREATE INDEX route_step_route_idx ON route_step (route_rev_id, seq);

CREATE TABLE route_transition (
    id           bigserial PRIMARY KEY,
    route_rev_id bigint NOT NULL REFERENCES route_revision (id) ON DELETE CASCADE,
    from_step_id bigint NOT NULL,
    judgement    text NOT NULL CHECK (judgement IN ('PASS', 'FAIL')),
    condition    text NOT NULL DEFAULT 'ALWAYS'
        CHECK (condition IN ('ALWAYS', 'REWORK_LT_LIMIT', 'REWORK_AT_LIMIT')),
    kind         text NOT NULL CHECK (kind IN ('NORMAL', 'REWORK', 'HOLD', 'END')),
    to_step_id   bigint,
    hold_reason  text,
    UNIQUE (from_step_id, judgement, condition),
    -- 가리키는 단계는 반드시 같은 개정의 단계여야 한다.
    FOREIGN KEY (route_rev_id, from_step_id) REFERENCES route_step (route_rev_id, id) ON DELETE CASCADE,
    FOREIGN KEY (route_rev_id, to_step_id) REFERENCES route_step (route_rev_id, id) ON DELETE CASCADE,
    -- kind 와 대상의 짝이 어긋나면 라우팅 해석이 런타임에 터진다 — 넣는 순간 막는다.
    CONSTRAINT route_transition_target_shape CHECK (
        (kind IN ('NORMAL', 'REWORK') AND to_step_id IS NOT NULL AND hold_reason IS NULL)
            OR (kind = 'HOLD' AND to_step_id IS NULL AND hold_reason IS NOT NULL)
            OR (kind = 'END' AND to_step_id IS NULL AND hold_reason IS NULL)
        )
);

COMMENT ON TABLE route_transition IS '단계의 판정 결과가 어디로 가는지. 라우팅 해석의 유일한 근거다.';
COMMENT ON COLUMN route_transition.condition IS
    'ALWAYS | REWORK_LT_LIMIT(재작업 한도 미만) | REWORK_AT_LIMIT(한도 도달). 같은 판정에 섞어 쓰지 않는다.';
COMMENT ON COLUMN route_transition.kind IS 'NORMAL 다음 단계 | REWORK 재작업 | HOLD 보류 | END 완료';
COMMENT ON COLUMN route_transition.hold_reason IS '보류 사유 코드 (THK_OOS, REWORK_LIMIT, DEFECT …)';

CREATE INDEX route_transition_route_idx ON route_transition (route_rev_id);

CREATE TABLE spec_limit (
    step_id bigint NOT NULL REFERENCES route_step (id) ON DELETE CASCADE,
    item    text NOT NULL,
    lsl     numeric NOT NULL,
    usl     numeric NOT NULL,
    unit    text NOT NULL,
    PRIMARY KEY (step_id, item),
    CONSTRAINT spec_limit_range CHECK (lsl <= usl)
);

COMMENT ON TABLE spec_limit IS '계측 항목의 합격 범위. 판정은 LSL ≤ 값 ≤ USL (경계는 합격).';

CREATE TABLE sampling_plan (
    step_id bigint PRIMARY KEY REFERENCES route_step (id) ON DELETE CASCADE,
    slots   int[] NOT NULL,
    -- 슬롯 번호는 1부터다. 빈 배열은 전수를 뜻하므로 통과한다 (ALL 은 빈 배열에 true).
    CONSTRAINT sampling_plan_slots_positive CHECK (0 < ALL (slots))
);

COMMENT ON TABLE sampling_plan IS
    '계측할 슬롯. 행이 없으면 계측 단계가 아니고, 빈 배열이면 전수다 — 둘을 구별해야 S70 검사를 표현할 수 있다.';
COMMENT ON COLUMN sampling_plan.slots IS '슬롯 번호 (1부터). 빈 배열 = 전수.';

CREATE TABLE q_time_rule (
    id            bigserial PRIMARY KEY,
    route_rev_id  bigint NOT NULL REFERENCES route_revision (id) ON DELETE CASCADE,
    from_step_id  bigint NOT NULL,
    to_step_id    bigint NOT NULL,
    limit_minutes int NOT NULL CHECK (limit_minutes > 0),
    warn_ratio    numeric NOT NULL CHECK (warn_ratio > 0 AND warn_ratio < 1),
    reclean_limit int NOT NULL DEFAULT 0 CHECK (reclean_limit >= 0),
    UNIQUE (route_rev_id, from_step_id, to_step_id),
    FOREIGN KEY (route_rev_id, from_step_id) REFERENCES route_step (route_rev_id, id) ON DELETE CASCADE,
    FOREIGN KEY (route_rev_id, to_step_id) REFERENCES route_step (route_rev_id, id) ON DELETE CASCADE
);

COMMENT ON TABLE q_time_rule IS '두 단계 사이에 허용되는 대기 시간. 넘기면 진행을 막는다 (W07-01).';
COMMENT ON COLUMN q_time_rule.warn_ratio IS '한도의 몇 할에서 경고할지 (0.8 = 80%).';
COMMENT ON COLUMN q_time_rule.reclean_limit IS '초과 뒤 재세정으로 되살릴 수 있는 횟수.';

-- ── 승인 라우팅의 자식 행 잠금 ───────────────────────────────────────────────
-- 라우팅 본체만 막고 단계·이동을 열어 두면 '승인' 표시만 남고 내용은 바뀌는 최악의 상태가 된다.
-- 부모가 이미 사라졌다면(개정 삭제에 딸려 지워지는 중) 막을 것이 없으므로 통과시킨다.
CREATE FUNCTION forbid_approved_route_child() RETURNS trigger
    LANGUAGE plpgsql AS $$
DECLARE
    target_route_rev_id bigint;
    route_status        text;
BEGIN
    IF TG_OP = 'DELETE' THEN
        target_route_rev_id := OLD.route_rev_id;
    ELSE
        target_route_rev_id := NEW.route_rev_id;
    END IF;

    SELECT status INTO route_status FROM route_revision WHERE id = target_route_rev_id;

    IF route_status IS NOT NULL AND route_status <> 'DRAFT' THEN
        RAISE EXCEPTION '라우팅 개정 %(%) 은 승인됐으므로 %(%) 을 바꿀 수 없다',
            target_route_rev_id, route_status, TG_TABLE_NAME, TG_OP
            USING ERRCODE = 'restrict_violation';
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END;
$$;

COMMENT ON FUNCTION forbid_approved_route_child() IS
    '승인된 라우팅의 단계·이동·Q-time 을 바꾸지 못하게 한다 (route_rev_id 를 가진 표)';

CREATE FUNCTION forbid_approved_step_child() RETURNS trigger
    LANGUAGE plpgsql AS $$
DECLARE
    target_step_id bigint;
    route_status   text;
BEGIN
    IF TG_OP = 'DELETE' THEN
        target_step_id := OLD.step_id;
    ELSE
        target_step_id := NEW.step_id;
    END IF;

    SELECT rr.status
    INTO route_status
    FROM route_step rs
             JOIN route_revision rr ON rr.id = rs.route_rev_id
    WHERE rs.id = target_step_id;

    IF route_status IS NOT NULL AND route_status <> 'DRAFT' THEN
        RAISE EXCEPTION '단계 % 의 라우팅은 승인됐으므로 %(%) 을 바꿀 수 없다',
            target_step_id, TG_TABLE_NAME, TG_OP
            USING ERRCODE = 'restrict_violation';
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END;
$$;

COMMENT ON FUNCTION forbid_approved_step_child() IS
    '승인된 라우팅 단계의 규격·샘플 계획을 바꾸지 못하게 한다 (step_id 를 가진 표)';

CREATE TRIGGER route_step_immutable
    BEFORE INSERT OR UPDATE OR DELETE ON route_step
    FOR EACH ROW EXECUTE FUNCTION forbid_approved_route_child();

CREATE TRIGGER route_transition_immutable
    BEFORE INSERT OR UPDATE OR DELETE ON route_transition
    FOR EACH ROW EXECUTE FUNCTION forbid_approved_route_child();

CREATE TRIGGER q_time_rule_immutable
    BEFORE INSERT OR UPDATE OR DELETE ON q_time_rule
    FOR EACH ROW EXECUTE FUNCTION forbid_approved_route_child();

CREATE TRIGGER spec_limit_immutable
    BEFORE INSERT OR UPDATE OR DELETE ON spec_limit
    FOR EACH ROW EXECUTE FUNCTION forbid_approved_step_child();

CREATE TRIGGER sampling_plan_immutable
    BEFORE INSERT OR UPDATE OR DELETE ON sampling_plan
    FOR EACH ROW EXECUTE FUNCTION forbid_approved_step_child();

-- ── 장비 ────────────────────────────────────────────────────────────────────
CREATE TABLE equipment (
    id      text PRIMARY KEY,
    name    text NOT NULL,
    state   text NOT NULL DEFAULT 'STANDBY' CHECK (state IN (
        'STANDBY', 'PRODUCTIVE', 'ENGINEERING', 'SCHEDULED_DOWN', 'UNSCHEDULED_DOWN', 'NON_SCHEDULED'
        )),
    version int NOT NULL DEFAULT 1 CHECK (version > 0)
);

COMMENT ON TABLE equipment IS '공정 장비. 기준정보지만 상태는 Track-in/out 이 바꾼다 (승인 개정이 아니다).';
COMMENT ON COLUMN equipment.state IS 'SEMI E10 6개 상태 (00-공통규칙 3장). Track-in 은 STANDBY 에서만 된다.';
COMMENT ON COLUMN equipment.version IS '낙관적 잠금 버전. 상태를 바꿀 때마다 올리고, 예상과 다르면 409 로 거절한다.';

CREATE TABLE equipment_capability (
    equipment_id text NOT NULL REFERENCES equipment (id) ON DELETE CASCADE,
    process_code text NOT NULL,
    PRIMARY KEY (equipment_id, process_code)
);

COMMENT ON TABLE equipment_capability IS
    '장비가 돌릴 수 있는 공정. 라우팅 개정과 무관하게 공정 코드로만 본다 — 개정이 올라도 자격은 그대로다.';

CREATE INDEX equipment_capability_process_idx ON equipment_capability (process_code);
