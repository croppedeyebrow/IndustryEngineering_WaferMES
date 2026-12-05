// 파일: internal/platform/cache/cache_test.go
// 목적: 캐시의 TTL 만료, 같은 키 동시 로드 1회(singleflight), 무효화, 통계를 확인한다.
// 기능:
//   - TestCache_TTLExpires: Fake 시계를 넘겨 만료 확인
//   - TestCache_SingleflightLoadsOnce: 같은 키 동시 10회 → load 1회
//   - TestCache_InvalidateAndInvalidateAll: 무효화 후 다시 로드
//   - TestCache_LoadErrorIsNotCached: 로드 오류는 캐시하지 않는다
//   - TestStats_ReportsRegisteredCaches: 상태 API 용 통계
// 연관:
//   - internal/platform/cache/cache.go — 검사 대상 (New, GetOrLoad, Invalidate, InvalidateAll)
//   - internal/platform/cache/stats.go — 검사 대상 (Stats, Stat)
//   - internal/platform/clock/clock.go — Fake 시계로 TTL 을 넘긴다
//   - internal/app/system_handlers.go — Stats 를 상태 API 로 내보내는 쪽
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package cache_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/cache"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/clock"
)

// TestCache_TTLExpires 는 TTL 이 지난 값을 다시 로드하는지 본다.
func TestCache_TTLExpires(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC))
	c := cache.New[string, int]("test-ttl", 60*time.Second, clk)

	var loads atomic.Int64
	load := func(context.Context) (int, error) {
		return int(loads.Add(1)), nil
	}

	v, err := c.GetOrLoad(context.Background(), "k", load)
	require.NoError(t, err)
	require.Equal(t, 1, v)

	clk.Advance(59 * time.Second)
	v, err = c.GetOrLoad(context.Background(), "k", load)
	require.NoError(t, err)
	require.Equal(t, 1, v, "만료 전이면 캐시 값")

	clk.Advance(2 * time.Second)
	v, err = c.GetOrLoad(context.Background(), "k", load)
	require.NoError(t, err)
	require.Equal(t, 2, v, "만료 뒤면 다시 로드")
	require.Equal(t, int64(2), loads.Load())
}

// TestCache_SingleflightLoadsOnce 는 같은 키로 동시에 들어온 미스가 한 번만 로드되는지 본다.
func TestCache_SingleflightLoadsOnce(t *testing.T) {
	c := cache.New[string, int]("test-singleflight", time.Minute, clock.Real{})

	var loads atomic.Int64
	release := make(chan struct{})
	load := func(context.Context) (int, error) {
		loads.Add(1)
		<-release // 모든 요청이 도착할 시간을 준다
		return 42, nil
	}

	const n = 10
	results := make(chan int, n)
	errs := make(chan error, n)
	for range n {
		go func() {
			v, err := c.GetOrLoad(context.Background(), "k", load)
			results <- v
			errs <- err
		}()
	}

	time.Sleep(100 * time.Millisecond)
	close(release)

	for range n {
		require.NoError(t, <-errs)
		require.Equal(t, 42, <-results)
	}
	require.Equal(t, int64(1), loads.Load(), "load 는 한 번만 불린다")
}

// TestCache_InvalidateAndInvalidateAll 은 무효화 뒤 값을 다시 읽는지 본다.
func TestCache_InvalidateAndInvalidateAll(t *testing.T) {
	c := cache.New[string, int]("test-invalidate", 0, clock.Real{}) // ttl 0 = 만료 없음
	ctx := context.Background()

	var loads atomic.Int64
	load := func(context.Context) (int, error) { return int(loads.Add(1)), nil }

	_, err := c.GetOrLoad(ctx, "a", load)
	require.NoError(t, err)
	_, err = c.GetOrLoad(ctx, "b", load)
	require.NoError(t, err)
	require.Equal(t, int64(2), loads.Load())

	_, err = c.GetOrLoad(ctx, "a", load)
	require.NoError(t, err)
	require.Equal(t, int64(2), loads.Load(), "ttl 0 이면 만료되지 않는다")

	c.Invalidate("a")
	_, err = c.GetOrLoad(ctx, "a", load)
	require.NoError(t, err)
	require.Equal(t, int64(3), loads.Load(), "무효화한 키만 다시 로드")

	c.InvalidateAll()
	_, err = c.GetOrLoad(ctx, "b", load)
	require.NoError(t, err)
	require.Equal(t, int64(4), loads.Load())
}

// TestCache_LoadErrorIsNotCached 는 로드 오류를 저장하지 않는지 본다.
func TestCache_LoadErrorIsNotCached(t *testing.T) {
	c := cache.New[string, int]("test-load-error", time.Minute, clock.Real{})
	ctx := context.Background()
	wanted := errors.New("로드 실패")

	var loads atomic.Int64
	failing := func(context.Context) (int, error) {
		loads.Add(1)
		return 0, wanted
	}

	_, err := c.GetOrLoad(ctx, "k", failing)
	require.ErrorIs(t, err, wanted)
	_, err = c.GetOrLoad(ctx, "k", failing)
	require.ErrorIs(t, err, wanted)
	require.Equal(t, int64(2), loads.Load(), "오류는 캐시하지 않으므로 다시 로드한다")
}

// TestStats_ReportsRegisteredCaches 는 상태 API 가 쓰는 통계가 적중·미스·크기를 세는지 본다.
func TestStats_ReportsRegisteredCaches(t *testing.T) {
	c := cache.New[string, int]("test-stats", time.Minute, clock.Real{})
	ctx := context.Background()
	load := func(context.Context) (int, error) { return 1, nil }

	_, err := c.GetOrLoad(ctx, "k", load) // 미스
	require.NoError(t, err)
	_, err = c.GetOrLoad(ctx, "k", load) // 적중
	require.NoError(t, err)

	var found *cache.Stat
	for _, s := range cache.Stats() {
		if s.Name == "test-stats" {
			found = &s
			break
		}
	}
	require.NotNil(t, found, "New 로 만든 캐시는 Stats 에 등록된다")
	require.Equal(t, int64(1), found.Hits)
	require.Equal(t, int64(1), found.Misses)
	require.Equal(t, 1, found.Size)
}
