<!--
파일: docs/ai-tasks/w02/W02-02-lot-start.md
목적: [W02-02] LOT 투입·목록 슬라이스 (멱등키·감사·이벤트 버스·실시간 목록) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w02/README.md — 2주차 개요
  - docs/ai-tasks/w02/W02-01-route-view.md — 선행 작업
  - docs/ai-tasks/w03/W03-01-console-preview.md — 후속 작업
  - 요구사항: FR-LOT-01~03, FR-SEC-01, FR-SEC-03 / TC-LOT-001~003, TC-SEC-003
-->

# [W02-02] LOT 투입·목록 슬라이스 (멱등키·감사·이벤트 버스·실시간 목록)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w02-02-lot-start` |
| 주차 | 2주차 (12/14 ~ 12/20) — 기준정보 보기·LOT 투입 |
| 계획 시간 | 8h |
| 선행 작업 (master 병합 필요) | [W02-01](../w02/W02-01-route-view.md) `feat/w02-01-route-view` |
| 관련 요구사항·시험 | FR-LOT-01~03, FR-SEC-01, FR-SEC-03 / TC-LOT-001~003, TC-SEC-003 |

## 목표

생산 관리자가 LOT를 투입하면 라우팅 개정이 고정되고 웨이퍼 25장이 생기며, 모든 사용자의 LOT 목록에 새로고침 없이 나타난다. 이후 모든 쓰기가 쓸 멱등키·감사·이벤트 버스(outbox+NOTIFY→캐시·SSE)를 완성한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0004_lot`: `api_idempotency`, `lot`, `wafer`, `lot_seq`, `lot_history`(추가 전용) |
| 백엔드 | 멱등키 미들웨어+`Complete`, `audit.Write`, `bus.Publish`, `bus.Listener`, `execution.StartLot`, `POST/GET /api/v1/lots`, `GET /api/v1/lots/{lotId}` |
| 캐싱 | Listener가 이벤트별 캐시 무효화 훅을 호출하는 구조(`cache.OnEvent`) 완성 — 이번 이벤트에는 무효화할 서버 캐시 없음 |
| 통신 | `lot.changed` 이벤트: 트랜잭션 안 `pg_notify` → Listener → SSE |
| 프론트 | `lib/idempotency.ts`(`useIdempotentMutation`), `lib/eventInvalidation.ts`, `features/lots/LotListPage` + `StartLotDialog`, `components/ProblemAlert` |
| 시험 | 멱등키 6종, NOTIFY는 커밋 때만, LOT 투입·동시 20개 ID, 이벤트→SSE 수신, eventInvalidation Vitest |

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
    class S10 hl
```

LOT는 투입 순간 **라우팅 개정을 고정**하고 첫 단계 S10(세정) 대기(WAIT)에 선다. 이후 라우팅이 개정돼도 이 LOT는 고정된 개정을 따른다 (기획서 4장).

## 와이어프레임 (UI/UX)

```
/lots
┌ LOT 목록 ───────────────────────── [＋ LOT 투입]  (생산 관리자만) ┐
│ 필터: 공정 [전체▾] 상태 [전체▾] 보류 [ ]                          │
├──────────────────┬──────┬───────┬──────┬────┬──────┬────────────┤
│ LOT              │ 공정  │ 상태  │ 보류 │ 시도│ 우선 │ 도착        │
│ LOT-261214-003 ✦ │ S10  │ WAIT  │      │ 1  │ 5    │ 방금        │ ← SSE로 새로 들어온 행 강조
│ LOT-261214-002   │ S10  │ WAIT  │      │ 1  │ 5    │ 3분 전      │
└──────────────────┴──────┴───────┴──────┴────┴──────┴────────────┘

[LOT 투입] 대화상자
┌ LOT 투입 ─────────────────────┐
│ 제품   WAFER-DEMO (r1 고정)    │
│ 우선순위 [5 ▾]  웨이퍼 25장     │
│        [취소]  [투입]          │  ← 누르면 멱등키 생성, 재시도 시 같은 키
└───────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
$KEY = [guid]::NewGuid()
curl.exe -s -b "$env:TEMP\pm.txt" -X POST localhost:8080/api/v1/lots -H "Idempotency-Key: $KEY" `
     -d '{"product_code":"WAFER-DEMO","priority":5,"wafer_count":25}' | jq
