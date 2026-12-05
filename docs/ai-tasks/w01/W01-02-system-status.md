<!--
파일: docs/ai-tasks/w01/W01-02-system-status.md
목적: [W01-02] 시스템 상태 슬라이스 (DB·트랜잭션·HTTP·SSE·캐시 골격·상태 표시줄) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w01/README.md — 1주차 개요
  - docs/ai-tasks/w01/W01-01-repo-bootstrap.md — 선행 작업
  - docs/ai-tasks/w01/W01-03-login.md — 후속 작업
  - 요구사항: — (기반)
-->

# [W01-02] 시스템 상태 슬라이스 (DB·트랜잭션·HTTP·SSE·캐시 골격·상태 표시줄)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w01-02-system-status` |
| 주차 | 1주차 (12/07 ~ 12/13) — 기반 슬라이스: 부트스트랩·시스템 상태·로그인 |
| 계획 시간 | 7h |
| 선행 작업 (master 병합 필요) | [W01-01](../w01/W01-01-repo-bootstrap.md) `chore/w01-01-repo-bootstrap` |
| 관련 요구사항·시험 | — (기반) |

## 목표

화면 맨 위 상태 표시줄이 DB 연결, 실시간 연결, 캐시 상태, 서버 시각을 보여준다. 이를 위해 이후 모든 작업이 쓰는 DB 접근(마이그레이션·sqlc·`InTx`), HTTP 골격, SSE 허브, 캐시 패키지, 시험 틀을 만든다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | 마이그레이션 틀(embed), `0001_platform`: `audit_entry`, `event_outbox` 테이블, sqlc 연결, `db.InTx`·`CommitWith`·오류 매핑 |
| 백엔드 | `serve` 명령, 설정, 미들웨어(RequestID·Recover·Logger), problem+json, `Router`(권한 기록), `GET /api/v1/system/status`, `clock` |
| 캐싱 | `internal/platform/cache` 제네릭 캐시(TTL·singleflight·통계) — 상태 API가 캐시 통계를 노출 |
| 통신 | `internal/platform/sse` 허브 + `GET /api/v1/events`(이번엔 인증 없이, W01-03에서 인증), 15초 `system.heartbeat` |
| 프론트 | `lib/api.ts`(fetch·problem 처리), `lib/sse.ts`(EventSource·재연결), `lib/queryKeys.ts`, QueryClientProvider, `AppShell` + `StatusBar` |
| 시험 | InTx 커밋·롤백·CommitWith·lock_timeout, 캐시 TTL·singleflight, SSE 하트비트 수신, `testkit.NewDB`·`Race`·불변식 틀, StatusBar Vitest |

## 도메인: 반도체 공정 흐름에서 이 작업의 위치

```mermaid
flowchart LR
    S10["S10 세정"]
    S20["S20 열산화"]
    S30["S30 두께 계측"]
    S40["S40 포토"]
    S50["S50 포토 계측"]
    S60["S60 식각"]
    S70["S70 검사"]
    R45["R45 감광막 제거"]
    HOLD["보류 · 품질 결정"]
    DONE["완료"]
    S10 --> S20
    S20 --> S30
    S30 --> S40
    S40 --> S50
    S50 --> S60
    S60 --> S70
    S70 --> DONE
    S50 -.->|"불합격 1·2회"| R45
    R45 -.-> S40
    S50 -.->|"불합격 3회"| HOLD
    S30 -.->|"규격 밖"| HOLD
    S70 -.->|"결함"| HOLD
    S10 -.->|"Q-time 240분 초과"| HOLD
    HOLD -.->|"재세정 결정"| S10
    classDef hl fill:#ffd54f,stroke:#e65100,stroke-width:2px,color:#000
```

공정 기능 없음. 상태 표시줄은 이후 모든 화면(작업 콘솔·보류함·WIP) 위에 고정된다 — 현장 단말에서 '서버와 연결이 끊겼는지'를 작업자가 바로 알게 하는 장치.

## 와이어프레임 (UI/UX)

```
┌ WaferMES ───────────────────────────────────────────────────────────┐
│ ● DB 정상   ● 실시간 연결됨   캐시 적중 92%   서버 12/07 21:04:15 KST │ ← StatusBar (항상 위)
├──────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   (본문: 이후 작업의 화면이 들어올 자리)                              │
│                                                                      │
└──────────────────────────────────────────────────────────────────────┘
상태별 표시:  ● 초록 정상 / ● 주황 재연결 중(3초) / ● 빨강 끊김 — "서버와 연결이 끊겼습니다. 작업을 잠시 멈추세요"
```

