// 파일: internal/platform/cache/stats.go
// 목적: 모든 캐시의 적중·미스·크기를 한 곳에서 모아 상태 API 가 보여줄 수 있게 한다.
// 기능:
//   - Stat: 캐시 하나의 통계 (상태 API JSON 그대로)
//   - Stats: 등록된 모든 캐시의 통계
//   - register: New 가 캐시를 등록할 때 쓰는 내부 함수 (같은 이름은 덮어쓴다)
// 연관:
//   - internal/platform/cache/doc.go — 패키지 문서 주석
//   - internal/platform/cache/cache.go — New 가 register 를 부르고 stat 을 제공한다
//   - internal/app/system_handlers.go — Stats 를 상태 API 의 cache 배열로 내보낸다
//   - internal/platform/cache/cache_test.go — 통계 시험
//   - web/src/components/StatusBar.tsx — 적중률을 보여주는 화면
//   - docs/ai-tasks/01-아키텍처.md — 3장 "캐시 적중·미스 수를 /api/v1/system/status 에 노출"
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package cache

import (
	"cmp"
	"slices"
	"sync"
)

// Stat 은 캐시 하나의 현재 수치다. 상태 API 응답의 cache 배열 요소가 이 모양이다.
type Stat struct {
	Name   string `json:"name"`
	Hits   int64  `json:"hits"`
	Misses int64  `json:"misses"`
	Size   int    `json:"size"`
}

// statSource 는 통계를 보고할 수 있는 캐시다. 제네릭 타입 파라미터를 숨기기 위한 좁은 인터페이스다.
type statSource interface {
	stat() Stat
}

var registry struct {
	mu      sync.RWMutex
	sources map[string]statSource
}

// register 는 캐시를 통계 등록소에 넣는다. New 안에서만 부른다.
// 이름이 같으면 덮어쓴다 — 같은 이름의 캐시를 두 번 만드는 것은
// 시험이 인스턴스를 새로 만드는 경우뿐이고, 상태 API 에 같은 이름이 두 줄 나오면 읽는 사람이 헷갈린다.
func register(source statSource) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if registry.sources == nil {
		registry.sources = make(map[string]statSource)
	}
	registry.sources[source.stat().Name] = source
}

// Stats 는 등록된 모든 캐시의 통계를 이름 순으로 돌려준다.
// 호출: internal/app 의 상태 API. 캐시가 하나도 없으면 길이 0 인 슬라이스다 (nil 이 아니다) —
// JSON 에서 null 대신 [] 로 나가게 하기 위해서다.
func Stats() []Stat {
	registry.mu.RLock()
	sources := make([]statSource, 0, len(registry.sources))
	for _, source := range registry.sources {
		sources = append(sources, source)
	}
	registry.mu.RUnlock()

	stats := make([]Stat, 0, len(sources))
	for _, source := range sources {
		stats = append(stats, source.stat())
	}
	slices.SortFunc(stats, func(a, b Stat) int { return cmp.Compare(a.Name, b.Name) })
	return stats
}
