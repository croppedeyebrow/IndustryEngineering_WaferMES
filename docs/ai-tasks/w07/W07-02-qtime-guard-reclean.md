<!--
파일: docs/ai-tasks/w07/W07-02-qtime-guard-reclean.md
목적: [W07-02] Q-time 이중 방어·재세정 슬라이스 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w07/README.md — 7주차 개요
  - docs/ai-tasks/w07/W07-01-qtime.md — 선행 작업
  - docs/ai-tasks/w07/W07-03-photo-rework.md — 후속 작업
  - 요구사항: FR-QT-03 / TC-QT-004, TC-QT-005, 시나리오 ②
-->

# [W07-02] Q-time 이중 방어·재세정 슬라이스

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w07-02-qtime-guard-reclean` |
| 주차 | 7주차 (01/18 ~ 01/24) — Q-time 이중 방어·재작업 |
| 계획 시간 | 4h |
| 선행 작업 (master 병합 필요) | [W07-01](../w07/W07-01-qtime.md) `feat/w07-01-qtime` |
| 관련 요구사항·시험 | FR-QT-03 / TC-QT-004, TC-QT-005, 시나리오 ② |

## 목표

주기 검사가 멈춰도 Track-in이 스스로 초과를 계산해 막고 보류를 남긴다. 품질 담당자는 Q-time 초과 보류를 '재세정' 또는 '불합격'으로만 결정할 수 있다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | 새 테이블 없음 — lot.reclean_count, q_time_rule.reclean_limit 사용 |
| 백엔드 | Track-in Q-time 분기(`CommitWith`), 결정 규칙(QTIME_EXCEEDED: REWORK→S10만·한도, RELEASE 금지) |
| 캐싱 | 없음 |
| 통신 | `qtime.exceeded`, `hold.changed`, `lot.changed` |
| 프론트 | DecisionForm: QTIME_EXCEEDED 보류면 해제 비활성·재작업 도착 S10 고정·남은 재세정 횟수 표시; 콘솔 거절 메시지 |
| 시험 | TC-QT-004(스캐너 정지), TC-QT-005(스캐너·Track-in 경쟁, concurrency), 시나리오 ② 끝-끝, 422 재생, DecisionForm Vitest |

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

이중 방어: ① 30초 주기 검사가 보류를 걸고 ② Track-in이 서버 시각으로 다시 계산한다. 초과 LOT는 S10으로 재세정(LOT당 1회)하거나 폐기한다. 해제는 허용하지 않는다 — 해제하면 초과 LOT가 산화로에 들어간다.

## 와이어프레임 (UI/UX)

```
/console
│ ✘ Q-time 초과: 세정 후 240분이 지났습니다 (QTIME_EXCEEDED)  문의: 품질 담당자 │
│   → 보류가 생성되었습니다 (#8)                                            │

/holds 결정 (보류 #8 · QTIME_EXCEEDED)
│ ( ) 재검   ( ) 해제 — Q-time 초과는 해제할 수 없습니다   (•) 재세정 → S10 (남은 1/1) │
│ ( ) 불합격                                                                    │
```

## 개발자 흐름 (DX)

```powershell
go test ./internal/execution/ -run QTime -v
task test-concurrency ROUNDS=200      # TC-QT-005
```

## ERD

```mermaid
erDiagram
    lot ||--o{ quality_hold : "보류"
    quality_hold ||--o{ quality_decision : "결정"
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
    q_time_rule {
        bigint id PK
        bigint route_rev_id FK
        bigint from_step_id FK
        bigint to_step_id FK
        int limit_minutes
        numeric warn_ratio
        int reclean_limit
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

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `internal/execution/trackin.go (수정)` | Q-time 초과 분기 | 백엔드 |
| `internal/quality/decide.go (수정)` | QTIME_EXCEEDED 결정 규칙 | 백엔드 |
| `internal/execution/trackin_qtime_test.go` | TC-QT-004·시나리오 ② | 시험 |
| `test/concurrency/qtime_test.go` | TC-QT-005 | 시험 |
| `web/src/features/holds/DecisionForm.tsx (수정)` | Q-time 결정 제한 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### Track-in 분기

```go
if len(ev.Reasons) > 0 {
    if ev.QTimeExceeded && timer.Status == "ACTIVE" {
        holds.Open(tx, lot, "QTIME_EXCEEDED", nil, "Track-in 시 초과 발견", now)
        timers.Expire(tx, timer, now)
        appendHistory(tx, lot', "QTimeExceeded", {"detected_by":"track_in"})
        bus.Publish(tx, now, qtime.exceeded)
        prob := rejected(ev)
        idempotency.Complete(ctx, tx, 422, prob)  // 커밋되므로 여기서 저장
        return db.CommitWith(prob)                 // 보류 커밋, 요청은 422
    }
    return rejected(ev)
}
```

이번 요청이 만든 보류 때문에 `LOT_ON_HOLD`를 추가하지 않는다. 멱등 미들웨어는 이미 Complete된 기록을 다시 저장하지 않는다.

### 결정 규칙 (reason_code = QTIME_EXCEEDED)

- 허용: RECHECK, REWORK(to_step = 규칙 from_step = S10), REJECT. RELEASE → 422 `DECISION_NOT_ALLOWED`.
- REWORK: to_step ≠ S10 → `REWORK_TARGET_INVALID`, `reclean_count ≥ reclean_limit` → `RECLEAN_LIMIT`. 성공 시 reclean_count+1, S10 WAIT, 이력 `LotRecleanStarted`. S10을 다시 마치면 새 타이머.

### 시나리오 ② 시험

S10 완료(T0) → +192 경고 → +240 보류 → Track-in 422 → REWORK S10 → 재세정 → 새 타이머 → S20 Track-in 201 → 두 번째 초과 → REWORK 422 RECLEAN_LIMIT → REJECT → SCRAPPED.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w07/W07-02-qtime-guard-reclean.md`
- `- 요구사항: FR-QT-03 / TC-QT-004, TC-QT-005, 시나리오 ②`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `db/migrations/0008_qtime.up.sql` (W07-01)
  - `db/queries/qtime.sql` (W07-01)
  - `internal/execution/{qtime.go` (W07-01)
  - `internal/jobs/{qtime_scanner.go` (W07-01)
  - `cmd/wafermes/serve.go` (W07-01)
  - `internal/execution/view.go` (W07-01)
  - `web/src/components/{QTimeBar.tsx` (W07-01)
  - `web/src/lib/eventInvalidation.ts` (W07-01)
- 후속 작업(W07-03)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 예외 승인 진행 (미결 사항)

## 수용 기준

- [ ] TC-QT-004: 스캐너 없이 239:59 성공, 240:00 거절+보류 1
- [ ] TC-QT-005 ROUNDS=200 OPEN QTIME 보류 항상 1, Track-in 성공 0
- [ ] 같은 키 422 재전송 → 재생, 보류 1
- [ ] 시나리오 ② 통과
- [ ] RELEASE → 422 DECISION_NOT_ALLOWED
- [ ] 화면: 해제 비활성, 재세정 S10 고정

## 확인 명령

```powershell
task lint test test-web check-headers
task test-concurrency ROUNDS=200
```

## 주의할 점

- (없음)

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w07/W07-02-qtime-guard-reclean.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w07-02-qtime-guard-reclean
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W07-02] Q-time 이중 방어·재세정 슬라이스"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
