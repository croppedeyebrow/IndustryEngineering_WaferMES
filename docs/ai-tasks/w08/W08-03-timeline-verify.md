<!--
파일: docs/ai-tasks/w08/W08-03-timeline-verify.md
목적: [W08-03] 타임라인·이력 검증 슬라이스 (시간순 이력·verify 명령·상세 타임라인) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w08/README.md — 8주차 개요
  - docs/ai-tasks/w08/W08-02-wip.md — 선행 작업
  - docs/ai-tasks/w09/W09-01-demo-release.md — 후속 작업
  - 요구사항: FR-WIP-02, FR-OPS-03 / TC-WIP-002
-->

# [W08-03] 타임라인·이력 검증 슬라이스 (시간순 이력·verify 명령·상세 타임라인)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w08-03-timeline-verify` |
| 주차 | 8주차 (01/25 ~ 01/31) — 자재·WIP 현황·이력 검증 |
| 계획 시간 | 6h |
| 선행 작업 (master 병합 필요) | [W08-02](../w08/W08-02-wip.md) `feat/w08-02-wip` |
| 관련 요구사항·시험 | FR-WIP-02, FR-OPS-03 / TC-WIP-002 |

## 목표

LOT 상세에서 이동·작업·계측·보류·결정·자재를 시간순 한 줄로 본다. `wafermes verify`가 이력만으로 모든 LOT의 현재 상태를 다시 계산해 실제와 일치함을 증명한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | 타임라인 병합 조회 (history·run·measurement·hold·decision·movement) |
| 백엔드 | `GET /api/v1/lots/{lotId}/timeline`, `internal/verify`(Replay·Verify), `wafermes verify`, 불변식 5 |
| 캐싱 | 없음 — 타임라인은 LOT별로 작고 자주 바뀜 (브라우저 쿼리 캐시만) |
| 통신 | `lot.changed`(id 일치) → 타임라인 무효화 |
| 프론트 | LOT 상세 `Timeline` 탭 (계측은 펼치기), 보류함 오른쪽 패널에서 재사용 |
| 시험 | TC-WIP-002 시나리오 LOT 전수 일치, 조작 검출, 타임라인 스냅샷, Timeline Vitest |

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
    class S10,S20,S30,S40,R45,S50,S60,S70,HOLD,DONE hl
```

타임라인은 LOT가 공정 흐름을 지나온 실제 경로(재작업·재세정·보류 포함)를 기록한 것이다. 반도체 MES에서 '이 웨이퍼가 언제 어떤 장비·레시피로 처리됐나'는 품질 추적의 기본이다.

## 와이어프레임 (UI/UX)

```
/lots/LOT-…-004 · 타임라인
┌ 시각         사건                         공정  담당   상세                     ┐
│ 12/14 09:00  LOT 투입                     S10   pm01   r1 고정, 25장             │
│ 12/14 09:05  작업 시작 (CLN-01)           S10   op01   run #11                  │
│ 12/14 09:35  장비 완료                    S10   sim-01                          │
│ 12/14 09:36  작업 완료 → S20              S10   op01   Q-time 시작 (13:36 만료)  │
│ 12/14 12:48  ⚠ Q-time 경고                S20   system                          │
│ 12/14 13:36  ● Q-time 초과 → 보류 #8      S20   system                          │
│ 12/14 13:50  결정: 재세정 → S10            —     qa01   "장비 대기로 초과"         │
│ 12/14 14:30  계측 THK_NM 99.1~101.2 ▸      S30   op02   (펼치면 슬롯별 값)        │
└──────────────────────────────────────────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
go run ./cmd/wafermes verify
# verify: 200 lots, 0 mismatches, 0 sequence errors (1.2s)
task psql -- -c "update lot set attempt=9 where id='LOT-…-004'"   # (트리거 없는 lot 행은 조작 가능 — 검출 시험)
go run ./cmd/wafermes verify; $LASTEXITCODE   # 1
```

## ERD

```mermaid
erDiagram
    lot ||--o{ lot_history : "이력"
    lot ||--o{ operation_run : "실행"
    operation_run ||--o{ measurement : "계측"
    lot ||--o{ quality_hold : "보류"
    operation_run ||--o{ quality_hold : "원인 실행"
    quality_hold ||--o{ quality_decision : "결정"
    operation_run ||--o{ material_movement : "투입 실행"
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
    material_movement {
        bigint id PK
        text material_lot_id FK
        bigint run_id FK
        text scan_ref
        text kind "RECEIVE|ISSUE"
        numeric qty_ml
    }
```

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/queries/timeline.sql` | 타임라인 병합 조회 | DB |
| `internal/execution/timeline.go` | 타임라인 API | 백엔드 |
| `internal/verify/{replay.go,verify.go,verify_test.go}` | 재생·검증, 불변식 5 | 백엔드 |
| `cmd/wafermes/verify.go` | verify 명령 | 백엔드 |
| `web/src/components/Timeline.tsx (+ .test.tsx)` | 타임라인 | 프론트 |
| `web/src/features/lots/LotDetailPage.tsx, features/holds/HoldDetail.tsx (수정)` | 탭·패널 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 타임라인

```json
{"lot":LotView,"items":[{"at":"...","kind":"history|measurement|hold|decision|material","type":"LotTrackedIn",
  "step_code":"S20","attempt":1,"actor":"op01","title":"작업 시작 (FUR-01)","detail":{...}}]}
```

- 정렬 (at, kind 우선순위, id). 계측은 run 단위 한 항목(min·max·규격 밖 슬롯), 펼치면 슬롯별.
- `title`은 서버가 한국어로 만든다 (화면은 그대로 표시).

### 검증

- 각 이력 payload의 `after`를 순서대로 적용 → 마지막 = 재생 상태. 비교: step_code, state, on_hold, attempt, rework_count, reclean_count, resume_step_code.
- 순서 규칙: `LotTrackedIn` 뒤 같은 run의 `LotTrackedOut` 전에 다른 `LotTrackedIn` 없음.
- 출력 `verify: N lots, M mismatches, K sequence errors (Xs)`, 불일치 시 LOT별 기대/실제, 종료 코드 1.
- 불변식 5로 등록 → 모든 통합 시험이 자동 검증. **`after`가 빠진 이전 이력이 있으면 이 작업에서 고치고 PR에 목록 기록.**

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w08/W08-03-timeline-verify.md`
- `- 요구사항: FR-WIP-02, FR-OPS-03 / TC-WIP-002`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `db/queries/views.sql` (W08-02)
  - `db/migrations/0010_indexes.up.sql` (W08-02)
  - `internal/execution/wip.go` (W08-02)
  - `internal/platform/bus/coalesce.go` (W08-02)
  - `internal/seed/lots.go` (W08-02)
  - `cmd/wafermes/seed.go` (W08-02)
  - `web/src/features/wip/{WipPage.tsx` (W08-02)
- 후속 작업(W09-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 백업·복원 후 자동 검증 (V1)

## 수용 기준

- [ ] TC-WIP-002 시나리오 ①②③ LOT 전수 일치
- [ ] lot 행 조작 → 1건 검출·종료 코드 1
- [ ] 타임라인 스냅샷 시험(시나리오 ② LOT)
- [ ] 화면: 탭에서 시간순 표시, 다른 브라우저 작업 시 갱신

## 확인 명령

```powershell
task gen lint test test-web check-headers
go run ./cmd/wafermes verify
```

## 주의할 점

- (없음)

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w08/W08-03-timeline-verify.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w08-03-timeline-verify
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W08-03] 타임라인·이력 검증 슬라이스 (시간순 이력·verify 명령·상세 타임라인)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
