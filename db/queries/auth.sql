-- 파일: db/queries/auth.sql
-- 목적: 로그인·세션·서비스 토큰 조회에 쓰는 SQL 을 sqlc 입력으로 둔다.
-- 기능:
--   - GetUserForLogin: 비밀번호 검증에 필요한 사용자 한 줄
--   - UpsertUser: 개발용 사용자 등록 (CLI)
--   - CreateSession: 세션 한 줄 추가
--   - GetSession: 세션 + 사용자 정보 (권한 검사에 필요한 전부)
--   - DeleteSession: 로그아웃
--   - DeleteExpiredSessions: 만료 세션 청소
--   - GetServiceToken: Bearer 토큰 조회
--   - UpsertServiceToken: 서비스 토큰 등록 (CLI)
--   - ListUserIDs, ListServiceTokenIDs: 시드가 이미 있는 아이디를 한 번에 본다
-- 연관:
--   - db/migrations/0002_auth.up.sql — 이 쿼리가 쓰는 표
--   - internal/platform/auth/session.go — Login·Logout·ResolveSession 에서 호출
--   - internal/platform/auth/middleware.go — 서비스 토큰 조회에서 호출
--   - cmd/wafermes/user.go — UpsertUser·UpsertServiceToken 호출
--   - internal/seed/apply.go — ListUserIDs·ListServiceTokenIDs·UpsertUser·UpsertServiceToken 호출
--   - internal/platform/db/gen/auth.sql.go — 생성된 코드 (task gen)
--   - sqlc.yaml — 생성 설정
--   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
--   - 요구사항: FR-SEC-02

-- 용도: 로그인에서 비밀번호를 검증할 사용자를 읽는다. 없는 사용자와 틀린 비밀번호는 같은 응답으로 돌려준다.
-- name: GetUserForLogin :one
SELECT id, display_name, password_hash, roles, active
FROM users
WHERE id = $1;

-- 용도: 개발용 사용자를 넣거나 비밀번호·역할을 덮어쓴다 (CLI 전용).
-- name: UpsertUser :exec
INSERT INTO users (id, display_name, password_hash, roles, active)
VALUES ($1, $2, $3, sqlc.arg(roles)::text[], true)
ON CONFLICT (id) DO UPDATE
SET display_name  = excluded.display_name,
    password_hash = excluded.password_hash,
    roles         = excluded.roles,
    active        = true;

-- 용도: 로그인 성공 뒤 세션을 만든다. 만료 시각은 응용 코드가 clock.Clock 으로 계산해 넘긴다.
-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, expires_at)
VALUES ($1, $2, $3);

-- 용도: 쿠키 토큰 해시로 세션과 사용자를 한 번에 읽는다 (권한 검사에 필요한 전부).
-- name: GetSession :one
SELECT s.token_hash,
       s.expires_at,
       u.id AS user_id,
       u.display_name,
       u.roles,
       u.active
FROM sessions s
         JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1;

-- 용도: 로그아웃. 지운 줄 수로 세션이 있었는지 알 수 있다.
-- name: DeleteSession :execrows
DELETE
FROM sessions
WHERE token_hash = $1;

-- 용도: 만료된 세션 청소. 만료 판단 시각은 응용 코드가 넘긴다.
-- name: DeleteExpiredSessions :execrows
DELETE
FROM sessions
WHERE expires_at < $1;

-- 용도: Bearer 토큰 해시로 서비스 토큰을 읽는다 (/internal/v1/ 전용).
-- name: GetServiceToken :one
SELECT id, roles, active
FROM service_token
WHERE token_hash = $1;

-- 용도: 개발용 서비스 토큰을 넣거나 덮어쓴다 (CLI 전용).
-- name: UpsertServiceToken :exec
INSERT INTO service_token (id, token_hash, roles, active)
VALUES ($1, $2, sqlc.arg(roles)::text[], true)
ON CONFLICT (id) DO UPDATE
SET token_hash = excluded.token_hash,
    roles      = excluded.roles,
    active     = true;

-- 용도: 시드가 이미 있는 사용자 아이디를 한 번에 읽는다.
-- 시드는 있는 사용자의 비밀번호를 덮어쓰지 않으므로, 넣기 전에 누가 있는지 먼저 알아야 한다.
-- name: ListUserIDs :many
SELECT id
FROM users
ORDER BY id;

-- 용도: 시드가 이미 있는 서비스 토큰 아이디를 한 번에 읽는다.
-- 평문 토큰은 저장되지 않으므로 해시로는 찾을 수 없고, 아이디로만 존재를 확인한다.
-- name: ListServiceTokenIDs :many
SELECT id
FROM service_token
ORDER BY id;
