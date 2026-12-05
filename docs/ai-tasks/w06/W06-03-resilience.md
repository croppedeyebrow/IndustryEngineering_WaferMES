<!--
파일: docs/ai-tasks/w06/W06-03-resilience.md
목적: [W06-03] 장애 복구 슬라이스 (강제 종료 시험·재전송·재연결 UX) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w06/README.md — 6주차 개요
  - docs/ai-tasks/w06/W06-02-hold-decision.md — 선행 작업
  - docs/ai-tasks/w07/W07-01-qtime.md — 후속 작업
  - 요구사항: FR-EXE-05 / TC-EXE-007, TC-EXE-010
-->

# [W06-03] 장애 복구 슬라이스 (강제 종료 시험·재전송·재연결 UX)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w06-03-resilience` |
| 주차 | 6주차 (01/11 ~ 01/17) — 보류·결정·장애 복구 |
| 계획 시간 | 5h |
| 선행 작업 (master 병합 필요) | [W06-02](../w06/W06-02-hold-decision.md) `feat/w06-02-hold-decision` |
| 관련 요구사항·시험 | FR-EXE-05 / TC-EXE-007, TC-EXE-010 |

## 목표

저장 도중 서버가 죽거나 응답이 사라져도 재시작·재전송 후 기록이 한 번만 남는다. 화면은 연결 끊김을 알리고, 재연결 뒤 같은 요청을 같은 키로 다시 보내 결과를 확인시킨다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | 새 테이블 없음 — 멱등 레코드로 재전송 판단 |
| 백엔드 | `platform/failpoint`(빌드 태그), Track-in·Track-out·결정·멱등에 지점 삽입, `WAFERMES_IDEMPOTENCY_STALE_AFTER` 설정 |
| 캐싱 | Listener 재연결 시 서버 캐시 전체 무효화 동작 확인 (W02-02 구현의 시험) |
| 통신 | SSE 재연결 후 화면 전체 쿼리 무효화, `Idempotent-Replayed` 헤더 처리 |
| 프론트 | `lib/idempotency.ts` 보강: 네트워크 실패 시 '재전송 중…' 표시·같은 키 재시도, 재생 응답이면 '이미 처리됨' 안내; StatusBar 끊김 시 쓰기 버튼 비활성 |
| 시험 | `test/chaos/` 6개 지점 강제 종료, TC-EXE-010 응답 유실, Listener 재연결 시험, 재전송 UI Vitest |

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

예시: S20 Track-in 저장 직전 서버가 죽음 → 재시작 → 작업자 화면이 같은 키로 재전송 → 이미 커밋됐으면 같은 결과 재생, 아니면 새로 처리. 어느 경우에도 LOT는 한 번만 장비에 올라간다.

## 와이어프레임 (UI/UX)

```
┌ ● DB 정상  ● 실시간 끊김 — 재연결 중 (4초)   ─────────────── op01 ┐
├───────────────────────────────────────────────────────────────────┤
│ LOT-…-004 · S20 · WAIT                                             │
│ [ Track-in ] (비활성: 서버 연결 확인 중)                            │
│ ⏳ 응답을 받지 못했습니다. 같은 요청을 다시 보내는 중… (2/5)          │
│ ✔ 이미 처리된 요청입니다 — run #17 (재전송 확인)                     │
└───────────────────────────────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
task test-chaos            # go build -tags failpoint → 자식 프로세스 서버 → 지점별 종료·재시작
WAFERMES_FAILPOINT=trackin.before_commit go run -tags failpoint ./cmd/wafermes serve   # 수동 재현
```

## ERD

```mermaid
erDiagram
    lot ||--o{ operation_run : "실행"
    api_idempotency {
        text user_id PK
        text endpoint PK
        uuid key PK
        bytea body_sha256
        text status "IN_PROGRESS|DONE"
        int http_status
        jsonb response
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
```

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `internal/platform/failpoint/{failpoint_on.go,failpoint_off.go}` | 강제 종료 지점 | 백엔드 |
| `internal/execution/trackin.go, trackout.go, internal/quality/decide.go, internal/platform/idempotency/middleware.go (수정)` | 지점 삽입 | 백엔드 |
| `test/chaos/crash_test.go` | 강제 종료·재전송 시험 | 시험 |
| `internal/platform/bus/listener_test.go` | 재연결·캐시 무효화 시험 | 시험 |
| `web/src/lib/idempotency.ts (+ .test.ts)` | 재전송 표시 | 프론트 |
| `web/src/components/StatusBar.tsx (수정)` | 끊김 시 쓰기 비활성 컨텍스트 제공 | 프론트 |
| `Taskfile.yml, .github/workflows/ci.yml (수정)` | test-chaos | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

```go
// failpoint_off.go (//go:build !failpoint)
func Hit(name string) {}
// failpoint_on.go  (//go:build failpoint)
func Hit(name string) { if os.Getenv("WAFERMES_FAILPOINT") == name { os.Exit(42) } }
```

| 지점 | 위치 |
|---|---|
| trackin.after_run_insert / trackin.after_lot_update / trackin.before_commit | Track-in |
| trackout.before_commit | Track-out |
| decision.before_commit | 보류 결정 |
| idempotency.after_reserve | IN_PROGRESS 저장 직후 |

시험: failpoint 바이너리 빌드 → testcontainers DB → `WAFERMES_FAILPOINT` 서버 → 요청 → 종료코드 42 → 일반 재기동 → **같은 키 재전송** → 효과 1회 + 불변식. `idempotency.after_reserve`는 `WAFERMES_IDEMPOTENCY_STALE_AFTER=1s`로.

TC-EXE-010: 클라이언트가 응답을 읽지 않고 끊음 → 재전송 → `Idempotent-Replayed: true`, 같은 run_id.

Listener: DB 연결을 강제로 끊고(`pg_terminate_backend`) 재연결·캐시 무효화 호출 확인.

프론트: fetch 실패(네트워크 오류)는 같은 키로 1·2·4·8·16초 5회 재시도하며 진행 표시, `Idempotent-Replayed` 응답이면 "이미 처리된 요청" 안내. SSE가 끊긴 동안 쓰기 버튼 비활성, 재연결 시 `queryClient.invalidateQueries()` 전체.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w06/W06-03-resilience.md`
- `- 요구사항: FR-EXE-05 / TC-EXE-007, TC-EXE-010`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `db/queries/hold.sql` (W06-02)
  - `internal/quality/decide.go` (W06-02)
  - `test/concurrency/decision_test.go` (W06-02)
  - `web/src/features/holds/DecisionForm.tsx` (W06-02)
- 후속 작업(W07-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- DB 서버 강제 종료 (V1)

## 수용 기준

- [ ] 6개 지점 통과
- [ ] TC-EXE-010
- [ ] Listener 재연결 후 이벤트 다시 수신, 캐시 무효화
- [ ] 기본 빌드에서는 환경변수를 줘도 종료 안 함
- [ ] 화면: 서버 재시작 중 Track-in → 재전송 표시 → 결과 확인

## 확인 명령

```powershell
task test-chaos
task lint test test-web check-headers
```

## 주의할 점

- 자식 프로세스 서버는 포트 0으로 열고 실제 포트를 파일로 전달받는다.
- 윈도우에서는 빌드 결과가 `.exe`다 — 시험 코드에서 `runtime.GOOS=="windows"`면 확장자를 붙이고 경로는 `filepath.Join`으로.
- 5h 넘으면 Track-in 3개 지점 먼저.

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w06/W06-03-resilience.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w06-03-resilience
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W06-03] 장애 복구 슬라이스 (강제 종료 시험·재전송·재연결 UX)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
