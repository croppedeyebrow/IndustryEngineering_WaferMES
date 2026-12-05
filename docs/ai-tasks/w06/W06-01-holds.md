<!--
파일: docs/ai-tasks/w06/W06-01-holds.md
목적: [W06-01] 보류·보류함 슬라이스 (보류 생성·다중 보류·실시간 보류함) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w06/README.md — 6주차 개요
  - docs/ai-tasks/w05/W05-02-measurement.md — 선행 작업
  - docs/ai-tasks/w06/W06-02-hold-decision.md — 후속 작업
  - 요구사항: FR-HLD-01 / TC-HLD-001
-->

# [W06-01] 보류·보류함 슬라이스 (보류 생성·다중 보류·실시간 보류함)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w06-01-holds` |
| 주차 | 6주차 (01/11 ~ 01/17) — 보류·결정·장애 복구 |
| 계획 시간 | 6h |
| 선행 작업 (master 병합 필요) | [W05-02](../w05/W05-02-measurement.md) `feat/w05-02-measurement` |
| 관련 요구사항·시험 | FR-HLD-01 / TC-HLD-001 |

## 목표

계측 불합격·검사 결함·수동 조치로 보류가 생기고, 품질 담당자의 보류함에 실시간으로 나타난다. 보류가 하나라도 열려 있으면 LOT는 진행할 수 없다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0007_hold`: `quality_hold`(사유별 열린 보류 1개 부분 고유), `quality_decision`(추가 전용) |
| 백엔드 | `quality.Service.OpenHold`(HoldOpener 구현), `POST /lots/{id}/holds`(수동), `GET /holds`, `GET /holds/{id}` |
| 캐싱 | 없음 — 보류는 판정 입력이므로 캐시하지 않는다 |
| 통신 | `hold.changed` 발행, lot.changed와 함께 |
| 프론트 | `features/holds/HoldsPage`(목록·상세 패널), LOT 상세 [수동 보류] 버튼, 목록·상세에 보류 배지 |
| 시험 | S30 불합격 → 보류, 다중 보류, 같은 사유 중복 1건, RUN 중 수동 보류 → Track-out 결과 WAIT_DECISION, 불변식 3, HoldsPage Vitest |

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
    class HOLD,S30,S50,S70 hl
```

보류는 공정 단계가 아니라 LOT에 걸리는 품질 조치다. LOT는 판정한 단계 뒤 '결정 대기(WAIT_DECISION)'에 서고, 해제 시 `resume_step_code`(원래 갈 곳)로 간다.

## 와이어프레임 (UI/UX)

```
/holds   (품질 승인자)
┌ 보류함 · 열림 3 ────────────────────────┬ 보류 #3 · THK_OOS ────────────────────┐
│ ● #3 LOT-…-004  THK_OOS   S30  12분 전  │ LOT-…-004 · S30 두께 계측 · 결정 대기    │
│   #2 LOT-…-001  MANUAL    S20  1시간 전 │ 원인: run #21 · 슬롯 13 = 106.1 nm      │
│   #1 LOT-…-009  DEFECT    S70  2시간 전 │ 규격 95.0 ~ 105.0                       │
│                                        │ 해제하면 → S40 포토                      │
│ (새 보류는 SSE로 맨 위에 추가)          │ [결정 입력] (W06-02)                     │
└────────────────────────────────────────┴─────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
curl.exe -s -b "$env:TEMP\qa.txt" "localhost:8080/api/v1/holds?status=OPEN" | jq '.holds[] | {hold_id, lot_id, reason_code}'
curl.exe -s -b "$env:TEMP\op.txt" -X POST localhost:8080/api/v1/lots/$LOT/holds -H "Idempotency-Key: $([guid]::NewGuid())" `
  -d '{"reason_code":"MANUAL","comment":"웨이퍼 파손 의심"}'
