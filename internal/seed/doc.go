// 파일: internal/seed/doc.go
// 목적: seed 패키지 설명을 한 곳에 둔다 (00-공통규칙 6장).
// 기능: package seed 문서 주석
// 연관:
//   - internal/seed/model.go — YAML 구조체
//   - internal/seed/apply.go — 한 트랜잭션으로 넣는 적용기
//   - seed/master.yaml — 자료
//   - seed/embed.go — master.yaml 을 embed 로 안고 있는 쪽
//   - internal/masterdata/validate.go — 넣은 뒤 검사 (Issue 가 있으면 전체 롤백)
//   - internal/masterdata/load.go — 트랜잭션 안에서 다시 읽는 LoadRoute
//   - cmd/wafermes/seed.go — wafermes seed 명령
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-01

// Package seed 는 YAML 에 적힌 기준정보·사용자를 빈 DB 에 한 번에 넣는다.
//
// 두 가지를 지킨다. 첫째, 전부 한 트랜잭션이다 — 절반만 들어간 기준정보는 아무 LOT 도
// 돌릴 수 없으면서 고치기는 더 어렵다. 둘째, 이미 있는 것은 건드리지 않는다 —
// 시드를 다시 돌리는 일은 흔하고, 그때마다 비밀번호가 바뀌면 현장 단말이 로그인에서 막힌다.
package seed
