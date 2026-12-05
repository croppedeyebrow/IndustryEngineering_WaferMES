<!--
파일: docs/ai-tasks/w04/W04-01-trackin.md
목적: [W04-01] Track-in 실행 슬라이스 ★ (잠금 순서·동시성·장비 실시간 상태) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w04/README.md — 4주차 개요
  - docs/ai-tasks/w03/W03-02-lot-detail.md — 선행 작업
  - docs/ai-tasks/w05/W05-01-trackout.md — 후속 작업
  - 요구사항: FR-EXE-01~05 / TC-EXE-001~006
-->

# [W04-01] Track-in 실행 슬라이스 ★ (잠금 순서·동시성·장비 실시간 상태)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w04-01-trackin` |
| 주차 | 4주차 (12/28 ~ 01/03) — Track-in 실행 ★ |
| 계획 시간 | 10h |
| 선행 작업 (master 병합 필요) | [W03-02](../w03/W03-02-lot-detail.md) `feat/w03-02-lot-detail` |
| 관련 요구사항·시험 | FR-EXE-01~05 / TC-EXE-001~006 |

## 목표

작업 콘솔의 Track-in 버튼이 LOT를 장비에 올린다. 잠금 순서를 지켜 동시 요청 1,000회에도 이중 성공 0건이고, 장비 상태가 모든 화면에 실시간으로 반영된다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `LockLot`·`LockEquipment`(FOR UPDATE), `InsertRun`, LOT·장비 갱신 쿼리 |
| 백엔드 | `execution.Service.TrackIn`, `POST /api/v1/lots/{lotId}/track-in`, `TimerRepo`(Noop, W07-01 교체) |
| 캐싱 | `equipment.changed` 수신 시 `capability:{id}` 무효화 (상태 변화와 함께 자격 캐시도 새로) |
| 통신 | `lot.changed`, `equipment.changed` 발행 → SSE |
| 프론트 | 콘솔 [Track-in] 버튼(멱등 변이), 결과 표시(성공·사유 목록·409 새로고침 안내), 콘솔 옆 장비 상태 패널(`features/console/EquipmentPanel`) |
| 시험 | **동시성 시험 먼저 작성**: TC-EXE-005(50 LOT → 1 장비), 단위 TC-EXE-001~006, 같은 키 재생, 버튼 Vitest |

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
    class S10,S20,S30,S40,R45,S50,S60,S70 hl
```

Track-in은 모든 공정 단계의 공통 입구다. LOT를 '대기(WAIT)'에서 '작업 중(RUN)'으로, 장비를 STANDBY에서 PRODUCTIVE로 바꾼다. 한 장비에는 한 번에 LOT 하나 (배치 장비는 범위 밖, 기획서 4장).

## 와이어프레임 (UI/UX)

```
/console  (Track-in 단계)
┌ 작업 콘솔 ──────────────────────────────────┬ 장비 상태 (실시간) ─────┐
│ LOT-261214-004 · S20 열산화 · WAIT · v3      │ CLN-01  STANDBY  ●     │
│ 장비 FUR-01                                  │ FUR-01  STANDBY  ●     │ ← equipment.changed 로
│ 조건 ✔✔✔✔✔ –✔                                │ FUR-02  STANDBY  ●     │   즉시 PRODUCTIVE 로 바뀜
│               [ Track-in (Enter) ]           │ LIT-01  PRODUCTIVE ●   │
├──────────────────────────────────────────────┤ …                      │
│ ✔ 작업 시작: run #17 · 시도 1                 │                        │
│ ✘ (실패 시) 다른 LOT가 이미 FUR-01에 올라갔습니다 (EQUIPMENT_BUSY)     │
│ ⚠ (409) 다른 곳에서 먼저 처리했습니다 [새로고침]                       │
└──────────────────────────────────────────────┴────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
# 1) 시험부터
task test-concurrency ROUNDS=20          # 처음엔 실패해야 정상 (엔드포인트 없음)
# 2) 구현 후
task test-concurrency ROUNDS=1000        # PR에 결과 첨부
curl.exe -s -b "$env:TEMP\op.txt" -X POST localhost:8080/api/v1/lots/LOT-261214-004/track-in `
  -H "Idempotency-Key: $([guid]::NewGuid())" -d '{"equipment_id":"FUR-01","recipe":"oxide-demo-r1","expected_version":3}' | jq
```

## ERD

