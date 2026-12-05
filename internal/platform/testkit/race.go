// 파일: internal/platform/testkit/race.go
// 목적: 여러 요청을 같은 순간에 출발시켜, 잠금과 제약이 실제로 경합하게 만든다.
// 기능:
//   - Race: n 개를 동시에 출발시키고 각자의 오류를 순서대로 돌려준다
//   - CountErrors: 오류가 아닌 성공 수와 오류 수를 센다
// 연관:
//   - internal/platform/testkit/doc.go — 패키지 문서 주석
//   - internal/platform/testkit/db.go — 같은 시험에서 쓰는 시험 DB
//   - (예정 W04-01) test/concurrency/trackin_test.go — 같은 장비 동시 Track-in 1건만 성공
//   - docs/ai-tasks/00-공통규칙.md — 4장 동시성 시험 규칙
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package testkit

import "sync"

// Race 는 fn 을 n 번 동시에 부른다.
// 호출: 동시성 시험. 모든 고루틴을 먼저 만들어 세워 두고 한 번에 풀어, 출발 시점을 최대한 겹치게 한다.
// 돌려주는 슬라이스의 i 번째는 fn(i) 의 오류다 (성공이면 nil).
func Race(n int, fn func(i int) error) []error {
	errs := make([]error, n)
	start := make(chan struct{})

	var ready, done sync.WaitGroup
	ready.Add(n)
	done.Add(n)

	for i := range n {
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			errs[i] = fn(i)
		}()
	}

	ready.Wait() // 전부 출발선에 섰다
	close(start)
	done.Wait()

	return errs
}

// CountErrors 는 Race 결과에서 성공 수와 오류 수를 센다.
// 호출: "동시 요청 중 1건만 성공" 같은 단언을 쓸 때.
func CountErrors(errs []error) (succeeded, failed int) {
	for _, err := range errs {
		if err == nil {
			succeeded++
			continue
		}
		failed++
	}
	return succeeded, failed
}
