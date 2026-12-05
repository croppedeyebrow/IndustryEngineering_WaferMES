<!--
파일: docs/ai-tasks/w03/W03-01-console-preview.md
목적: [W03-01] 작업 콘솔 미리보기 슬라이스 (스캔·조건 판정기·장비 자격 캐시) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w03/README.md — 3주차 개요
  - docs/ai-tasks/w02/W02-02-lot-start.md — 선행 작업
  - docs/ai-tasks/w03/W03-02-lot-detail.md — 후속 작업
  - 요구사항: FR-EXE-01, FR-EXE-04 / TC-EXE-001~004 (판정기)
-->

# [W03-01] 작업 콘솔 미리보기 슬라이스 (스캔·조건 판정기·장비 자격 캐시)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w03-01-console-preview` |
| 주차 | 3주차 (12/21 ~ 12/27) — 작업 콘솔 미리보기·LOT 상세 |
| 계획 시간 | 6h |
| 선행 작업 (master 병합 필요) | [W02-02](../w02/W02-02-lot-start.md) `feat/w02-02-lot-start` |
| 관련 요구사항·시험 | FR-EXE-01, FR-EXE-04 / TC-EXE-001~004 (판정기) |

## 목표

작업자가 LOT와 장비를 스캔하면 Track-in 5조건 체크 목록이 보인다. 판정 로직은 DB 없이 시험 가능한 순수 함수로 만들고, 다음 작업의 실제 Track-in이 그대로 재사용한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0005_run`: `operation_run`(장비당 활성 1개 부분 고유 인덱스), `equipment_event_seen` — 이번엔 조회만, 쓰기는 W04-01 |
| 백엔드 | `execution.EvaluateTrackIn`(순수), `GET /api/v1/lots/{lotId}/work-context`, `GET /api/v1/lots/{lotId}/track-in-check?equipmentId=` |
| 캐싱 | `capability:{equipment_id}` 60초 캐시 (미리보기 전용 — 실제 Track-in은 캐시를 읽지 않음) |
| 통신 | REST 조회만 |
| 프론트 | `features/console/ConsolePage`: 스캔 입력(LOT→장비 포커스 이동), LOT 카드, 조건 체크 목록(`components/CheckList`) |
| 시험 | 판정기 조합 전수·Q-time 경계, work-context 자격 장비만, 불변식 2 등록, CheckList Vitest |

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
    class S20 hl
```

예시는 S20(열산화): 작업자가 FUR-02를 스캔하면 '자격 없음', FUR-01이면 통과. 실제 팹에서 Track-in 직전에 MES가 하는 확인(공정·장비 자격·레시피·대기 한도·보류)을 화면에 그대로 보여준다.

## 와이어프레임 (UI/UX)

```
/console   (작업자)
┌ 작업 콘솔 ── op01 ───────────────────────────────────────────┐
│ LOT  [ LOT-261214-004  ▌]     장비 [ FUR-02        ▌]        │  ← 스캐너 입력 (Enter로 다음 칸)
├──────────────────────────────────────────────────────────────┤
│ LOT-261214-004 · S20 열산화 · WAIT · v3   레시피 oxide-demo-r1 │
├ Track-in 조건 (미리보기) ─────────────────────────────────────┤
│ ✔ 공정 일치        S20                                         │
│ ✔ LOT 대기 상태    WAIT                                        │
│ ✘ 장비 자격        FUR-02는 S20(열산화) 자격이 없습니다  문의: 생산 관리자 │
│ ✔ 장비 상태        STANDBY                                     │
│ ✔ 레시피           oxide-demo-r1                               │
│ – Q-time           (W07-01부터 표시)                           │
│ ✔ 보류             없음                                        │
├──────────────────────────────────────────────────────────────┤
│ 자격 장비: FUR-01 (STANDBY)              [Track-in] (W04-01)   │
└──────────────────────────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
go test ./internal/execution/ -run EvaluateTrackIn -v      # DB 없이 빠르게
curl.exe -s -b "$env:TEMP\op.txt" "localhost:8080/api/v1/lots/LOT-261214-004/track-in-check?equipmentId=FUR-02" | jq
```

## ERD

```mermaid
erDiagram
    equipment ||--o{ equipment_capability : "자격"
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
    equipment_event_seen {
        text source_id PK
        text event_id PK
        timestamptz received_at
    }
```

