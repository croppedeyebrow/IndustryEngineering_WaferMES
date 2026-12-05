-- 파일: db/migrations/0001_platform.down.sql
-- 목적: 0001_platform 을 되돌려 빈 스키마로 만든다 (up → down → up 이 돌아야 한다).
-- 기능: event_outbox·audit_entry 테이블과 forbid_mutation() 함수 삭제
-- 연관:
--   - db/migrations/0001_platform.up.sql — 되돌리는 대상
--   - db/migrations.go — 이 파일을 embed 해서 적용한다
--   - db/migrations_test.go — up → down → up 시험
--   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
--   - 요구사항: 없음 (기반 코드)

DROP TABLE IF EXISTS event_outbox;
DROP TRIGGER IF EXISTS audit_entry_append_only ON audit_entry;
DROP TABLE IF EXISTS audit_entry;
DROP FUNCTION IF EXISTS forbid_mutation();