## 개발자 흐름 (DX)

```powershell
task db-up && go run ./cmd/wafermes migrate up
task dev                                     # 서버 :8080 + 화면 :5173
curl.exe -s localhost:8080/api/v1/system/status | jq
curl.exe -N localhost:8080/api/v1/events         # 15초마다 event: system.heartbeat
task test                                    # 실제 PostgreSQL로 시험 (testcontainers)
```

## ERD

```mermaid
erDiagram
    audit_entry {
        bigint id PK
        timestamptz at
        text actor
        text request_id
        text action
        text entity_type
        text entity_id
        jsonb before
        jsonb after
    }
    event_outbox {
        bigint id PK
        text event_type
        text aggregate_id
        jsonb payload
        timestamptz created_at
        timestamptz published_at "V1"
    }
```

이번 작업에서 **새로 만드는 테이블**: `audit_entry`, `event_outbox` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations.go` | 마이그레이션 SQL embed | DB |
| `db/migrations/0001_platform.up.sql / .down.sql` | audit_entry, event_outbox, forbid_mutation() 트리거 함수 | DB |
| `db/queries/platform.sql` | Ping, 상태 조회용 쿼리 | DB |
| `internal/platform/db/{db.go,tx.go,errors.go}` | 풀 열기, InTx·CommitWith, PG 오류 → apperr | 백엔드 |
| `internal/platform/apperr/apperr.go` | Error·Reason·생성 함수 | 백엔드 |
| `internal/platform/clock/clock.go` | Clock·Real·Fake | 백엔드 |
| `internal/platform/httpx/{middleware.go,response.go,decode.go}` | 미들웨어, WriteJSON·WriteProblem, DecodeJSON | 백엔드 |
| `internal/app/{app.go,router.go,system_handlers.go}` | 라우터 조립·Route 등록 헬퍼·상태 API | 백엔드 |
| `internal/config/config.go` | 환경변수 | 백엔드 |
| `cmd/wafermes/{serve.go,migrate.go}` | serve·migrate 명령 | 백엔드 |
| `internal/platform/cache/{cache.go,stats.go}` | 제네릭 캐시, 적중 통계 | 캐싱 |
| `internal/platform/sse/{hub.go,handler.go}` | SSE 허브·핸들러·하트비트 | 통신 |
| `internal/platform/testkit/{db.go,race.go,invariants.go}` | 시험 DB, 동시 출발, 불변식 등록 | 시험 |
| `web/src/lib/{api.ts,sse.ts,queryKeys.ts}` | fetch 래퍼, EventSource, 쿼리 키 | 프론트 |
| `web/src/app/{AppShell.tsx,providers.tsx}` | 레이아웃, QueryClientProvider | 프론트 |
| `web/src/components/StatusBar.tsx (+ .test.tsx)` | 상태 표시줄 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### DB

- `db/migrations.go`: `//go:embed migrations/*.sql`, `wafermes migrate up|down|version` (golang-migrate iofs).
- `0001_platform.up.sql`: `audit_entry`, `event_outbox` (01-아키텍처 ERD), 공용 함수 `forbid_mutation()`, `audit_entry`에 추가 전용 트리거. 테이블마다 `COMMENT ON TABLE`.
- `db.InTx(ctx, pool, fn)`: 시작 시 `SET LOCAL lock_timeout='3s'`, nil→COMMIT, 오류→ROLLBACK, `CommitWith(err)`→COMMIT 후 err 반환, 패닉→ROLLBACK 후 재패닉.
- 오류 매핑: 23505 → `IsUniqueViolation(err, 제약명)`, 55P03·40P01·40001 → 503 `LOCK_TIMEOUT`.

### 백엔드

- `internal/config`: 모든 설정에 기본값을 둔다 (`.env.example`과 같은 값). 작업 디렉터리에 `.env`가 **있으면** 읽어 환경변수가 없는 항목만 채운다 (표준 라이브러리로 `KEY=VALUE` 줄 파싱, 외부 의존성 없음). `.env`가 없어도(CI) 정상 동작해야 한다.
- `Router.Handle(Route{Method, Pattern, Roles, Handler})` — Roles는 기록만 (검사는 W01-03).
- `GET /api/v1/system/status` (공개):

```json
{"db":"ok","db_latency_ms":2,"server_time":"2026-12-07T12:04:15Z","sse_clients":3,
 "cache":[{"name":"example","hits":120,"misses":10,"size":4}],"version":"dev"}
```