이번 작업에서 **새로 만드는 테이블**: `operation_run`, `equipment_event_seen` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0005_run.up.sql / .down.sql` | operation_run, equipment_event_seen | DB |
| `db/queries/execution.sql` | LockLot·LockEquipment(다음 작업용), 장비·자격 조회 | DB |
| `internal/execution/{trackin_eval.go,reasons.go}` | 판정기, 사유 메시지 | 백엔드 |
| `internal/execution/work_context.go` | 작업 정보·미리보기 API | 백엔드 |
| `internal/masterdata/capability.go` | 장비 자격 캐시 | 캐싱 |
| `web/src/features/console/{ConsolePage.tsx,ScanInput.tsx,api.ts}` | 작업 콘솔 | 프론트 |
| `web/src/components/CheckList.tsx (+ .test.tsx)` | 조건 체크 목록 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 판정기

```go
type TimerSnapshot struct{ Status string; ExpireAt time.Time }
type TrackInSnapshot struct {
    LotState, LotStep string; LotOnHold bool; RequestedStep string
    EquipmentID, EquipmentState string; Qualified bool
    RouteRecipe, RequestedRecipe string; Timer *TimerSnapshot; Now time.Time
    StepName string // 메시지용
}
type Evaluation struct{ Checks []Check; Reasons []apperr.Reason; QTimeExceeded bool }
type Check struct{ Code, Label, Status string; Message string } // Status: OK|FAIL|SKIP (화면 체크 목록용)
func EvaluateTrackIn(s TrackInSnapshot) Evaluation
```

| 순서 | 조건 | 사유 | 안내 |
|---|---|---|---|
| 1 | RequestedStep≠"" && ≠LotStep | STEP_MISMATCH | OPERATOR |
| 2 | LotState≠WAIT | LOT_NOT_WAITING | OPERATOR |
| 3 | !Qualified | EQUIPMENT_NOT_QUALIFIED | PRODUCTION_MANAGER |
| 4 | 장비 PRODUCTIVE / 그 외 비가동 | EQUIPMENT_BUSY / EQUIPMENT_DOWN | OPERATOR / PRODUCTION_MANAGER |
| 5 | RequestedRecipe≠RouteRecipe | RECIPE_MISMATCH | MASTERDATA_ADMIN |
| 6 | Timer ACTIVE && Now ≥ ExpireAt | QTIME_EXCEEDED | QUALITY_APPROVER |
| 7 | LotOnHold | LOT_ON_HOLD | QUALITY_APPROVER |

- 첫 위반에서 멈추지 않고 전부 모은다. `Now == ExpireAt`은 초과(기획서 4장).

### API

- `GET /lots/{id}/work-context` (모든 역할):
  `{lot: LotView, step: {code,name,recipe,evidence,needs_material,sample_slots,specs}, qualified_equipment: [{id,state}], current_run: null}`
- `GET /lots/{id}/track-in-check?equipmentId=&recipe=` (OPERATOR, PRODUCTION_MANAGER): 잠금 없이 스냅샷을 만들어 `Evaluation` 반환. 응답에 `"preview": true` — **판정이 아님**을 명시.
- 자격 확인은 `capability:{equipment_id}` 캐시 사용 (미리보기만).

### 프론트

- 스캐너는 문자열+Enter. LOT 칸 Enter → work-context 조회 → 장비 칸 포커스. 장비 칸 Enter → track-in-check.
- 존재하지 않는 LOT·장비 → 404를 "등록되지 않은 LOT입니다"로 표시.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w03/W03-01-console-preview.md`
- `- 요구사항: FR-EXE-01, FR-EXE-04 / TC-EXE-001~004 (판정기)`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `db/migrations/0004_lot.up.sql` (W02-02)
  - `db/queries/{idempotency.sql` (W02-02)
  - `internal/platform/idempotency/{middleware.go` (W02-02)
  - `internal/platform/audit/audit.go` (W02-02)
  - `internal/platform/bus/{publish.go` (W02-02)
  - `internal/platform/cache/onevent.go` (W02-02)
  - `internal/execution/{service.go` (W02-02)
  - `internal/execution/invariants.go` (W02-02)
  - `internal/platform/testkit/place.go` (W02-02)
  - `web/src/lib/{idempotency.ts` (W02-02)
- 후속 작업(W03-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- Track-in 쓰기 (W04-01)
- Q-time 타이머 실제 값 (W07-01 — 지금은 Timer=nil)

## 수용 기준

- [ ] 판정기: 각 조건 단독 위반 → 해당 코드 (TC-EXE-001~003), 위반 플래그 조합 전수 → 코드 집합·순서 일치 (TC-EXE-004), Q-time 경계 3점
- [ ] work-context의 S20 자격 장비 = FUR-01만
- [ ] track-in-check FUR-02 → EQUIPMENT_NOT_QUALIFIED
- [ ] operation_run에 같은 장비 RUNNING 두 개 → 고유 위반
- [ ] 화면: 스캔 → 체크 목록, CheckList Vitest

## 확인 명령

```powershell
task gen lint test test-web check-headers
```

## 주의할 점

- 캐시된 자격 정보로 실제 Track-in을 판정하면 안 된다 — 함수 이름이나 주석에 '미리보기 전용'을 남긴다.

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w03/W03-01-console-preview.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w03-01-console-preview
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W03-01] 작업 콘솔 미리보기 슬라이스 (스캔·조건 판정기·장비 자격 캐시)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