```

## ERD

```mermaid
erDiagram
    lot ||--o{ operation_run : "실행"
    lot ||--o{ quality_hold : "보류"
    operation_run ||--o{ quality_hold : "원인 실행"
    quality_hold ||--o{ quality_decision : "결정"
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
    quality_hold {
        bigint id PK
        text lot_id FK
        text reason_code
        bigint source_run_id FK
        text status "OPEN|RESOLVED"
        int version
        timestamptz opened_at
    }
    quality_decision {
        bigint id PK
        bigint hold_id FK
        text decision "RECHECK|RELEASE|REWORK|REJECT"
        text comment
        jsonb evidence
        text to_step_code
        text decided_by
    }
```

이번 작업에서 **새로 만드는 테이블**: `quality_hold`, `quality_decision` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0007_hold.up.sql / .down.sql` | 보류·결정 | DB |
| `db/queries/hold.sql` | 보류 생성·조회 | DB |
| `internal/quality/{hold.go,hold_handlers.go}` | OpenHold, 보류 API | 백엔드 |
| `internal/quality/invariants.go` | 불변식 3 | 시험 |
| `web/src/features/holds/{HoldsPage.tsx,HoldDetail.tsx,api.ts}` | 보류함 | 프론트 |
| `web/src/features/lots/ManualHoldButton.tsx` | 수동 보류 | 프론트 |
| `web/src/lib/eventInvalidation.ts (수정)` | hold.changed → ['holds'], ['lot', id] | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

- 부분 고유: `(lot_id, reason_code) WHERE status='OPEN' AND reason_code<>'MANUAL'` (MANUAL은 여러 건).
- `OpenHold(ctx, tx, lot, reason, sourceRunID, comment, at) (holdID, created, err)` — **호출자가 lot을 이미 잠근 상태**. 충돌이면 기존 OPEN 반환. created면 on_hold=true, version+1, 이력 `QualityHoldOpened`, 감사, Publish(hold.changed, lot.changed).
- Track-out의 HOLD 결정이 이제 실제로 동작 (S30 FAIL THK_OOS, S50 한도 REWORK_LIMIT, S70 FAIL DEFECT).
- 수동 보류 (OPERATOR, PRODUCTION_MANAGER, QUALITY_APPROVER): WAIT LOT는 state 그대로 on_hold만, RUN LOT는 Track-out 결과가 WAIT_DECISION.
- `GET /holds?status=OPEN` → `{holds:[{hold_id, lot_id, reason_code, status, version, opened_at, lot: LotView, source_run:{run_id, step_code}, resume_to}]}`. `GET /holds/{id}`는 원인 run의 계측값 포함.
- 불변식 3: `lot.on_hold = (OPEN 보류 수 > 0)`.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w06/W06-01-holds.md`
- `- 요구사항: FR-HLD-01 / TC-HLD-001`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `db/migrations/0006_measurement.up.sql` (W05-02)
  - `db/queries/measurement.sql` (W05-02)
  - `internal/quality/{judge.go` (W05-02)
  - `internal/execution/judge.go` (W05-02)
  - `web/src/features/console/MeasurementTable.tsx` (W05-02)
- 후속 작업(W06-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 보류 결정 (W06-02)
- Q-time 보류 (W07-01)

## 수용 기준

- [ ] S30 FAIL → 보류 THK_OOS, WAIT_DECISION, resume S40
- [ ] TC-HLD-001 보류 2건 중 1건만 닫힘(SQL) → 여전히 on_hold, Track-in LOT_ON_HOLD
- [ ] 같은 사유 두 번 → 1건
- [ ] RUN 중 수동 보류 → Track-out 결과 WAIT_DECISION
- [ ] 화면: 다른 브라우저에서 불합격 → 보류함에 즉시 표시

## 확인 명령

```powershell
task gen lint test test-web check-headers
```

## 주의할 점

- 보류 행 잠금은 잠금 순서의 마지막.

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w06/W06-01-holds.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w06-01-holds
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W06-01] 보류·보류함 슬라이스 (보류 생성·다중 보류·실시간 보류함)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
