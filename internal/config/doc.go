// 파일: internal/config/doc.go
// 목적: config 패키지 설명을 한 곳에 둔다 (00-공통규칙 6장).
// 기능: package config 문서 주석
// 연관:
//   - internal/config/config.go — Config·Load·LoadFrom
//   - .env.example — 같은 기본값을 사람이 보는 문서
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

// Package config 는 환경변수에서 설정을 읽는다.
// 모든 항목에 기본값이 있어 .env 가 없어도(CI) 뜨고, 작업 디렉터리에 .env 가 있으면
// 환경변수가 없는 항목만 그 값으로 채운다. 외부 의존성 없이 표준 라이브러리로 읽는다.
package config
