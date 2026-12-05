<!--
파일: docs/ai-tasks/w07/W07-01-qtime.md
목적: [W07-01] Q-time 슬라이스 (타이머·주기 검사·실시간 경고·Q-time 막대) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w07/README.md — 7주차 개요
  - docs/ai-tasks/w06/W06-03-resilience.md — 선행 작업
  - docs/ai-tasks/w07/W07-02-qtime-guard-reclean.md — 후속 작업
  - 요구사항: FR-QT-01, 02, 04 / TC-QT-001~003
-->

# [W07-01] Q-time 슬라이스 (타이머·주기 검사·실시간 경고·Q-time 막대)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w07-01-qtime` |
| 주차 | 7주차 (01/18 ~ 01/24) — Q-time 이중 방어·재작업 |
| 계획 시간 | 9h |
| 선행 작업 (master 병합 필요) | [W06-03](../w06/W06-03-resilience.md) `feat/w06-03-resilience` |
| 관련 요구사항·시험 | FR-QT-01, 02, 04 / TC-QT-001~003 |

## 목표

세정이 끝나면 240분 타이머가 돌고, 80%에 경고, 초과 시 자동 보류된다. 작업 콘솔·LOT 목록·상세에 남은 시간 막대가 보이고 경고·초과는 실시간 알림으로 뜬다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0008_qtime`: `q_time_timer`(LOT·규칙당 ACTIVE 1개) |
| 백엔드 | Track-out에서 타이머 생성, Track-in에서 정지(`PgTimerRepo`로 Noop 교체), `jobs.QTimeScanner`(30초, SKIP LOCKED), LotView·work-context에 qtime |
| 캐싱 | 없음 — 타이머는 판정 입력. (목록 화면 남은 시간은 클라이언트가 expire_at으로 계산) |
| 통신 | `qtime.warning`, `qtime.exceeded`, `hold.changed`, `lot.changed` 발행 |
| 프론트 | `components/QTimeBar`(1초마다 남은 시간 계산, 80% 주황·초과 빨강), LOT 목록 Q-time 열, 콘솔·상세 막대, 경고 토스트(`components/Toast`) |
| 시험 | TC-QT-001~003(가짜 시계), 경고 1회만, STOPPED 무시, 스캐너 정상 종료, QTimeBar Vitest(가짜 타이머) |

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
    class S10,S20,HOLD hl
```

Q-time은 S10(세정) 완료부터 S20(열산화) 시작까지의 최대 대기 시간이다. 세정 후 표면이 다시 오염되기 전에 산화막을 키워야 하기 때문에 실제 팹에서 엄격히 관리한다 (값 240분은 가상).

## 와이어프레임 (UI/UX)

```
/lots  (Q-time 열)
│ LOT-…-004 │ S20 │ WAIT │ ⏱ ███████████░░░ 3:12 / 4:00  ⚠ │  ← 80% 넘으면 주황
│ LOT-…-005 │ S20 │ WAIT │ ⏱ ████████████████ 초과        ● │  ← 빨강 + 보류 배지

/console
│ LOT-…-004 · S20 열산화 · WAIT                                │
│ Q-time  ███████████░░░░  남은 48분 (만료 13:20)               │

토스트 (모든 화면 오른쪽 위)
┌ ⚠ Q-time 경고 ───────────────────┐
│ LOT-…-004 열산화까지 48분 남음     │
└───────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
$env:WAFERMES_QTIME_SCAN_INTERVAL="5s"; task run        # 개발 중 짧게
go test ./internal/jobs/ -run QTime -v          # 가짜 시계로 192분·240분 경계
task psql -- -c "select lot_id,status,warn_at,expire_at from q_time_timer order by id desc limit 5"
```

## ERD

```mermaid
erDiagram
    lot ||--o{ quality_hold : "보류"
    lot ||--o{ q_time_timer : "타이머"
    q_time_rule ||--o{ q_time_timer : "규칙"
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
    q_time_rule {
        bigint id PK
        bigint route_rev_id FK
        bigint from_step_id FK
        bigint to_step_id FK
        int limit_minutes
        numeric warn_ratio
        int reclean_limit
    }
    q_time_timer {
        bigint id PK
        text lot_id FK
        bigint rule_id FK
        timestamptz started_at
        timestamptz warn_at
        timestamptz expire_at
        timestamptz warned_at
        text status "ACTIVE|STOPPED|EXPIRED|CANCELLED"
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
```

