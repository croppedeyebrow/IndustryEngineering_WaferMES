<!--
파일: docs/ai-tasks/w07/W07-03-photo-rework.md
목적: [W07-03] 포토 재작업 슬라이스 (재작업 경로·횟수·화면 표시) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w07/README.md — 7주차 개요
  - docs/ai-tasks/w07/W07-02-qtime-guard-reclean.md — 선행 작업
  - docs/ai-tasks/w08/W08-01-material.md — 후속 작업
  - 요구사항: FR-RW-01~03 / TC-RW-001~003, 시나리오 ③
-->

# [W07-03] 포토 재작업 슬라이스 (재작업 경로·횟수·화면 표시)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w07-03-photo-rework` |
| 주차 | 7주차 (01/18 ~ 01/24) — Q-time 이중 방어·재작업 |
| 계획 시간 | 3h |
| 선행 작업 (master 병합 필요) | [W07-02](../w07/W07-02-qtime-guard-reclean.md) `feat/w07-02-qtime-guard-reclean` |
| 관련 요구사항·시험 | FR-RW-01~03 / TC-RW-001~003, 시나리오 ③ |

## 목표

포토 계측 불합격 1·2회째는 감광막 제거(R45) 후 포토를 다시 하고, 3회째는 보류한다. LOT 상세와 콘솔에 재작업 횟수와 경로가 보이고, 이력은 끊기지 않는다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | 새 테이블 없음 — rework_count, run.attempt |
| 백엔드 | `LotReworked` 이력 payload(실패 슬롯), 재작업 끝-끝 확인 |
| 캐싱 | 없음 |
| 통신 | `lot.changed` |
| 프론트 | LOT 상세 RouteFlow에 재작업 경로 강조(R45 화살표)·'재작업 1/2' 배지, 콘솔 S50 불합격 결과에 '재작업 경로로 이동' 안내 |
| 시험 | TC-RW-001~003, attempt 1·2·3 고유, 이력 Track-in/out 쌍, 화면 Vitest |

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
    class S40,S50,R45,HOLD hl
```

포토 공정은 감광막을 벗겨내고(STRIP) 다시 할 수 있는 거의 유일한 공정이다. 그래서 재작업 루프가 S50→R45→S40으로 존재하고, 무한 반복을 막으려 한도(2회)를 둔다.

## 와이어프레임 (UI/UX)

```
/lots/LOT-…-004
│ 재작업 2/2 ⚠                                                   │
│ [S40]→[▣S50]→[S60]                                             │
│   ↑     ↓ (굵게: 지금까지 2회 지난 경로)                        │
│   └[R45]┘                                                      │
│ 다음 불합격 시 → 보류(REWORK_LIMIT)                             │

/console Track-out 결과
│ ✘ 불합격 (슬롯 13: 262.1 nm) → R45 감광막 제거로 이동 (재작업 1/2) │
```

## 개발자 흐름 (DX)

```powershell
go test ./internal/execution/ -run Rework -v
```

## ERD

```mermaid
erDiagram
    lot ||--o{ lot_history : "이력"
    lot ||--o{ operation_run : "실행"
    operation_run ||--o{ measurement : "계측"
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
    measurement {
        bigint id PK
        bigint run_id FK
        text wafer_id FK
        smallint slot
        text item
        numeric value
        boolean in_spec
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
| `internal/execution/trackout.go (수정)` | LotReworked payload | 백엔드 |
| `internal/execution/rework_test.go` | 시나리오 ③ | 시험 |
| `web/src/components/RouteFlow.tsx (수정)` | 재작업 경로 강조 | 프론트 |
| `web/src/features/lots/LotDetailPage.tsx, features/console/TrackOutButton.tsx (수정)` | 배지·안내 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

| 회차 | S50 | 결과 | rework | 다음 S40 attempt |
|---|---|---|---|---|
| 1 | FAIL | R45 | 1 | 2 |
| 2 | FAIL | R45 | 2 | 3 |
| 3 | FAIL | WAIT_DECISION, 보류 REWORK_LIMIT, resume S60 | 2 | — |

- `LotReworked` payload `{"from":"S50","to":"R45","rework_count":1,"failed_slots":[13]}`.
- 재작업 경로 강조는 타임라인 대신 `lot.rework_count`와 next-preview로 그린다 (간단하게).
- 재작업 때 S40 자재도 다시 차감된다 (W08-01, run이 달라 고유키 충돌 없음).

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w07/W07-03-photo-rework.md`
- `- 요구사항: FR-RW-01~03 / TC-RW-001~003, 시나리오 ③`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `internal/execution/trackin.go` (W07-02)
  - `internal/quality/decide.go` (W07-02)
  - `internal/execution/trackin_qtime_test.go` (W07-02)
  - `test/concurrency/qtime_test.go` (W07-02)
  - `web/src/features/holds/DecisionForm.tsx` (W07-02)
- 후속 작업(W08-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 자재 차감 (W08-01)

## 수용 기준

- [ ] TC-RW-001 1회 → R45
- [ ] TC-RW-002 3회째 → 보류
- [ ] TC-RW-003 S40 run attempt 1·2·3, 이력 쌍 일치
- [ ] 화면: 배지·경로 강조

## 확인 명령

```powershell
task lint test test-web check-headers
```

## 주의할 점

- S50 계측 run도 회차별로 남아야 보류 결정의 근거로 쓸 수 있다.

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w07/W07-03-photo-rework.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w07-03-photo-rework
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W07-03] 포토 재작업 슬라이스 (재작업 경로·횟수·화면 표시)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
