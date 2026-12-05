// 파일: internal/platform/sse/doc.go
// 목적: sse 패키지 설명을 한 곳에 둔다 (00-공통규칙 6장).
// 기능: package sse 문서 주석
// 연관:
//   - internal/platform/sse/hub.go — 클라이언트 등록·전달·하트비트
//   - internal/platform/sse/handler.go — GET /api/v1/events 핸들러
//   - docs/ai-tasks/01-아키텍처.md — 4장 SSE 규약·이벤트 목록
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

// Package sse 는 서버가 브라우저로 한 방향 알림을 흘려보내는 통로다.
// 이벤트 본문은 작게 — 무엇이 바뀌었는지만 알리고, 화면은 REST 로 다시 읽는다.
// 느린 클라이언트 하나가 서버를 붙잡지 못하게, 버퍼가 찬 연결은 끊는다.
package sse
