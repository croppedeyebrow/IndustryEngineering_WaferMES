<!--
파일: docs/ai-tasks/w03/W03-02-lot-detail.md
목적: [W03-02] LOT 상세·공정 위치 슬라이스 (라우팅 해석기·다음 공정 미리보기) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w03/README.md — 3주차 개요
  - docs/ai-tasks/w03/W03-01-console-preview.md — 선행 작업
  - docs/ai-tasks/w04/W04-01-trackin.md — 후속 작업
  - 요구사항: FR-EXE-08, FR-RW-01·02 (해석기)
-->

# [W03-02] LOT 상세·공정 위치 슬라이스 (라우팅 해석기·다음 공정 미리보기)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w03-02-lot-detail` |
| 주차 | 3주차 (12/21 ~ 12/27) — 작업 콘솔 미리보기·LOT 상세 |
| 계획 시간 | 5h |
| 선행 작업 (master 병합 필요) | [W03-01](../w03/W03-01-console-preview.md) `feat/w03-01-console-preview` |
| 관련 요구사항·시험 | FR-EXE-08, FR-RW-01·02 (해석기) |

## 목표

LOT 상세 화면에서 현재 위치가 공정 흐름도 위에 강조되고, '합격하면 어디로, 불합격하면 어디로'가 보인다. 다음 공정을 정하는 해석기를 순수 함수로 완성한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | 새 테이블 없음 — lot, route_*, lot_history 조회 |
| 백엔드 | `routing.Resolve`(순수), `GET /api/v1/lots/{lotId}/next-preview` |
| 캐싱 | `route:{id}` 캐시 재사용 (해석기 입력) |
| 통신 | REST 조회 + 기존 `lot.changed`로 상세 화면 갱신 |
| 프론트 | `features/lots/LotDetailPage`: 헤더, `RouteFlow`(current 강조), 판정별 다음 공정 패널, 최근 이력 5건 |
| 시험 | 해석기 표 14행, next-preview API, LotDetailPage Vitest |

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
    class S50,R45,HOLD,S60 hl
