// 파일: internal/platform/clock/doc.go
// 목적: clock 패키지 설명을 한 곳에 둔다 (00-공통규칙 6장).
// 기능: package clock 문서 주석
// 연관:
//   - internal/platform/clock/clock.go — Clock·Real·Fake 구현
//   - docs/ai-tasks/00-공통규칙.md — 3장 시간 규칙 (time.Now 직접 호출 금지)
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

// Package clock 은 현재 시각을 읽는 통로를 하나로 묶는다.
// 서비스는 time.Now 를 직접 부르지 않고 Clock 을 주입받는다 — 시험에서 Fake 로 시간을 돌려
// Q-time 초과·캐시 만료 같은 시각 의존 규칙을 기다리지 않고 확인할 수 있게 하기 위해서다.
package clock
