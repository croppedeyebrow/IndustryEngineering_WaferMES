// 파일: internal/platform/db/main_test.go
// 목적: 이 패키지의 통합 시험이 끝나면 시험용 PostgreSQL 컨테이너를 종료한다.
// 기능: TestMain — testkit.Main 으로 m.Run 을 감싼다
// 연관:
//   - internal/platform/testkit/main.go — Main 헬퍼
//   - internal/platform/testkit/db.go — NewDB·NewEmptyDB·Shutdown
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package db_test

import (
	"os"
	"testing"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/testkit"
)

// TestMain 은 시험 전체를 감싸 컨테이너를 정리한다 (testkit.Main 문서 주석 참고).
func TestMain(m *testing.M) {
	os.Exit(testkit.Main(m))
}