이번 작업에서 **새로 만드는 테이블**: `q_time_timer` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0008_qtime.up.sql / .down.sql` | q_time_timer | DB |
| `db/queries/qtime.sql` | 생성·정지·만료·후보 조회 | DB |
| `internal/execution/{qtime.go,timer_repo.go}` | 타이머 생성·정지, PgTimerRepo | 백엔드 |
| `internal/jobs/{qtime_scanner.go,qtime_scanner_test.go}` | 주기 검사 | 백엔드 |
| `cmd/wafermes/serve.go (수정)` | 스캐너 기동·정지 | 백엔드 |
| `internal/execution/view.go (수정)` | LotView.qtime | 백엔드 |
| `web/src/components/{QTimeBar.tsx,Toast.tsx} (+ tests)` | 남은 시간 막대, 토스트 | 프론트 |
| `web/src/lib/eventInvalidation.ts (수정)` | qtime.* → ['lot',id], ['lots'], 토스트 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 타이머

- 생성: Track-out에서 끝난 단계가 규칙의 from_step이고 NORMAL 이동일 때. 같은 (lot, rule) ACTIVE가 있으면 CANCELLED 후 생성. `warn_at = start + limit×warn_ratio`, `expire_at = start + limit`. 이력 `QTimeStarted`.
- 정지: Track-in에서 `LockActiveForArrival(lot, step)` (잠금 3번째) → 성공 시 STOPPED, 이력 `QTimeStopped`(남은 초).
- LotView 확장: `"qtime":{"to_step":"S20","warn_at":"...","expire_at":"...","status":"ACTIVE"}` (없으면 null). 남은 시간은 클라이언트가 서버 시각 보정(heartbeat의 server_time과 로컬 시각 차이)으로 계산.

### 주기 검사

```sql
SELECT l.id FROM lot l JOIN q_time_timer t ON t.lot_id=l.id AND t.status='ACTIVE'
WHERE (t.warned_at IS NULL AND t.warn_at <= $1) OR t.expire_at <= $1
ORDER BY t.expire_at LIMIT 100 FOR UPDATE OF l SKIP LOCKED;
```

- LOT마다 별도 트랜잭션: lot 잠금 → timer 잠금 → 재확인.
  - `now ≥ expire_at` → `OpenHold(QTIME_EXCEEDED)`, timer EXPIRED, 이력 `QTimeExceeded`, Publish(qtime.exceeded).
  - 아니고 `warned_at IS NULL && now ≥ warn_at` → warned_at, 이력 `QTimeWarning`, Publish(qtime.warning).
- 감사 actor `system:qtime-scanner`. 한 LOT 실패가 나머지를 막지 않음. `ScanOnce(ctx)`를 시험용으로 노출. 종료 신호에 현재 트랜잭션 끝내고 정지.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w07/W07-01-qtime.md`
- `- 요구사항: FR-QT-01, 02, 04 / TC-QT-001~003`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `internal/platform/failpoint/{failpoint_on.go` (W06-03)
  - `internal/execution/trackin.go` (W06-03)
  - `internal/quality/decide.go` (W06-03)
  - `internal/platform/idempotency/middleware.go` (W06-03)
  - `test/chaos/crash_test.go` (W06-03)
  - `internal/platform/bus/listener_test.go` (W06-03)
  - `web/src/lib/idempotency.ts` (W06-03)
  - `web/src/components/StatusBar.tsx` (W06-03)
  - `.github/workflows/ci.yml` (W06-03)
- 후속 작업(W07-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- Track-in 직접 계산·재세정 (W07-02)
- 알림 외부 전송

## 수용 기준

- [ ] TC-QT-001 expire=T+240, warn=T+192
- [ ] TC-QT-002 +191 경고 없음 / +192 경고 1 / +200 추가 없음
- [ ] TC-QT-003 +240 보류 1·EXPIRED
- [ ] S20 Track-in → STOPPED, 이후 검사 무시
- [ ] 화면: 데모용 짧은 규칙(시험 시드)으로 막대 색 변화·토스트 확인

## 확인 명령

```powershell
task gen lint test test-web check-headers
```

## 주의할 점

- timer부터 잠그지 않는다 — 후보 조회도 `FOR UPDATE OF l`.
- 브라우저 시계를 믿지 않는다. 서버 시각 보정.

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w07/W07-01-qtime.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w07-01-qtime
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W07-01] Q-time 슬라이스 (타이머·주기 검사·실시간 경고·Q-time 막대)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
