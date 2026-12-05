<!--
파일: docs/ai-tasks/w05/W05-01-trackout.md
목적: [W05-01] 장비 완료·Track-out 슬라이스 (가상 장비·완료 이벤트·다음 공정 이동) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w05/README.md — 5주차 개요
  - docs/ai-tasks/w04/W04-01-trackin.md — 선행 작업
  - docs/ai-tasks/w05/W05-02-measurement.md — 후속 작업
  - 요구사항: FR-EXE-06, FR-EXE-08, FR-EXE-09 / TC-EXE-009
-->

# [W05-01] 장비 완료·Track-out 슬라이스 (가상 장비·완료 이벤트·다음 공정 이동)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w05-01-trackout` |
| 주차 | 5주차 (01/04 ~ 01/10) — 장비 완료·Track-out·계측 |
| 계획 시간 | 9h |
| 선행 작업 (master 병합 필요) | [W04-01](../w04/W04-01-trackin.md) `feat/w04-01-trackin` |
| 관련 요구사항·시험 | FR-EXE-06, FR-EXE-08, FR-EXE-09 / TC-EXE-009 |

## 목표

가상 장비가 처리 시간 뒤 완료를 보고하면 콘솔에 즉시 '완료'가 뜨고, 작업자가 Track-out하면 해석기로 정한 다음 공정으로 LOT가 이동한다. LOT 하나가 화면 조작으로 끝까지 간다 (계측 단계는 W05-02 전까지 작업자 확인만).

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | run COMPLETED·CLOSED 갱신, `equipment_event_seen` 중복 방지, LOT 이동 쿼리 |
| 백엔드 | `TrackOut` 서비스, `POST /lots/{id}/track-out`, `POST /internal/v1/equipment-events`, `GET /internal/v1/equipment/{id}/active-run`, `Judge`(스텁)·`HoldOpener`(W06-01 전 미사용) 인터페이스 |
| 캐싱 | 없음 — 이동 판정은 DB만 (route 캐시는 불변이라 사용) |
| 통신 | 장비→MES 내부 REST(서비스 토큰), `lot.changed`·`equipment.changed` 발행 |
| 프론트 | 콘솔 RUN 상태 화면: 장비 완료 표시(실시간), 작업자 확인 체크, [Track-out], 결과(다음 공정) |
| 시험 | TC-EXE-009(동시 Track-out), S10→완료 전체 흐름, 이벤트 중복, 완료 증거 없음, 시뮬레이터 pytest |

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
    class S10,S20,S40,R45,S60 hl
```

SIMULATOR 증거 단계(S10·S20·S40·R45·S60)는 장비의 완료 보고가 있어야 Track-out된다. 실제 팹에서 장비 'Process Complete' 신호 없이 LOT를 빼지 않는 것과 같다. 계측 단계(S30·S50·S70)는 작업자 확인 + 계측값(W05-02).

## 와이어프레임 (UI/UX)

```
/console  (RUN 상태)
┌ LOT-261214-004 · S20 열산화 · RUN · run #17 · FUR-01 ─────────────────┐
│ 장비 상태:  ⏳ 처리 중 (시작 09:20, 예상 2시간)                          │
│            ✔ 장비 완료 보고 09:22 (sim-01)        ← SSE로 즉시 바뀜      │
├───────────────────────────────────────────────────────────────────────┤
│ (계측 단계면) ☐ 작업 완료를 확인했습니다                               │
│                         [ Track-out (Enter) ]                          │
├───────────────────────────────────────────────────────────────────────┤
│ ✔ 완료 → 다음 공정 S30 두께 계측 (WAIT)                                │
│ ✘ 장비 완료 보고가 없습니다 (EQUIPMENT_COMPLETION_MISSING)             │
└───────────────────────────────────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
$env:SIM_TOKEN = "<seed가 출력한 sim-01 토큰>"
python -m sim.mvp0 --base-url http://localhost:8080 --token $env:SIM_TOKEN --speed 600 `
  --equipment CLN-01,FUR-01,LIT-01,LIT-02,ASH-01,ETC-01
