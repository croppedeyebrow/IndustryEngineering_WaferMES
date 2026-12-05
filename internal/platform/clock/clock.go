// 파일: internal/platform/clock/clock.go
// 목적: 시각 읽기를 한 인터페이스로 묶어, 시험이 시간을 직접 돌릴 수 있게 한다.
// 기능:
//   - Clock: Now 하나만 가진 인터페이스
//   - Real: 실제 시계 (운영)
//   - Fake, NewFake: 시험용 시계 (Advance·Set)
// 연관:
//   - internal/platform/clock/doc.go — 패키지 문서 주석
//   - internal/platform/cache/cache.go — TTL 판정에 쓴다
//   - internal/platform/sse/hub.go — 하트비트 본문의 server_time
//   - internal/app/system_handlers.go — 상태 API 의 server_time
//   - internal/platform/cache/cache_test.go — Fake 로 TTL 을 넘기는 시험
//   - docs/ai-tasks/00-공통규칙.md — 3장 시간 규칙
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package clock

import (
	"sync"
	"time"
)

// Clock 은 현재 시각을 돌려준다.
// 서비스·핸들러는 이것만 쓰고 time.Now 를 직접 부르지 않는다 (로그는 예외).
type Clock interface {
	Now() time.Time
}

// Real 은 운영에서 쓰는 실제 시계다. 값 타입이라 그대로 복사해 넘겨도 된다.
type Real struct{}

// Now 는 UTC 기준 현재 시각을 돌려준다. DB 에는 timestamptz 로 저장하고 표시만 Asia/Seoul 로 바꾼다.
func (Real) Now() time.Time { return time.Now().UTC() }

// Fake 는 시험에서 시간을 직접 옮기는 시계다. 여러 고루틴이 함께 읽어도 안전하다.
type Fake struct {
	mu  sync.Mutex
	now time.Time
}

// NewFake 는 주어진 시각에 멈춘 시계를 만든다.
// 호출: 시험. Advance 로만 시간이 흐른다.
func NewFake(at time.Time) *Fake {
	return &Fake{now: at.UTC()}
}

// Now 는 지금 설정된 시각을 돌려준다.
func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// Advance 는 시계를 d 만큼 앞으로 옮긴다.
func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}

// Set 은 시계를 특정 시각으로 옮긴다.
func (f *Fake) Set(at time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = at.UTC()
}
