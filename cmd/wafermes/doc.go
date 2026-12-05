// 파일: cmd/wafermes/doc.go
// 목적: cmd/wafermes 패키지 설명을 한 곳에 둔다 (00-공통규칙 6장: 패키지 설명은 doc.go 하나에만).
// 기능: package main 문서 주석
// 연관:
//   - cmd/wafermes/main.go — 실제 진입점과 하위 명령 분기
//   - cmd/wafermes/serve.go — serve 하위 명령
//   - cmd/wafermes/migrate.go — migrate 하위 명령
//   - docs/ai-tasks/00-공통규칙.md — 6장 주석 규칙 (패키지 설명 위치)
//   - .golangci.yml — revive package-comments 규칙이 이 주석을 요구한다
//   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
//   - 요구사항: 없음 (기반 코드)

// Package main 은 WaferMES 백엔드의 실행 파일이다.
// 하위 명령(serve·migrate·seed·verify·help)으로 기능을 나누고, 분기는 main.go 의 run 이 한다.
package main
