// 파일: internal/platform/testkit/main.go
// 목적: 통합 시험 패키지가 TestMain 한 줄로 시험용 컨테이너를 확실히 정리하게 한다.
// 기능:
//   - Main: m.Run 을 감싸고 끝에 Shutdown 을 부른다
// 연관:
//   - internal/platform/testkit/doc.go — 패키지 문서 주석
//   - internal/platform/testkit/db.go — Shutdown 구현과 Ryuk 를 끄는 이유
//   - db/main_test.go — 이 헬퍼를 쓰는 TestMain
//   - internal/platform/db/main_test.go — 이 헬퍼를 쓰는 TestMain
//   - internal/app/main_test.go — 이 헬퍼를 쓰는 TestMain
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package testkit

import "testing"

// Main 은 통합 시험 패키지의 TestMain 에서 쓴다.
//
//	func TestMain(m *testing.M) { os.Exit(testkit.Main(m)) }
//
// 호출: NewDB·NewEmptyDB 를 쓰는 모든 패키지. 시험이 전부 끝난 뒤 컨테이너를 종료하므로,
// 패키지당 컨테이너 하나를 공유하면서도 Docker 에 찌꺼기가 남지 않는다.
// 윈도우에서는 Ryuk(testcontainers 정리 컨테이너)을 쓸 수 없어 이것이 유일한 정리 경로다.
func Main(m *testing.M) int {
	code := m.Run()
	Shutdown()
	return code
}
