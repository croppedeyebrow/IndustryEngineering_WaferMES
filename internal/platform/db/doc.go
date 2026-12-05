// 파일: internal/platform/db/doc.go
// 목적: internal/platform/db 패키지 설명을 한 곳에 둔다 (00-공통규칙 6장).
// 기능: package db 문서 주석
// 연관:
//   - internal/platform/db/db.go — 연결 풀
//   - internal/platform/db/tx.go — 트랜잭션 경계
//   - internal/platform/db/errors.go — PostgreSQL 오류 매핑
//   - docs/ai-tasks/00-공통규칙.md — 3장 계층·잠금 순서 규칙
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

// Package db 는 PostgreSQL 연결 풀과 트랜잭션 경계, 오류 매핑을 맡는다.
// 트랜잭션은 이 패키지의 InTx 로만 연다 — 서비스 계층에서 부르고,
// HTTP 핸들러나 저장소 함수에서는 열지 않는다 (CLAUDE.md 절대 규칙).
// 스키마와 embed 마이그레이션은 저장소 루트의 db 패키지가 맡는다.
package db