# 같은 키 재전송 → 응답 헤더 Idempotent-Replayed: true, LOT 1개만
curl.exe -N -b "$env:TEMP\op.txt" localhost:8080/api/v1/events      # event: lot.changed 확인
task psql -- -c "select event_type, payload->'after' from lot_history order by id desc limit 3"
```

## ERD

```mermaid
erDiagram
    route_revision ||--o{ lot : "개정 고정"
    lot ||--|{ wafer : "25장"
    lot ||--o{ lot_history : "이력"
    api_idempotency {
        text user_id PK
        text endpoint PK
        uuid key PK
        bytea body_sha256
        text status "IN_PROGRESS|DONE"
        int http_status
        jsonb response
    }
    route_revision {
        bigint id PK
        bigint product_rev_id FK
        text code
        int rev
        text status
        int rework_limit
    }
    lot {
        text id PK
        bigint route_rev_id FK
        text step_code
        text state "WAIT|RUN|WAIT_DECISION|COMPLETED|SCRAPPED"
        boolean on_hold
        int attempt
        int rework_count
        int reclean_count
        text resume_step_code
        bigint current_run_id FK
        smallint priority
        int version
        timestamptz arrived_at
    }
    wafer {
        text id PK
        text lot_id FK
        smallint slot "1..25"
    }
    lot_seq {
        date day PK
        int last
    }
    lot_history {
        bigint id PK
        text lot_id FK
        timestamptz at
        text event_type
        text actor
        text step_code
        int attempt
        bigint run_id
        jsonb payload "after 스냅샷"
    }
    event_outbox {
        bigint id PK
        text event_type
        text aggregate_id
        jsonb payload
        timestamptz created_at
        timestamptz published_at "V1"
    }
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
```

이번 작업에서 **새로 만드는 테이블**: `api_idempotency`, `lot`, `wafer`, `lot_seq`, `lot_history` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0004_lot.up.sql / .down.sql` | 멱등키·LOT·웨이퍼·순번·이력 | DB |
| `db/queries/{idempotency.sql,lot.sql}` | 멱등 레코드, LOT CRUD·목록 | DB |
| `internal/platform/idempotency/{middleware.go,complete.go}` | 멱등키 | 백엔드 |
| `internal/platform/audit/audit.go` | 감사 기록 | 백엔드 |
| `internal/platform/bus/{publish.go,listener.go,event.go}` | outbox+NOTIFY 발행, LISTEN 수신·분배 | 통신 |
| `internal/platform/cache/onevent.go` | 이벤트 → 캐시 무효화 등록 | 캐싱 |
| `internal/execution/{service.go,lot.go,start.go,history.go,view.go,handlers.go}` | LOT 서비스·이력 헬퍼·LotView·API | 백엔드 |
| `internal/execution/invariants.go` | 불변식 1 | 시험 |
| `internal/platform/testkit/place.go` | PlaceLot 시험 헬퍼 | 시험 |
| `web/src/lib/{idempotency.ts,eventInvalidation.ts}` | 멱등 변이 훅, 이벤트→쿼리 무효화 | 프론트 |
| `web/src/components/ProblemAlert.tsx` | problem+json 표시 | 프론트 |
| `web/src/features/lots/{LotListPage.tsx,StartLotDialog.tsx,api.ts}` | LOT 목록·투입 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 멱등키 (`/api/v1` 쓰기, login/logout 제외)

1. `Idempotency-Key`(UUID) 필수 → 없으면 400 `IDEMPOTENCY_KEY_REQUIRED`.
2. 범위 (user_id, `METHOD r.Pattern`, key), 본문 SHA-256.
3. 별도 짧은 트랜잭션 `INSERT ... IN_PROGRESS ON CONFLICT DO NOTHING`: DONE+같은 해시 → 재생(`Idempotent-Replayed: true`) / 다른 해시 → 409 `IDEMPOTENCY_KEY_REUSED` / IN_PROGRESS 30초 이내 → 409 `REQUEST_IN_PROGRESS` / 30초 초과 → 인수.
4. 성공: 서비스가 업무 트랜잭션 안에서 `idempotency.Complete(ctx, tx, status, body)`.
5. 미호출 4xx → 별도 트랜잭션으로 DONE 저장, 5xx → 행 삭제.

### 이벤트 버스

```go
type Event struct{ Type, AggregateID string; Data map[string]any }
// 트랜잭션 안에서 호출. event_outbox INSERT + SELECT pg_notify('wafermes_events', {"type","id","outbox_id"})
func Publish(ctx context.Context, tx pgx.Tx, at time.Time, e Event) error
// serve가 시작. 전용 pgx.Conn으로 LISTEN, 알림마다 outbox 행을 읽어 cache.Dispatch(e) → sse.Hub.Broadcast(e)
func (l *Listener) Run(ctx context.Context) error
```

- 재연결 시 1·2·4초 백오프, 재연결 직후 `cache.InvalidateAllRegistered()`.

### LOT

- 스키마: 01-아키텍처 ERD. `lot` CHECK `(state IN (COMPLETED,SCRAPPED)) = (step_code IS NULL)`, priority 1~9, wafer_count 1~25. `lot_history` 추가 전용 트리거.
- **이력 payload 규칙**: 모든 이력에 `{"after": {step_code,state,on_hold,attempt,rework_count,reclean_count,resume_step_code}, ...}` — `appendHistory(ctx, tx, lot, type, extra)` 하나로만 쓴다 (W08-03 재생 검증이 의존).
- `POST /api/v1/lots` (PRODUCTION_MANAGER): 활성 제품·라우팅 개정 고정, wafer_count ≠ 25 → 422 `WAFER_COUNT_INVALID`, ID `LOT-YYMMDD-NNN`(KST, `lot_seq` UPSERT RETURNING), 웨이퍼 `{lot}-{slot:02}`, S10 WAIT attempt 1, 이력 `LotStarted`, 감사 `lot.start`, `bus.Publish(lot.changed)`, `Complete(201)`.
- `GET /api/v1/lots?step=&state=&on_hold=&limit=&after=` (모든 역할), `GET /api/v1/lots/{lotId}`.
- LotView: `{lot_id, product_code, route, step_code, step_name, state, on_hold, attempt, rework_count, reclean_count, priority, wafer_count, version, current_run_id, arrived_at}`.

### 프론트

- `useIdempotentMutation(fn)`: 클릭 시 키 생성 → 네트워크 오류 재시도는 같은 키 → 성공·4xx 확정 후 폐기. 처리 중 버튼 비활성.
- `eventInvalidation.ts`: `lot.changed` → `['lots']` 전체, `['lot', lot_id]` 무효화. (01-아키텍처 3장 표를 코드로)
- `ProblemAlert`: reasons 목록을 빨간 줄로, contact_role을 "문의: 품질 담당자"로 표시.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w02/W02-02-lot-start.md`
- `- 요구사항: FR-LOT-01~03, FR-SEC-01, FR-SEC-03 / TC-LOT-001~003, TC-SEC-003`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `db/migrations/0003_masterdata.up.sql` (W02-01)
  - `db/queries/masterdata.sql` (W02-01)
  - `internal/masterdata/{model.go` (W02-01)
  - `internal/seed/{model.go` (W02-01)
  - `cmd/wafermes/seed.go` (W02-01)
  - `seed/master.yaml` (W02-01)
  - `web/src/features/route/{RoutePage.tsx` (W02-01)
  - `web/src/components/RouteFlow.tsx` (W02-01)
- 후속 작업(W03-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- Track-in/out (W04, W05)
- LOT 분할 (V1)
- outbox 발신 중계 (V1 — MVP는 NOTIFY로 충분)

## 수용 기준

- [ ] TC-SEC-003 같은 키 다른 본문 409, 같은 키 재전송 재생(LOT 1개), 동시 10개 같은 키 → 1회 실행, 422 재생, 500 후 재실행 가능
- [ ] TC-LOT-001 투입 후 r2 승인해도 r1 고정, TC-LOT-002, TC-LOT-003 (이력·감사·outbox 각 1)
- [ ] 같은 날 20개 동시 투입 → ID 001~020
- [ ] 롤백된 트랜잭션의 Publish는 SSE로 나가지 않음 (시험)
- [ ] 화면: 브라우저 A 투입 → 브라우저 B 목록에 2초 안에 표시
- [ ] 작업자 세션으로 투입 → 403 (권한 전수 시험)

## 확인 명령

```powershell
task gen lint test test-web check-headers
task dev  # 두 브라우저로 실시간 확인
```

## 주의할 점

- NOTIFY는 같은 트랜잭션에서 보내야 커밋 시에만 전달된다. 커밋 뒤 Go 코드에서 따로 보내면 '커밋됐는데 알림 누락' 틈이 생긴다.
- Listener는 풀 커넥션이 아니라 전용 커넥션을 써야 한다 (LISTEN은 세션에 묶임).

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w02/W02-02-lot-start.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w02-02-lot-start
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W02-02] LOT 투입·목록 슬라이스 (멱등키·감사·이벤트 버스·실시간 목록)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
