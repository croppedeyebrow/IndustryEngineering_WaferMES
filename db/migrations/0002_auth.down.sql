-- 파일: db/migrations/0002_auth.down.sql
-- 목적: 0002_auth.up.sql 이 만든 것을 되돌린다.
-- 기능: service_token·sessions·users 표 삭제
-- 연관:
--   - db/migrations/0002_auth.up.sql — 짝이 되는 적용 스크립트
--   - db/migrations_test.go — up/down/up 이 도는지 보는 시험
--   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
--   - 요구사항: FR-SEC-02

DROP TABLE IF EXISTS service_token;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
