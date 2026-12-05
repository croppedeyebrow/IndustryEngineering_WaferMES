-- 파일: db/queries/platform.sql
-- 목적: 기반 테이블(감사 기록·이벤트 outbox)과 상태 확인에 쓰는 SQL 을 손으로 쓴다 (ORM·쿼리 빌더 없음).
-- 기능: Ping (상태 API 가 쓰는 DB 왕복 확인 쿼리)
-- 연관:
--   - db/migrations/0001_platform.up.sql — 이 쿼리가 보는 스키마
--   - sqlc.yaml — 이 파일에서 internal/platform/db/gen 을 생성한다
--   - internal/platform/db/db.go — 생성된 Ping 을 상태 API 가 쓰도록 감싼다
--   - internal/app/system_handlers.go — 상태 API 가 Ping 결과로 db 상태를 정한다
--   - (예정 W02-02) internal/platform/bus/publish.go — outbox INSERT 쿼리가 여기 추가된다
--   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
--   - 요구사항: 없음 (기반 코드)

-- 용도: 상태 API 가 왕복 한 번으로 DB 가 질의에 답하는지 확인 (연결만 보는 것이 아니라 실제 질의)
-- name: Ping :one
SELECT 1::int AS ok;
