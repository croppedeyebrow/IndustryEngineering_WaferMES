// 파일: internal/platform/testkit/invariants.go
// 목적: "언제나 참이어야 하는 사실"을 한 곳에 등록해, 모든 통합 시험 끝에 함께 검사한다.
// 기능:
//   - Invariant: 불변식 검사 함수 타입
//   - RegisterInvariant: 불변식 등록 (패키지 init 에서)
//   - AssertInvariants: 등록된 불변식 전부 검사
//   - RegisteredInvariants: 등록된 이름 목록
// 연관:
//   - internal/platform/testkit/doc.go — 패키지 문서 주석
//   - internal/platform/testkit/db.go — 검사 대상 데이터베이스
//   - (예정 W03-01) internal/execution/invariants.go — 불변식 1 (진행 중 LOT 는 현재 단계 1개)
//   - (예정 W03-02) internal/execution/run_invariants.go — 불변식 2 (장비당 활성 run ≤ 1)
//   - (예정 W06-02) internal/quality/invariants.go — 불변식 3 (lot.on_hold = 열린 보류 수 > 0)
//   - (예정 W08-01) internal/material/invariants.go — 불변식 4 (원장 합계 = 잔량)
//   - (예정 W08-03) internal/verify/invariants.go — 불변식 5 (이력 재생 = 현재 상태)
//   - docs/ai-tasks/00-공통규칙.md — 4장 불변식 목록
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package testkit

import (
	"context"
	"sort"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Invariant 는 데이터베이스가 지켜야 하는 사실 하나를 검사한다.
// 깨졌으면 사람이 읽을 수 있는 오류를 돌려준다.
type Invariant func(ctx context.Context, pool *pgxpool.Pool) error

var invariants struct {
	mu     sync.RWMutex
	checks map[string]Invariant
}

// RegisterInvariant 는 불변식을 등록한다.
// 호출: 그 불변식을 만든 패키지의 init 함수. 같은 이름으로 다시 등록하면 덮어쓴다.
// W01-02 에서는 아직 업무 테이블이 없어 등록된 불변식이 없다 — 틀만 만들어 둔다.
func RegisterInvariant(name string, check Invariant) {
	invariants.mu.Lock()
	defer invariants.mu.Unlock()

	if invariants.checks == nil {
		invariants.checks = make(map[string]Invariant)
	}
	invariants.checks[name] = check
}

// AssertInvariants 는 등록된 불변식을 전부 검사하고, 깨진 것이 있으면 시험을 실패시킨다.
// 호출: 모든 통합 시험의 끝 (00-공통규칙 4장). 하나가 깨져도 나머지를 모두 검사해 한 번에 보여준다.
func AssertInvariants(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()

	invariants.mu.RLock()
	checks := make(map[string]Invariant, len(invariants.checks))
	for name, check := range invariants.checks {
		checks[name] = check
	}
	invariants.mu.RUnlock()

	for _, name := range sortedNames(checks) {
		if err := checks[name](ctx, pool); err != nil {
			t.Errorf("불변식 %q 가 깨졌다: %v", name, err)
		}
	}
}

// RegisteredInvariants 는 등록된 불변식 이름을 정렬해 돌려준다 (어떤 것이 검사되는지 보여줄 때).
func RegisteredInvariants() []string {
	invariants.mu.RLock()
	defer invariants.mu.RUnlock()
	return sortedNames(invariants.checks)
}

func sortedNames(checks map[string]Invariant) []string {
	names := make([]string, 0, len(checks))
	for name := range checks {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
