<!--
파일: CLAUDE.md
목적: AI 코딩 도구가 세션마다 먼저 읽는 저장소 작업 안내.
기능: 프로젝트 요약, 작업 방식, 절대 규칙, 명령, 폴더 구조
연관:
  - docs/ai-tasks/00-공통규칙.md — 규칙 전문 (이 파일은 요약)
  - docs/ai-tasks/README.md — 작업 지시문서 목록
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·ERD·파일 구조
  - docs/ai-tasks/00-초기설정-명령.md — 초기 구조 명령
  - docs/WaferMES/01-WaferMES-기획서.md — 기획서
-->

# CLAUDE.md — WaferMES 저장소 작업 안내 (AI 코딩 도구용)

저장소: https://github.com/croppedeyebrow/IndustryEngineering_WaferMES · Go 모듈: `github.com/croppedeyebrow/IndustryEngineering_WaferMES`

이 파일은 AI 코딩 도구가 매 세션 처음 읽는 안내서다. 사람도 같은 규칙을 따른다.

## 프로젝트

반도체 팹의 LOT가 라우팅(공정 순서)을 따라 이동하는 과정을 관리하는 MES.
핵심 증명: 순서·장비·레시피 위반 0건, Q-time 초과 진행 0건, 동시 요청 이중 성공 0건, 재시작 후 기록 정합.

- 기획: `docs/WaferMES/01-WaferMES-기획서.md`
- 작업 지시문서: `docs/ai-tasks/` (한 세션 = 지시문서 하나)
- 공통 규칙 전문: `docs/ai-tasks/00-공통규칙.md`
- 아키텍처(계층·캐싱·통신·ERD·파일 구조·공정 흐름): `docs/ai-tasks/01-아키텍처.md`
- 초기 설정 명령: `docs/ai-tasks/00-초기설정-명령.md`

## 작업 방식

1. 사용자가 지시문서 경로를 주면 그 문서 **전체**와 `00-공통규칙.md`를 먼저 읽는다.
2. 문서에 적힌 브랜치를 `master`에서 만든다. 다른 브랜치에서 시작하지 않는다.
3. 수용 기준의 시험을 먼저 작성하고 실패를 확인한 뒤 구현한다.
4. "만들지 않을 것"은 건드리지 않는다. 문서에 없는 설계 결정이 필요하면 **멈추고 질문**한다.
5. 끝나면 `task lint test`와 문서의 "확인 명령" 결과를 보여주고 PR 본문 초안을 쓴다.
6. master에 직접 커밋하거나 push하지 않는다. 병합은 사람이 한다.
   - **유일한 예외:** `00-초기설정-명령.md` 1-4의 부트스트랩 첫 커밋(README·.gitignore·.gitattributes)은 빈 레포라 master에 직접 push한다. 바로 다음 1-5에서 master 보호를 켜고, 그 뒤로는 예외 없음.

## 절대 규칙

