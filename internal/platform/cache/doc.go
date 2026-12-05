// 파일: internal/platform/cache/doc.go
// 목적: cache 패키지 설명을 한 곳에 둔다 (00-공통규칙 6장).
// 기능: package cache 문서 주석
// 연관:
//   - internal/platform/cache/cache.go — 제네릭 캐시
//   - internal/platform/cache/stats.go — 적중 통계 등록소
//   - docs/ai-tasks/01-아키텍처.md — 3장 캐싱 정책 (판정은 캐시를 읽지 않는다)
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

// Package cache 는 Redis 없이 프로세스 메모리에 두는 작은 캐시다.
// 조회 API 와 불변 기준정보에만 쓴다 — 판정(Track-in/out, 보류 결정, 자재 차감)은
// 언제나 잠근 DB 행으로 한다. 캐시가 틀리면 화면이 잠깐 늦을 뿐이고,
// 생산 기록은 틀리지 않아야 한다 (01-아키텍처 3장).
package cache
