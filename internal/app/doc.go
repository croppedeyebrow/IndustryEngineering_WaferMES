// 파일: internal/app/doc.go
// 목적: app 패키지 설명을 한 곳에 둔다 (00-공통규칙 6장).
// 기능: package app 문서 주석
// 연관:
//   - internal/app/app.go — App 조립과 미들웨어 사슬
//   - internal/app/router.go — 라우트 등록
//   - internal/app/system_handlers.go — 상태 API
//   - docs/ai-tasks/01-아키텍처.md — 2장 계층 구조
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

// Package app 은 HTTP 경계를 조립한다 — 미들웨어 사슬, 라우트 등록, 핸들러.
// 핸들러는 요청을 읽고 서비스를 부르고 응답을 쓴다. 업무 판단과 트랜잭션은 서비스 계층의 일이다
// (CLAUDE.md 절대 규칙: 트랜잭션은 서비스 계층에서 db.InTx 로만).
package app