- 트랜잭션은 **서비스 계층**에서 `db.InTx`로만 연다. HTTP 핸들러·저장소 함수에서 열지 않는다.
- 잠금 순서: `lot → equipment → q_time_timer → material_balance → quality_hold`. 여러 LOT는 `lot_id` 오름차순.
- 트랜잭션 안에서 네트워크 호출 금지.
- 시간은 `clock.Clock`으로만 읽는다. `time.Now()` 직접 호출 금지 (로그 제외).
- 쓰기 API는 멱등키 + 감사 기록 필수. 성공 응답은 업무 트랜잭션 안에서 `idempotency.Complete` 호출.
- 업무 조건 위반은 422 + 사유 코드 **배열**(위반 전부). 버전 불일치 409.
- 승인된 기준정보, `lot_history`, `quality_decision`, `audit_entry`는 수정·삭제하지 않는다 (DB 트리거가 막음).
- 시험은 실제 PostgreSQL(testcontainers)로 한다. DB를 목(mock)으로 대체하지 않는다.
- **ORM·쿼리 빌더 금지.** SQL은 `db/queries/*.sql`에 직접 쓰고 sqlc로 생성한다.
- **작업 하나에 DB·백엔드·캐싱·통신·프론트·시험을 모두** 완성한다 (수직 슬라이스). 계층 규약은 `docs/ai-tasks/01-아키텍처.md`.
- 판정(Track-in/out·결정·자재 차감)은 캐시를 읽지 않는다. 캐시는 조회 API·불변 기준정보만.
- 상태 변경은 `bus.Publish`(같은 트랜잭션에서 outbox + pg_notify)로 알리고, 화면은 SSE 이벤트로 쿼리를 무효화해 다시 읽는다.
- 동시성·잠금이 바뀌는 변경에는 동시성 시험을 추가한다.
- **윈도우 개발·리눅스 CI:** bash 스크립트를 만들지 않는다(자동화는 Go·Python·Taskfile). 헤더 주석·문서·코드의 경로는 `/`로 쓴다. `go test -race`는 C 컴파일러가 필요해 CI(리눅스)에서만 돈다 — 로컬은 `task test`. 저장소 줄바꿈은 LF(`.gitattributes`).
- **모든 파일 맨 위에 헤더 주석**: `파일:` `목적:` `기능:` `연관:` (연관에는 호출 관계 파일, 시험 파일, 지시문서, FR/TC). 내보내는 함수·타입은 문서 주석(무엇·누가 호출·잠금 전제·오류). 형식은 `00-공통규칙.md` 6장. 새 파일을 만들면 연관된 기존 파일 헤더도 갱신한다. `task check-headers`가 CI에서 검사한다.

## 명령

| 명령 | 용도 |
|---|---|
| `task db-up` / `task db-down` | 개발 DB (Docker, 포트 55432) |
| `task gen` | sqlc 코드 생성 |
| `task lint` | golangci-lint + 헤더 주석 검사 |
| `task check-headers` | 헤더 주석 검사만 (`scripts/check_headers.py`) |
| `task test` | Go 단위·통합 시험 (로컬, race 없음) |
| `task test-race` | 경쟁 탐지 포함 (CI 리눅스) |
| `task psql` | 개발 DB 접속 (컨테이너 안 psql) |
| `task test-web` | 프론트 타입 검사 + Vitest |
| `task dev` | 서버 + Vite 개발 서버 |
| `task test-concurrency` | 동시성 시험 (`task test-concurrency ROUNDS=1000`) |
| `task test-chaos` | 강제 종료 시험 (W06 이후) |
| `task run` | 서버 실행 |
| `task build` | 화면 빌드 + `bin/wafermes.exe` (W09-01부터 정식 사용) |
| `go run ./cmd/wafermes migrate up` | 마이그레이션 |
| `go run ./cmd/wafermes seed` | 시드 |
| `go run ./cmd/wafermes verify` | 이력 재생 검증 (W08 이후) |

## 구조

```
cmd/wafermes/          진입점 (serve | migrate | seed | verify)
internal/platform/     db, apperr, httpx, clock, auth, audit, idempotency, bus, cache, sse, testkit, failpoint
internal/masterdata/   기준정보 (라우팅·레시피·규격·Q-time·장비 자격)
internal/execution/    LOT, Track-in/out, 라우팅 해석, Q-time 타이머
internal/quality/      계측 판정, 보류, 결정
internal/material/     자재 원장
internal/jobs/         Q-time 주기 검사
internal/verify/       이력 재생 검증
db/migrations/         SQL 마이그레이션 (embed)
db/queries/            sqlc 입력
seed/                  시드 YAML
sim/                   Python 가상 장비
web/src/lib/           api, sse, queryKeys, eventInvalidation, idempotency
web/src/components/    공용 컴포넌트 (StatusBar, RouteFlow, CheckList, QTimeBar, Timeline …)
web/src/features/      기능별 화면 (auth, route, lots, console, holds, wip, materials)
test/                  concurrency, chaos (전체 스택 시험)
```
