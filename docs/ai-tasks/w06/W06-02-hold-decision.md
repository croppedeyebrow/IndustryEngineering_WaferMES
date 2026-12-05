<!--
파일: docs/ai-tasks/w06/W06-02-hold-decision.md
목적: [W06-02] 보류 결정 슬라이스 (재검·해제·재작업·불합격·동시 결정) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w06/README.md — 6주차 개요
  - docs/ai-tasks/w06/W06-01-holds.md — 선행 작업
  - docs/ai-tasks/w06/W06-03-resilience.md — 후속 작업
  - 요구사항: FR-HLD-02~04 / TC-HLD-002, TC-HLD-003
-->

# [W06-02] 보류 결정 슬라이스 (재검·해제·재작업·불합격·동시 결정)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w06-02-hold-decision` |
| 주차 | 6주차 (01/11 ~ 01/17) — 보류·결정·장애 복구 |
| 계획 시간 | 5h |
| 선행 작업 (master 병합 필요) | [W06-01](../w06/W06-01-holds.md) `feat/w06-01-holds` |
| 관련 요구사항·시험 | FR-HLD-02~04 / TC-HLD-002, TC-HLD-003 |

## 목표

품질 담당자가 보류함에서 근거(계측·실행)를 고르고 코멘트를 남겨 결정한다. 두 사람이 동시에 결정하면 한 명만 성공하고, 다른 사람 화면은 최신 내용을 다시 보여준다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | quality_decision INSERT, hold RESOLVED, LOT 이동 |
| 백엔드 | `quality.Service.Decide`, `POST /api/v1/holds/{holdId}/decisions` |
| 캐싱 | 없음 — 판정 |
| 통신 | `hold.changed`, `lot.changed` |
| 프론트 | `features/holds/DecisionForm`: 결정 종류, 근거 체크박스, 코멘트, 재작업 도착 공정, 409 처리 |
| 시험 | 근거 없음 422, 동시 결정 1건(TC-HLD-003, concurrency), 결정별 LOT 위치, DecisionForm Vitest |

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
    class HOLD,S40,S60,DONE hl
```

결정이 LOT의 다음 위치를 정한다: RELEASE → resume(예: S30 보류 → S40), REWORK → 지정 공정, REJECT → 폐기(SCRAPPED), RECHECK → 보류 유지.

## 와이어프레임 (UI/UX)

```
보류 #3 결정 입력 (HoldsPage 오른쪽)
┌ 결정 ──────────────────────────────────────────────┐
│ ( ) 재검   (•) 해제   ( ) 재작업 [도착 ▾]   ( ) 불합격 │
│ 근거  ☑ 계측 run #21 (슬롯 13 = 106.1)             │
│       ☐ 실행 run #20 (S20 열산화)                   │
│ 코멘트 [ 재측정 결과 정상, 계측기 오차로 판단      ] │
│ 해제하면 LOT는 S40 포토로 이동합니다                 │
│                              [ 결정 저장 ]          │
│ ⚠ 다른 담당자가 먼저 결정했습니다. 최신 내용을 불러왔습니다. │ ← 409
└────────────────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
curl.exe -s -b "$env:TEMP\qa.txt" -X POST localhost:8080/api/v1/holds/3/decisions -H "Idempotency-Key: $([guid]::NewGuid())" `
  -d '{"decision":"RELEASE","expected_hold_version":1,"comment":"재측정 정상","evidence":[{"type":"measurement","id":81}]}' | jq
task test-concurrency ROUNDS=100      # TC-HLD-003
```

## ERD

```mermaid
erDiagram
    lot ||--o{ operation_run : "실행"
    operation_run ||--o{ measurement : "계측"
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
    measurement {
        bigint id PK
        bigint run_id FK
        text wafer_id FK
        smallint slot
        text item
        numeric value
        boolean in_spec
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
```

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/queries/hold.sql (추가)` | LockHold, ResolveHold, InsertDecision | DB |
| `internal/quality/decide.go (+ _test.go)` | 결정 서비스 | 백엔드 |
| `test/concurrency/decision_test.go` | TC-HLD-003 | 시험 |
| `web/src/features/holds/DecisionForm.tsx (+ .test.tsx)` | 결정 폼 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

```
{"decision":"RELEASE|RECHECK|REWORK|REJECT","expected_hold_version":1,"comment":"...",
 "evidence":[{"type":"measurement|run","id":81}],"to_step_code":null}
```

- 코멘트 + 근거 1개 이상, 근거가 그 LOT 것 → 아니면 422 `EVIDENCE_REQUIRED`.
- 잠금: hold.lot_id 조회 → **lot 잠금 → hold 잠금**. version 불일치·이미 RESOLVED → 409 `VERSION_CONFLICT`.

| 결정 | 보류 | LOT |
|---|---|---|
| RECHECK | OPEN, version+1 | 그대로, 이력 `HoldRecheckRequested` |
| RELEASE | RESOLVED | 남은 OPEN 없으면 on_hold=false. WAIT_DECISION이면 resume로 이동 (""이면 COMPLETED) |
| REWORK | RESOLVED | to_step 필수, 현재 이하 seq이거나 rework_only 단계만 → 아니면 422 `REWORK_TARGET_INVALID`. to_step WAIT |
| REJECT | 이 보류 + 같은 LOT의 OPEN 보류 전부 RESOLVED | RUN이면 422 `LOT_NOT_WAITING`, 아니면 SCRAPPED |

- 결정 1건 = quality_decision 1행 + 이력 + 감사 + Publish(hold.changed, lot.changed).
- QTIME_EXCEEDED 보류 규칙은 W07-02에서 추가.
- 화면: 근거 후보는 `GET /holds/{id}`의 원인 run·계측. 409면 hold 쿼리 다시 읽고 폼 유지.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w06/W06-02-hold-decision.md`
- `- 요구사항: FR-HLD-02~04 / TC-HLD-002, TC-HLD-003`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `db/migrations/0007_hold.up.sql` (W06-01)
  - `db/queries/hold.sql` (W06-01)
  - `internal/quality/{hold.go` (W06-01)
  - `internal/quality/invariants.go` (W06-01)
  - `web/src/features/holds/{HoldsPage.tsx` (W06-01)
  - `web/src/features/lots/ManualHoldButton.tsx` (W06-01)
  - `web/src/lib/eventInvalidation.ts` (W06-01)
- 후속 작업(W06-03)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 재검 작업 자동 생성 (심화)
- 결정 취소

## 수용 기준

- [ ] TC-HLD-002 근거 없이 → 422
- [ ] TC-HLD-003 qa01·qa02 동시 → 1 성공, 1 409 (ROUNDS=100)
- [ ] S30 보류 RELEASE → S40 WAIT
- [ ] S70 DEFECT RELEASE → COMPLETED
- [ ] REJECT → SCRAPPED, 이후 Track-in 거절
- [ ] 작업자 세션 → 403
- [ ] 화면: 두 브라우저 동시 결정 → 한쪽 409 안내

## 확인 명령

```powershell
task gen lint test test-web check-headers
task test-concurrency ROUNDS=100
```

## 주의할 점

- 결정도 lot을 먼저 잠근다.

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w06/W06-02-hold-decision.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w06-02-hold-decision
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W06-02] 보류 결정 슬라이스 (재검·해제·재작업·불합격·동시 결정)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