```mermaid
erDiagram
    equipment ||--o{ equipment_capability : "자격"
    lot ||--o{ lot_history : "이력"
    lot ||--o{ operation_run : "실행"
    equipment ||--o{ operation_run : "장비"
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
    equipment {
        text id PK
        text name
        text state "E10"
        int version
    }
    equipment_capability {
        text equipment_id PK, FK
        text process_code PK
    }
    operation_run {
        bigint id PK
        text lot_id FK
        text step_code
        int attempt
        text equipment_id FK
        bigint recipe_rev_id FK
        text status "RUNNING|COMPLETED|CLOSED|CANCELLED"
        text judgement
        timestamptz started_at
        timestamptz completed_at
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
    api_idempotency {
        text user_id PK
        text endpoint PK
        uuid key PK
        bytea body_sha256
        text status "IN_PROGRESS|DONE"
        int http_status
        jsonb response
    }
```

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/queries/execution.sql (추가)` | InsertRun, UpdateLotRunning, UpdateEquipmentState | DB |
| `internal/execution/{trackin.go,timer_repo.go}` | Track-in 서비스, 타이머 인터페이스(Noop) | 백엔드 |
| `internal/execution/handlers.go (추가)` | POST track-in | 백엔드 |
| `internal/masterdata/capability.go (수정)` | equipment.changed 무효화 등록 | 캐싱 |
| `internal/execution/invariants.go (추가)` | 불변식 2 (장비당 활성 run ≤1, PRODUCTIVE ⇔ 활성 run) | 시험 |
| `internal/platform/testkit/server.go` | StartServer: 시드된 httptest 서버 | 시험 |
| `test/concurrency/trackin_test.go` | TC-EXE-005 | 시험 |
| `web/src/features/console/{TrackInButton.tsx,EquipmentPanel.tsx}` | Track-in 버튼, 장비 상태 | 프론트 |
| `web/src/lib/eventInvalidation.ts (수정)` | equipment.changed → ['equipment'], ['work-context'] | 프론트 |
| `.github/workflows/ci.yml (수정)` | test-concurrency ROUNDS=50 추가 | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 요청·응답

```
POST /api/v1/lots/{lotId}/track-in   (OPERATOR, PRODUCTION_MANAGER)
{"equipment_id":"FUR-01","recipe":"oxide-demo-r1","expected_version":3,"step_code":"S20"}
201 {"run_id":17,"attempt":1,"lot":LotView}
422 TRACK_IN_REJECTED reasons[] / 409 VERSION_CONFLICT detail.current_version / 404 NOT_FOUND
```

### 알고리즘 (서비스)

```go
db.InTx(ctx, pool, func(tx pgx.Tx) error {
    lot := LockLot(tx, id)                                // 잠금 1: lot
    if lot.Version != req.ExpectedVersion { return VERSION_CONFLICT }
    route := masterdata.Route(lot.RouteRevID)             // 불변 캐시 OK (승인 개정)
    eq := LockEquipment(tx, req.EquipmentID)              // 잠금 2: equipment
    qualified := QueryCapability(tx, eq.ID, step.Process) // 캐시 아님! DB 직접
    timer := timers.LockActiveForArrival(tx, lot.ID, lot.StepCode) // 잠금 3 (지금 Noop)
    ev := EvaluateTrackIn(snapshot(lot, eq, qualified, route, timer, now))
    if len(ev.Reasons) > 0 { return rejected(ev) }        // 롤백 + 422
    run := InsertRun(tx, ..., RUNNING)
    UpdateLotRunning(tx, lot.ID, run.ID)                  // RUN, version+1
    UpdateEquipmentState(tx, eq.ID, "PRODUCTIVE")         // version+1
    timers.Stop(tx, timer, now)
    appendHistory(tx, lot', "LotTrackedIn", {run_id, equipment_id, recipe})
    audit.Write(tx, now, {"lot.track_in", ...})
    bus.Publish(tx, now, lot.changed); bus.Publish(tx, now, equipment.changed)
    return idempotency.Complete(ctx, tx, 201, res)
})
```

- 잠근 뒤 읽은 값으로만 판단. 고유 위반(`one_active_run_per_equipment`) → 422 `EQUIPMENT_BUSY`.
- attempt = `lot.attempt` (이동 시 계산되어 있음).

### TC-EXE-005 (먼저 작성, 빌드 태그 concurrency)

```
ROUNDS회: 새 DB+시드, LOT 50개 투입 후 PlaceLot(S20, WAIT),
          op01~op10 세션으로 50 고루틴 동시 Track-in(FUR-01, 서로 다른 키)
단언: 201 정확히 1, 나머지 49는 422에 EQUIPMENT_BUSY, AssertInvariants
실패 시 그 회차 lot·operation_run·equipment 덤프 출력
```

시험 서버 풀 크기 ≥ 60.

### 프론트

- `TrackInButton`: work-context의 recipe·version 사용, `useIdempotentMutation`. 422 → CheckList를 응답 reasons로 갱신, 409 → "다른 곳에서 먼저 처리했습니다" + work-context 다시 읽기.
- `EquipmentPanel`: `['equipment']` 쿼리, SSE로 무효화.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w04/W04-01-trackin.md`
- `- 요구사항: FR-EXE-01~05 / TC-EXE-001~006`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `internal/execution/routing/{resolve.go` (W03-02)
  - `internal/execution/next_preview.go` (W03-02)
  - `db/queries/lot.sql` (W03-02)
  - `web/src/features/lots/{LotDetailPage.tsx` (W03-02)
  - `web/src/components/RouteFlow.tsx` (W03-02)
- 후속 작업(W05-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- Track-out (W05-01)
- Track-in 취소 (C안 제외)
- Q-time 판정 (W07)

## 수용 기준

- [ ] **TC-EXE-005 ROUNDS=1000 통과** (PR에 출력)
- [ ] TC-EXE-001~004·006 API 시험
- [ ] 성공 시 run·이력·감사·outbox 각 1, SSE로 lot.changed·equipment.changed 수신
- [ ] 같은 키 재전송 → 같은 201, run 1개
- [ ] QUALITY_APPROVER → 403
- [ ] 화면: 두 브라우저 같은 장비 동시 Track-in → 한쪽 성공, 한쪽 사유 표시, 장비 패널 즉시 PRODUCTIVE

## 확인 명령

```powershell
task gen lint test test-web check-headers
task test-concurrency ROUNDS=1000
```

## 주의할 점

- LOT 먼저, 장비 나중. 반대면 Track-out과 교착한다.
- 자격 확인에 W03-01의 캐시를 쓰지 않는다 — 판정은 DB만.
- 1,000회 중 1회 실패도 결함이다.

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w04/W04-01-trackin.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w04-01-trackin
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W04-01] Track-in 실행 슬라이스 ★ (잠금 순서·동시성·장비 실시간 상태)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
