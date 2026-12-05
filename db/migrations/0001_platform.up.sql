-- 파일: db/migrations/0001_platform.up.sql
-- 목적: 모든 업무 테이블이 기대는 기반 두 테이블(감사 기록·이벤트 outbox)과 추가 전용 트리거 함수를 만든다.
-- 기능: forbid_mutation() 함수, audit_entry 테이블·추가 전용 트리거, event_outbox 테이블·미발행 부분 인덱스
-- 연관:
--   - db/migrations/0001_platform.down.sql — 되돌리기
--   - db/migrations.go — 이 파일을 embed 해서 적용한다
--   - db/queries/platform.sql — 같은 스키마를 보는 sqlc 쿼리
--   - db/migrations_test.go — up → down → up, 추가 전용 시험
--   - internal/platform/db/tx_test.go — event_outbox 로 InTx 동작을 확인
--   - (예정 W02-02) internal/platform/bus/publish.go — event_outbox 에 쓰고 pg_notify 를 함께 보낸다
--   - (예정 W02-02) internal/platform/audit/audit.go — audit_entry 에 쓴다
--   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
--   - 요구사항: 없음 (기반 코드)

-- forbid_mutation 은 추가 전용 테이블의 UPDATE·DELETE 를 막는다.
-- 뒤 작업에서 lot_history, quality_decision 에도 같은 함수를 붙인다 (CLAUDE.md 절대 규칙).
CREATE FUNCTION forbid_mutation() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION '%(은)는 추가 전용 테이블입니다. %(은)는 허용되지 않습니다', TG_TABLE_NAME, TG_OP
        USING ERRCODE = 'restrict_violation';
END;
$$;
COMMENT ON FUNCTION forbid_mutation() IS '추가 전용 테이블의 UPDATE·DELETE 를 거부하는 공용 트리거 함수. 23001 restrict_violation 을 올린다.';

CREATE TABLE audit_entry (
    id          bigserial   PRIMARY KEY,
    at          timestamptz NOT NULL DEFAULT now(),
    actor       text        NOT NULL,
    request_id  text        NOT NULL,
    action      text        NOT NULL,
    entity_type text        NOT NULL,
    entity_id   text        NOT NULL,
    before      jsonb,
    after       jsonb
);
COMMENT ON TABLE audit_entry IS '쓰기 API 한 번이 무엇을 바꿨는지 남기는 감사 기록. 추가 전용 — 수정·삭제는 트리거가 막는다.';
COMMENT ON COLUMN audit_entry.at IS '기록 시각. 서비스는 clock.Clock 에서 읽은 값을 넘기고, 기본값은 빠뜨렸을 때의 안전망이다.';
COMMENT ON COLUMN audit_entry.actor IS '행위자 — 사용자 id 또는 서비스 토큰 id.';
COMMENT ON COLUMN audit_entry.request_id IS 'HTTP 요청 ID. 같은 요청이 만든 기록을 묶어 본다.';
COMMENT ON COLUMN audit_entry.before IS '바꾸기 전 상태 스냅샷. 생성이면 NULL.';
COMMENT ON COLUMN audit_entry.after IS '바꾼 뒤 상태 스냅샷. 삭제면 NULL.';

CREATE INDEX audit_entry_entity_idx ON audit_entry (entity_type, entity_id, at DESC);

CREATE TRIGGER audit_entry_append_only
    BEFORE UPDATE OR DELETE ON audit_entry
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

CREATE TABLE event_outbox (
    id           bigserial   PRIMARY KEY,
    event_type   text        NOT NULL,
    aggregate_id text        NOT NULL,
    payload      jsonb       NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz
);
COMMENT ON TABLE event_outbox IS '상태 변경 알림의 원장. 업무 트랜잭션 안에서 INSERT 하고 같은 트랜잭션에서 pg_notify 를 보낸다 — 롤백되면 알림도 나가지 않는다.';
COMMENT ON COLUMN event_outbox.event_type IS 'bus.Event.Type — lot.changed, equipment.changed 등 (01-아키텍처 4장 이벤트 목록).';
COMMENT ON COLUMN event_outbox.aggregate_id IS '바뀐 대상 id (LOT id, 장비 id 등).';
COMMENT ON COLUMN event_outbox.payload IS 'SSE 로 내보낼 작은 본문. 무엇이 바뀌었는지만 담고 화면은 REST 로 다시 읽는다.';
COMMENT ON COLUMN event_outbox.published_at IS '재발행(outbox 폴링)을 붙이는 V1 용 자리. MVP 에서는 항상 NULL 이다.';

CREATE INDEX event_outbox_unpublished_idx ON event_outbox (id) WHERE published_at IS NULL;
