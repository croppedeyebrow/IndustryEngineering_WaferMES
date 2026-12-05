// 파일: internal/platform/testkit/doc.go
// 목적: testkit 패키지 설명을 한 곳에 둔다 (00-공통규칙 6장).
// 기능: package testkit 문서 주석
// 연관:
//   - internal/platform/testkit/db.go — 시험용 데이터베이스
//   - internal/platform/testkit/race.go — 동시 출발
//   - internal/platform/testkit/invariants.go — 불변식 등록·검사
//   - docs/ai-tasks/00-공통규칙.md — 4장 시험 규칙
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

// Package testkit 은 통합 시험이 실제 PostgreSQL 로 돌 수 있게 돕는다.
// DB 를 목(mock)으로 대체하지 않는다 — 잠금·제약·트리거가 이 프로젝트가 증명하려는 것의 핵심이고,
// 목으로는 그것이 증명되지 않기 때문이다 (CLAUDE.md 절대 규칙).
package testkit