### 캐싱

```go
func New[K comparable, V any](name string, ttl time.Duration, clk clock.Clock) *Cache[K, V] // ttl 0 = 만료 없음
func (c *Cache[K, V]) GetOrLoad(ctx context.Context, k K, load func(context.Context) (V, error)) (V, error)
func (c *Cache[K, V]) Invalidate(k K)
func (c *Cache[K, V]) InvalidateAll()
func Stats() []Stat // 등록된 모든 캐시 통계 (상태 API용)
```

- singleflight는 `golang.org/x/sync/singleflight`. 로드 오류는 캐시하지 않는다.

### 통신 (SSE)

- `sse.Hub`: 클라이언트 등록·해제, `Broadcast(Event{ID, Type, Data})`, 클라이언트별 버퍼 32 — 가득 차면 그 클라이언트 연결을 끊는다 (느린 클라이언트가 서버를 막지 않게).
- 핸들러: `Content-Type: text/event-stream`, `Cache-Control: no-cache`, `X-Accel-Buffering: no`, 매 이벤트 후 Flush, 15초 `system.heartbeat {"server_time":...}`.
- 이벤트 ID는 단조 증가 정수 (재연결 시 `Last-Event-ID`는 MVP에서 무시 — 재연결 후 화면이 전부 다시 읽는다).

### 프론트

- `lib/api.ts`: `apiGet<T>(path)`, `apiPost<T>(path, body, idemKey?)`, 오류 시 `ApiError{status, code, reasons, detail}` throw.
- `lib/sse.ts`: `connectEvents(onEvent, onStatus)` — EventSource, 끊기면 1·2·4·8초(최대) 백오프 재연결, 상태 `connected|reconnecting|disconnected`.
- `StatusBar`: `['system','status']` 쿼리(10초) + SSE 상태 + heartbeat의 server_time 표시 (KST 변환).

### 시험

- `testkit.NewDB(t)`: 패키지당 컨테이너 1개, 템플릿 DB 복제로 시험마다 새 DB. `WAFERMES_TEST_DB_URL` 있으면 그 서버 사용.
- `testkit.Race(n, fn)`, `RegisterInvariant`, `AssertInvariants`.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w01/W01-02-system-status.md`
- `- 요구사항: — (기반)`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `cmd/wafermes/main.go` (W01-01)
  - `deploy/compose.dev.yml` (W01-01)
  - `.github/workflows/ci.yml` (W01-01)
  - `.github/pull_request_template.md` (W01-01)
  - `scripts/check_headers.py` (W01-01)
  - `scripts/test_check_headers.py` (W01-01)
  - `web/vite.config.ts` (W01-01)
  - `web/src/App.tsx` (W01-01)
  - `web/src/App.test.tsx` (W01-01)
- 후속 작업(W01-03)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 인증 (W01-03)
- 멱등키·bus.Publish (W02-02)
- 업무 테이블

## 수용 기준

- [ ] `migrate up → down → up` 성공
- [ ] InTx 4가지 동작 시험, 잠금 대기 약 3초 후 LOCK_TIMEOUT
- [ ] 캐시: TTL 만료(Fake 시계), 같은 키 동시 10회 GetOrLoad → load 1회
- [ ] SSE: 시험 클라이언트가 heartbeat 수신, 버퍼 가득 찬 클라이언트 끊김
- [ ] `/system/status` 응답 형식
- [ ] 화면: 서버를 끄면 StatusBar가 빨강, 켜면 초록 복귀 (수동 확인 + Vitest로 상태 렌더링)
- [ ] `audit_entry` UPDATE → 오류

## 확인 명령

```powershell
go run ./cmd/wafermes migrate up && go run ./cmd/wafermes migrate down && go run ./cmd/wafermes migrate up
task gen lint test test-web check-headers
task dev  # 브라우저로 상태 표시줄 확인
```

## 주의할 점

- SSE 핸들러는 요청 context 종료(브라우저 닫힘)를 감지해 허브에서 해제해야 고루틴이 새지 않는다. 시험으로 확인.
- Logger 미들웨어가 SSE 응답을 감싸면 Flush가 막힐 수 있다 — 래퍼가 `http.Flusher`를 구현하게 한다.

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w01/W01-02-system-status.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w01-02-system-status
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W01-02] 시스템 상태 슬라이스 (DB·트랜잭션·HTTP·SSE·캐시 골격·상태 표시줄)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
