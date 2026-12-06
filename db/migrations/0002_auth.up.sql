-- 파일: db/migrations/0002_auth.up.sql
-- 목적: 로그인에 필요한 사용자·세션·서비스 토큰 표를 만든다.
-- 기능:
--   - users: 사용자, argon2id 비밀번호 해시, 역할 배열, 활성 여부
--   - sessions: 세션 토큰 해시(평문 아님), 사용자, 만료 시각
--   - service_token: 장비·시뮬레이터용 토큰 해시, 역할 배열, 활성 여부
--   - users_roles_valid / service_token_roles_valid: 역할 이름을 DB 에서도 제한하는 검사 제약
-- 연관:
--   - db/migrations/0002_auth.down.sql — 되돌리기
--   - db/migrations/0001_platform.up.sql — 앞선 마이그레이션 (audit_entry·event_outbox)
--   - internal/seed/apply.go — 시드가 users·service_token 에 넣는다
--   - db/queries/auth.sql — 이 표를 읽고 쓰는 sqlc 쿼리
--   - internal/platform/auth/session.go — 세션을 만들고 지우는 쪽
--   - internal/platform/auth/middleware.go — 세션·서비스 토큰을 조회하는 쪽
--   - cmd/wafermes/user.go — 개발용 사용자를 넣는 쪽
--   - docs/ai-tasks/01-아키텍처.md — 4장 ERD (users·sessions·service_token)
--   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
--   - 요구사항: FR-SEC-02

-- 역할 이름은 00-공통규칙 3장에 고정되어 있다. 응용 코드에만 두면 오타가 그대로 DB 에 남아
-- 권한 검사가 조용히 빗나가므로, DB 에서도 같은 목록으로 막는다.
-- 도메인 타입 대신 검사 제약을 쓴다 — 도메인 배열은 sqlc 가 []string 으로 매핑하지 못한다.
CREATE TABLE users (
    id            text PRIMARY KEY,
    display_name  text NOT NULL,
    password_hash text NOT NULL,
    roles         text[] NOT NULL,
    active        boolean NOT NULL DEFAULT true,
    CONSTRAINT users_roles_valid CHECK (
        cardinality(roles) > 0
            AND roles <@ ARRAY[
            'OPERATOR',
            'PRODUCTION_MANAGER',
            'QUALITY_APPROVER',
            'MASTERDATA_ADMIN',
            'AUDITOR',
            'EQUIPMENT_SERVICE',
            'OPS'
            ]::text[]
        )
);

COMMENT ON TABLE users IS '시스템을 쓰는 사람. 비밀번호 변경·사용자 관리 화면은 MVP 범위가 아니다 (CLI 로 넣는다).';
COMMENT ON COLUMN users.id IS '로그인 아이디 (예: op01). 감사 기록의 actor 로도 쓴다.';
COMMENT ON COLUMN users.display_name IS '화면에 보여줄 이름';
COMMENT ON COLUMN users.password_hash IS 'argon2id PHC 문자열. 평문·가역 암호는 저장하지 않는다.';
COMMENT ON COLUMN users.roles IS '가진 역할 전부. 라우트는 이 중 하나라도 맞으면 통과한다.';
COMMENT ON COLUMN users.active IS 'false 면 로그인할 수 없다 (이미 있는 세션도 거절된다).';

CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY,
    user_id    text NOT NULL REFERENCES users (id),
    expires_at timestamptz NOT NULL
);

COMMENT ON TABLE sessions IS '로그인 세션. 쿠키에는 평문 토큰, 여기에는 그 sha256 만 둔다 — DB 가 새도 쿠키를 만들 수 없게 하려고.';
COMMENT ON COLUMN sessions.token_hash IS '쿠키 토큰의 sha256 (32바이트)';
COMMENT ON COLUMN sessions.expires_at IS '만료 시각. 판단은 응용 코드가 clock.Clock 으로 하고, SQL now() 로 하지 않는다.';

CREATE INDEX sessions_user_idx ON sessions (user_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);

CREATE TABLE service_token (
    id         text PRIMARY KEY,
    token_hash bytea NOT NULL UNIQUE,
    roles      text[] NOT NULL,
    active     boolean NOT NULL DEFAULT true,
    CONSTRAINT service_token_roles_valid CHECK (
        cardinality(roles) > 0
            AND roles <@ ARRAY[
            'OPERATOR',
            'PRODUCTION_MANAGER',
            'QUALITY_APPROVER',
            'MASTERDATA_ADMIN',
            'AUDITOR',
            'EQUIPMENT_SERVICE',
            'OPS'
            ]::text[]
        )
);

COMMENT ON TABLE service_token IS '사람이 아닌 호출자(가상 장비·배치)용 토큰. /internal/v1/ 에서만 쓴다.';
COMMENT ON COLUMN service_token.id IS '토큰 이름 (예: sim01). 감사 기록의 actor 로 쓴다.';
COMMENT ON COLUMN service_token.token_hash IS 'Bearer 토큰의 sha256 (32바이트)';
