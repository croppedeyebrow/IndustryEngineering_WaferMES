// 파일: internal/platform/apperr/doc.go
// 목적: apperr 패키지 설명을 한 곳에 둔다 (00-공통규칙 6장: 패키지 설명은 doc.go 하나에만).
// 기능: package apperr 문서 주석
// 연관:
//   - internal/platform/apperr/apperr.go — 실제 타입과 생성 함수
//   - docs/ai-tasks/00-공통규칙.md — 3장 오류 규약, 사유 코드 표
//   - .golangci.yml — revive package-comments 규칙이 이 주석을 요구한다
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

// Package apperr 은 업무 오류를 HTTP 응답으로 바꿀 수 있는 형태로 담는다.
// 업무 조건 위반은 422 + 사유 코드 배열, 버전 불일치는 409, 잠금 대기 초과는 503 으로 나간다.
// 실제 응답 작성은 internal/platform/httpx 의 WriteProblem 이 한다.
package apperr
