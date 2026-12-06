-- 파일: db/migrations/0003_masterdata.down.sql
-- 목적: 0003_masterdata.up.sql 이 만든 것을 되돌린다.
-- 기능: 기준정보·장비 표와 불변 트리거 함수 삭제
-- 연관:
--   - db/migrations/0003_masterdata.up.sql — 짝이 되는 적용 스크립트
--   - db/migrations_test.go — up/down/up 이 도는지 보는 시험
--   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
--   - 요구사항: FR-MD-01

DROP TABLE IF EXISTS equipment_capability;
DROP TABLE IF EXISTS equipment;
DROP TABLE IF EXISTS q_time_rule;
DROP TABLE IF EXISTS sampling_plan;
DROP TABLE IF EXISTS spec_limit;
DROP TABLE IF EXISTS route_transition;
DROP TABLE IF EXISTS route_step;
DROP TABLE IF EXISTS route_revision;
DROP TABLE IF EXISTS recipe_revision;
DROP TABLE IF EXISTS product_revision;

DROP FUNCTION IF EXISTS forbid_approved_step_child();
DROP FUNCTION IF EXISTS forbid_approved_route_child();
DROP FUNCTION IF EXISTS forbid_approved_revision_change();
