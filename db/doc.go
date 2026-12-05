// 파일: db/doc.go
// 목적: db 패키지 설명을 한 곳에 둔다 (00-공통규칙 6장).
// 기능: package db 문서 주석
// 연관:
//   - db/migrations.go — embed 와 적용 함수
//   - docs/ai-tasks/01-아키텍처.md — 6장 파일 구조 (db/ 는 스키마와 손으로 쓴 SQL)
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

// Package db 는 마이그레이션 SQL 을 실행 파일에 넣고(embed) 적용·되돌리기를 제공한다.
// 스키마 파일 자체는 db/migrations/, sqlc 입력은 db/queries/ 에 있다.
// 연결 풀과 트랜잭션은 이 패키지가 아니라 internal/platform/db 가 맡는다.
package db