```

해석기가 가장 복잡한 지점은 S50(포토 계측): 합격 → S60, 불합격이면 재작업 횟수에 따라 R45(재작업) 또는 보류. 상세 화면은 이 분기를 LOT별로 미리 보여준다.

## 와이어프레임 (UI/UX)

```
/lots/LOT-261214-004
┌ LOT-261214-004 · WAFER-DEMO · R-WAFER-DEMO r1 ── S50 포토 계측 · WAIT · v12 ┐
│ 재작업 1/2 · 재세정 0/1 · 시도 2 · 웨이퍼 25 · 우선 5                          │
├ 공정 위치 ─────────────────────────────────────────────────────────────────┤
│ [S10]→[S20]→[S30]→[S40]→[▣S50]→[S60]→[S70]→(완료)                          │
│                    ↑      ↓                                                 │
│                    └[R45]←┘                                                 │
├ 판정별 다음 공정 ──────────────────┬ 최근 이력 ───────────────────────────┤
│ 합격   → S60 식각                   │ 12/14 10:02 LotMoved S40→S50 (op02) │
│ 불합격 → R45 감광막 제거 (재작업 2/2)│ 12/14 09:20 LotTrackedIn S40        │
└────────────────────────────────────┴─────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
go test ./internal/execution/routing/ -v
curl.exe -s -b "$env:TEMP\op.txt" localhost:8080/api/v1/lots/LOT-261214-004/next-preview | jq
```

## ERD

```mermaid
erDiagram
    route_revision ||--|{ route_step : "단계"
    route_revision ||--o{ route_transition : "이동 규칙"
    route_step ||--o{ route_transition : "출발"
    route_revision ||--o{ lot : "개정 고정"
    lot ||--o{ lot_history : "이력"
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
    route_revision {
        bigint id PK
        bigint product_rev_id FK
        text code
        int rev
        text status
        int rework_limit
    }
    route_step {
        bigint id PK
        bigint route_rev_id FK
        text step_code "S10..S70,R45"
        int seq
        text process_code
        text name
        boolean rework_only
        text completion_evidence "SIMULATOR|OPERATOR"
        bigint recipe_rev_id FK
        boolean needs_material
    }
    route_transition {
        bigint id PK
        bigint route_rev_id FK
        bigint from_step_id FK
        text judgement "PASS|FAIL"
        text condition
        text kind "NORMAL|REWORK|HOLD|END"
        bigint to_step_id FK
        text hold_reason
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
| `internal/execution/routing/{resolve.go,resolve_test.go}` | 다음 공정 결정 순수 함수 | 백엔드 |
| `internal/execution/next_preview.go` | 판정별 미리보기 API | 백엔드 |
| `db/queries/lot.sql (추가)` | 최근 이력 N건 조회 | DB |
| `web/src/features/lots/{LotDetailPage.tsx,NextPreview.tsx}` | LOT 상세 | 프론트 |
| `web/src/components/RouteFlow.tsx (수정)` | current 강조 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

```go
type ResolveInput struct{ Route *masterdata.Route; From string; Judgement string; ReworkCount int }
type Decision struct{ Kind, To, HoldReason string; ReworkDelta int; ResumeTo string }
var ErrNoTransition = errors.New("no transition")
func Resolve(in ResolveInput) (Decision, error)
```

- (From, Judgement, ALWAYS) 우선, 없으면 `ReworkCount < ReworkLimit` → REWORK_LT_LIMIT, 아니면 REWORK_AT_LIMIT.
- HOLD일 때 `ResumeTo` = 같은 단계 PASS 도착 (END면 ""). 보류 해제(RELEASE) 시 갈 곳.
- Q-time·재세정은 해석기가 아니라 보류 결정에서 처리 (W07-02).

| From | 판정 | rework | 기대 |
|---|---|---|---|
| S10 | PASS | 0 | NORMAL→S20 |
| S20 | PASS | 0 | NORMAL→S30 |
| S30 | PASS | 0 | NORMAL→S40 |
| S30 | FAIL | 0 | HOLD THK_OOS, ResumeTo S40 |
| S40 | PASS | 0 | NORMAL→S50 |
| S50 | PASS | 1 | NORMAL→S60 |
| S50 | FAIL | 0 | REWORK→R45 (+1) |
| S50 | FAIL | 1 | REWORK→R45 (+1) |
| S50 | FAIL | 2 | HOLD REWORK_LIMIT, ResumeTo S60 |
| R45 | PASS | 1 | NORMAL→S40 |
| S60 | PASS | 0 | NORMAL→S70 |
| S70 | PASS | 0 | END |
| S70 | FAIL | 0 | HOLD DEFECT, ResumeTo "" |
| S10 | FAIL | 0 | ErrNoTransition |

- `GET /lots/{id}/next-preview` → `{"current":"S50","on_pass":{...Decision},"on_fail":{...Decision}}` (계측 없는 단계는 on_fail null). 종료 LOT는 둘 다 null.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w03/W03-02-lot-detail.md`
- `- 요구사항: FR-EXE-08, FR-RW-01·02 (해석기)`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `db/migrations/0005_run.up.sql` (W03-01)
  - `db/queries/execution.sql` (W03-01)
  - `internal/execution/{trackin_eval.go` (W03-01)
  - `internal/execution/work_context.go` (W03-01)
  - `internal/masterdata/capability.go` (W03-01)
  - `web/src/features/console/{ConsolePage.tsx` (W03-01)
  - `web/src/components/CheckList.tsx` (W03-01)
- 후속 작업(W04-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 실제 이동 (W05-01 Track-out)

## 수용 기준

- [ ] 해석기 표 14행 통과, 패키지가 DB·시계에 의존하지 않음
- [ ] next-preview: S50 rework 2 LOT의 on_fail = HOLD REWORK_LIMIT
- [ ] 화면: current 강조, 다른 브라우저에서 LOT가 바뀌면 상세 자동 갱신 (lot.changed)

## 확인 명령

```powershell
task lint test test-web check-headers
```

## 주의할 점

- (없음)

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w03/W03-02-lot-detail.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w03-02-lot-detail
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W03-02] LOT 상세·공정 위치 슬라이스 (라우팅 해석기·다음 공정 미리보기)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