task test-concurrency ROUNDS=200
cd sim && python -m pytest -q
```

## ERD

```mermaid
erDiagram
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
    equipment {
        text id PK
        text name
        text state "E10"
        int version
    }
    equipment_event_seen {
        text source_id PK
        text event_id PK
        timestamptz received_at
    }
    service_token {
        text id PK
        bytea token_hash UK
        text_arr roles
        boolean active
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
```

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/queries/execution.sql (추가)` | CompleteRun, CloseRun, MoveLot, CompleteLot, InsertEventSeen | DB |
| `internal/execution/{trackout.go,judge.go,events.go}` | Track-out, 판정 인터페이스, 장비 이벤트 | 백엔드 |
| `internal/execution/handlers.go, internal/app/internal_handlers.go (추가)` | track-out, equipment-events, active-run | 백엔드 |
| `test/concurrency/trackout_test.go` | TC-EXE-009 | 시험 |
| `sim/mvp0/{__main__.py,client.py,runner.py,equipment.json}` | 가상 장비 | 통신 |
| `sim/tests/test_runner.py` | 시뮬레이터 시험 | 시험 |
| `web/src/features/console/{RunPanel.tsx,TrackOutButton.tsx}` | RUN 화면 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### Track-out

```
POST /api/v1/lots/{lotId}/track-out  (OPERATOR, PRODUCTION_MANAGER)
{"run_id":17,"expected_version":4,"operator_confirmed":true,"measurements":[],"material":null}
200 {"judgement":"PASS","decision":{"kind":"NORMAL","to":"S30"},"lot":LotView}
```

1. LOT 잠금 → 버전 → `state=RUN` 아니면 `LOT_NOT_RUNNING` → `current_run_id≠run_id`면 `RUN_MISMATCH`.
2. 장비 잠금 (lot → equipment).
3. 완료 증거: SIMULATOR → run.status=COMPLETED 필요, OPERATOR → operator_confirmed=true 필요. 아니면 422 `EQUIPMENT_COMPLETION_MISSING`.
4. `Judge(step, req)` (W05-02 전까지 PASS) → `routing.Resolve`.
5. NORMAL·REWORK: step=To, WAIT, `attempt = (그 LOT·그 단계 run 수)+1`, rework_count+=delta, arrived_at. HOLD: WAIT_DECISION, resume_step_code, `HoldOpener.Open` (W06-01). END: COMPLETED, step NULL. **이미 on_hold인 LOT**: 판정과 무관하게 WAIT_DECISION, resume = 원래 갈 곳.
6. run CLOSED+judgement, 장비 STANDBY, current_run_id NULL, version+1, 이력 `LotTrackedOut` + `LotMoved|LotReworked|LotCompleted|LotWaitingDecision`, 감사, Publish(lot.changed, equipment.changed), Complete(200).

### 장비 이벤트 (서비스 토큰, EQUIPMENT_SERVICE)

```
POST /internal/v1/equipment-events
{"event_id":"sim-FUR-01-17-completed","source_id":"sim-01","equipment_id":"FUR-01","run_id":17,"outcome":"COMPLETED","occurred_at":"..."}
→ 200 {"status":"applied"|"duplicate"}
GET /internal/v1/equipment/{equipmentId}/active-run → 200 {run_id, lot_id, step_code, recipe, status, started_at} | 204
```

- event_seen INSERT 충돌 → duplicate. **잠금은 run.lot_id로 lot 먼저** → run 갱신(RUNNING→COMPLETED) → 이력 `EquipmentCompleted` → Publish(lot.changed).

### 가상 장비 (Python, 표준 라이브러리만)

- 장비별 스레드, 2초 폴링 active-run, RUNNING을 보면 `처리분/speed` 뒤 완료 보고. event_id `sim-{eq}-{run}-completed`(결정적), 실패 시 1·2·4·8·16초 재시도.
- `equipment.json`은 `_meta` 키(헤더 정보) + 장비→처리분. `_`로 시작하는 키 무시.

### TC-EXE-009

LOT 1개 Track-in → 완료 이벤트 → 같은 LOT Track-out 2개 동시(다른 키, 같은 version) → 200 하나, 나머지 409/422, LotTrackedOut 1건.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w05/W05-01-trackout.md`
- `- 요구사항: FR-EXE-06, FR-EXE-08, FR-EXE-09 / TC-EXE-009`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `db/queries/execution.sql` (W04-01)
  - `internal/execution/{trackin.go` (W04-01)
  - `internal/execution/handlers.go` (W04-01)
  - `internal/masterdata/capability.go` (W04-01)
  - `internal/execution/invariants.go` (W04-01)
  - `internal/platform/testkit/server.go` (W04-01)
  - `test/concurrency/trackin_test.go` (W04-01)
  - `web/src/features/console/{TrackInButton.tsx` (W04-01)
  - `web/src/lib/eventInvalidation.ts` (W04-01)
  - `.github/workflows/ci.yml` (W04-01)
- 후속 작업(W05-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 계측값 입력·판정 (W05-02)
- 보류 생성 (W06-01)
- 자재 (W08-01)
- FabSim·ESP32 (V1)

## 수용 기준

- [ ] TC-EXE-009 ROUNDS=200
- [ ] 시험: LOT가 S10→S70→COMPLETED (계측 단계 operator_confirmed)
- [ ] 완료 이벤트 없이 SIMULATOR 단계 Track-out → 422
- [ ] 같은 event_id 두 번 → duplicate
- [ ] 화면: 시뮬레이터 실행 중 콘솔에 '장비 완료' 자동 표시, Track-out 후 다음 공정
- [ ] `pytest sim/` 통과

## 확인 명령

```powershell
task gen lint test test-web check-headers
task test-concurrency ROUNDS=200
cd sim && python -m pytest -q
```

## 주의할 점

- 이벤트 처리도 lot을 먼저 잠근다 (run→lot 순서로 잠그면 Track-out과 교착).
- 토큰은 `.env`에, 저장소에 커밋하지 않는다.

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w05/W05-01-trackout.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w05-01-trackout
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W05-01] 장비 완료·Track-out 슬라이스 (가상 장비·완료 이벤트·다음 공정 이동)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
