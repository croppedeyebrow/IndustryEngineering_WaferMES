// 파일: internal/platform/cache/cache.go
// 목적: 조회 API 가 같은 질문을 DB 에 반복하지 않도록, TTL 과 동시 로드 합치기를 갖춘 캐시를 제공한다.
// 기능:
//   - Cache[K,V], New: 이름·TTL·시계를 가진 캐시 (TTL 0 = 만료 없음)
//   - GetOrLoad: 있으면 주고, 없으면 한 번만 로드한다 (singleflight)
//   - Invalidate, InvalidateAll: 키 하나·전체 무효화
//   - Stat: 이 캐시 하나의 적중·미스·크기
// 연관:
//   - internal/platform/cache/doc.go — 패키지 문서 주석
//   - internal/platform/cache/stats.go — 이 캐시의 통계를 상태 API 로 내보낸다
//   - internal/platform/clock/clock.go — TTL 판정에 쓰는 시계
//   - internal/platform/cache/cache_test.go — TTL·singleflight·무효화 시험
//   - internal/app/system_handlers.go — Stats 를 상태 API 에 싣는 쪽
//   - internal/platform/auth/session.go — 첫 실제 사용처 (session:{token_hash}, 60초)
//   - internal/masterdata/load.go — route:{id} 캐시 (ttl 0) 와 Stat 사용처
//   - (예정 W02-02) internal/platform/bus/listener.go — NOTIFY 를 받아 무효화를 부르는 쪽
//   - docs/ai-tasks/01-아키텍처.md — 3장 캐시 키·만료·무효화 표
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package cache

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/clock"
)

// entry 는 캐시에 담긴 값 하나다. expiresAt 이 제로면 만료되지 않는다.
type entry[V any] struct {
	value     V
	expiresAt time.Time
}

// Cache 는 이름이 붙은 메모리 캐시다. 여러 고루틴이 함께 써도 안전하다.
// 만들 때 Stats 등록소에 등록되므로, 상태 API 가 적중·미스·크기를 보여줄 수 있다.
type Cache[K comparable, V any] struct {
	name  string
	ttl   time.Duration
	clk   clock.Clock
	group singleflight.Group

	mu    sync.RWMutex
	items map[K]entry[V]

	hits   atomic.Int64
	misses atomic.Int64
}

// New 는 캐시를 만들고 통계 등록소에 등록한다.
// 호출: 패키지 초기화 또는 서비스 생성 시 한 번. ttl 0 은 "만료 없음"으로, 승인된 기준정보처럼
// 바뀌지 않는 데이터에 쓴다. name 은 상태 API 에 그대로 나오므로 01-아키텍처 3장 표의 키 이름을 쓴다.
func New[K comparable, V any](name string, ttl time.Duration, clk clock.Clock) *Cache[K, V] {
	c := &Cache[K, V]{
		name:  name,
		ttl:   ttl,
		clk:   clk,
		items: make(map[K]entry[V]),
	}
	register(c)
	return c
}

// GetOrLoad 는 캐시에 값이 있으면 그것을 주고, 없으면 load 를 불러 채운 뒤 준다.
// 호출: 조회 핸들러·서비스. 판정 경로에서는 부르지 않는다 (01-아키텍처 3장 절대 규칙).
// 같은 키로 동시에 들어온 미스는 한 번만 로드한다 — 캐시가 비는 순간 DB 로 요청이 몰리는 것을 막는다.
// load 가 오류를 돌려주면 캐시하지 않는다. 일시적 실패가 TTL 동안 굳지 않게 하기 위해서다.
func (c *Cache[K, V]) GetOrLoad(ctx context.Context, key K, load func(context.Context) (V, error)) (V, error) {
	if value, ok := c.lookup(key); ok {
		c.hits.Add(1)
		return value, nil
	}
	c.misses.Add(1)

	loaded, err, _ := c.group.Do(fmt.Sprint(key), func() (any, error) {
		// 기다리는 동안 다른 요청이 채웠을 수 있으니 한 번 더 본다.
		if value, ok := c.lookup(key); ok {
			return value, nil
		}
		value, loadErr := load(ctx)
		if loadErr != nil {
			return nil, loadErr
		}
		c.store(key, value)
		return value, nil
	})
	if err != nil {
		var zero V
		return zero, err
	}

	value, ok := loaded.(V)
	if !ok {
		var zero V
		return zero, fmt.Errorf("캐시 %s: 로드한 값의 타입이 맞지 않는다", c.name)
	}
	return value, nil
}

// Invalidate 는 키 하나를 버린다.
// 호출: 그 키에 해당하는 데이터를 바꾼 서비스, 또는 NOTIFY 를 받은 Listener.
func (c *Cache[K, V]) Invalidate(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

// InvalidateAll 은 캐시를 전부 버린다.
// 호출: 관련 이벤트를 받은 Listener, 그리고 LISTEN 재연결 직후 (놓친 알림 대비).
func (c *Cache[K, V]) InvalidateAll() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[K]entry[V])
}

// lookup 은 만료되지 않은 값을 찾는다.
func (c *Cache[K, V]) lookup(key K) (V, bool) {
	c.mu.RLock()
	found, ok := c.items[key]
	c.mu.RUnlock()

	if !ok {
		var zero V
		return zero, false
	}
	if !found.expiresAt.IsZero() && c.clk.Now().After(found.expiresAt) {
		var zero V
		return zero, false
	}
	return found.value, true
}

// store 는 값을 TTL 과 함께 담는다.
func (c *Cache[K, V]) store(key K, value V) {
	var expiresAt time.Time
	if c.ttl > 0 {
		expiresAt = c.clk.Now().Add(c.ttl)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = entry[V]{value: value, expiresAt: expiresAt}
}

// Stat 은 이 캐시 하나의 현재 수치다.
// 호출: 자기 캐시만 확인하려는 서비스·시험. 상태 API 는 Stats() 로 전체를 본다.
func (c *Cache[K, V]) Stat() Stat {
	return c.stat()
}

// stat 은 통계 등록소에 보고할 현재 수치를 만든다.
func (c *Cache[K, V]) stat() Stat {
	c.mu.RLock()
	size := len(c.items)
	c.mu.RUnlock()

	return Stat{
		Name:   c.name,
		Hits:   c.hits.Load(),
		Misses: c.misses.Load(),
		Size:   size,
	}
}
