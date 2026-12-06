// 파일: internal/masterdata/doc.go
// 목적: masterdata 패키지 설명을 한 곳에 둔다 (00-공통규칙 6장).
// 기능: package masterdata 문서 주석
// 연관:
//   - internal/masterdata/model.go — 라우팅 모델과 색인
//   - internal/masterdata/validate.go — 라우팅 검사기
//   - internal/masterdata/load.go — 캐시된 로더
//   - internal/masterdata/handlers.go — 조회 API
//   - internal/app/app.go — 조회 API 를 라우트에 등록하는 쪽
//   - internal/seed/apply.go — 기준정보를 넣는 유일한 경로
//   - internal/platform/cache/cache.go — route:{id} 캐시 (ttl 0)
//   - docs/ai-tasks/01-아키텍처.md — 3장 캐시 정책, 4장 ERD
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-01, FR-MD-02, FR-MD-05

// Package masterdata 는 승인된 기준정보(라우팅·레시피·규격·샘플·Q-time·장비 자격)를 읽어
// 판정에 쓸 수 있는 한 덩어리로 만든다. 기준정보를 쓰거나 승인하는 기능은 없다 — 시드가 넣는다.
//
// 승인 개정은 바뀌지 않으므로 만료 없이 캐시한다. 바뀔 수 있는 것(DRAFT)은 캐시하지 않는다.
// 이 패키지는 판정을 하지 않는다 — "S30 다음은 S40" 같은 사실만 돌려주고,
// 그것으로 Track-in/out 을 허용할지는 execution 이 정한다.
package masterdata
