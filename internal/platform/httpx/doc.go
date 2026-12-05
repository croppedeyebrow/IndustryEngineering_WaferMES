// 파일: internal/platform/httpx/doc.go
// 목적: httpx 패키지 설명을 한 곳에 둔다 (00-공통규칙 6장).
// 기능: package httpx 문서 주석
// 연관:
//   - internal/platform/httpx/middleware.go — 요청 ID·패닉 복구·로그
//   - internal/platform/httpx/response.go — JSON·problem+json 응답
//   - internal/platform/httpx/decode.go — 요청 본문 읽기
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

// Package httpx 는 HTTP 입출력의 공통 부분만 담는다 — 요청 ID, 패닉 복구, 접근 로그,
// JSON 과 RFC 9457 problem+json 응답, 요청 본문 읽기.
// 업무 판단은 이 패키지에 들어오지 않는다. 그것은 서비스 계층의 일이다.
package httpx
