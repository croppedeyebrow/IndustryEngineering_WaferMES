// 파일: internal/platform/testkit/env.go
// 목적: 시험 도구가 환경변수를 읽는 통로를 한 곳에 둔다.
// 기능:
//   - envOrEmpty: 환경변수를 읽고 공백을 다듬는다 (없으면 빈 문자열)
// 연관:
//   - internal/platform/testkit/doc.go — 패키지 문서 주석
//   - internal/platform/testkit/db.go — WAFERMES_TEST_DB_URL 을 읽는 쪽
//   - .github/workflows/ci.yml — CI 는 이 변수를 설정하지 않고 컨테이너를 띄운다
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package testkit

import (
	"os"
	"strings"
)

// envOrEmpty 는 환경변수 값을 다듬어 돌려준다. 없거나 공백뿐이면 빈 문자열이다.
func envOrEmpty(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}
