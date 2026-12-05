<!--
파일: docs/ai-tasks/w05/W05-02-measurement.md
목적: [W05-02] 계측 입력 슬라이스 (샘플 슬롯·규격 판정·계측 입력 표) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w05/README.md — 5주차 개요
  - docs/ai-tasks/w05/W05-01-trackout.md — 선행 작업
  - docs/ai-tasks/w06/W06-01-holds.md — 후속 작업
  - 요구사항: FR-EXE-07 / TC-EXE-008
-->

# [W05-02] 계측 입력 슬라이스 (샘플 슬롯·규격 판정·계측 입력 표)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w05-02-measurement` |
| 주차 | 5주차 (01/04 ~ 01/10) — 장비 완료·Track-out·계측 |
| 계획 시간 | 6h |
| 선행 작업 (master 병합 필요) | [W05-01](../w05/W05-01-trackout.md) `feat/w05-01-trackout` |
| 관련 요구사항·시험 | FR-EXE-07 / TC-EXE-008 |

## 목표

계측 공정에서 작업자가 샘플 웨이퍼 5장(검사는 25장)의 값을 입력하면 규격으로 합격·불합격이 정해진다. 입력 표는 규격 밖 값을 바로 빨갛게 보여준다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0006_measurement`: `measurement` |
| 백엔드 | `quality.JudgeMeasurements`(순수), Track-out의 Judge 교체, 계측 저장, 이력 `MeasurementsRecorded` |
| 캐싱 | 규격·샘플 슬롯은 route 캐시에서 (불변) |
| 통신 | Track-out 요청에 measurements 포함, 기존 lot.changed |
| 프론트 | `features/console/MeasurementTable` — 슬롯별 입력, 규격 범위 표시, 실시간 규격 밖 표시, 빠진 슬롯 강조 |
| 시험 | 판정 경계, 누락·잘못된 슬롯, S30 합격/불합격 흐름(불합격은 W06-01 전까지 시험에서 HoldOpener 가짜), MeasurementTable Vitest |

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
    class S30,S50,S70 hl
```

계측 3지점: S30 산화막 두께(95~105 nm), S50 선폭 CD(240~260 nm), S70 결함 수(웨이퍼당 ≤3). 실제 팹도 LOT의 일부 웨이퍼만 재는 샘플링을 쓴다 (25장 중 5장).

## 와이어프레임 (UI/UX)

```
/console  (S30 두께 계측 · RUN)
┌ 계측 입력 · THK_NM · 규격 95.0 ~ 105.0 nm · 샘플 5장 ────────┐
│ 슬롯  웨이퍼              값(nm)      판정                  │
│  1   LOT-…-004-01      [ 100.2 ]     ✔                     │
│  7   LOT-…-004-07      [  99.8 ]     ✔                     │
│ 13   LOT-…-004-13      [ 106.1 ]     ✘ 규격 밖              │ ← 입력 즉시 표시 (최종 판정은 서버)
│ 19   LOT-…-004-19      [       ]     ⚠ 입력 필요            │
│ 25   LOT-…-004-25      [ 101.0 ]     ✔                     │
├────────────────────────────────────────────────────────────┤
│ ☑ 작업 완료 확인            [ Track-out ]  (빈 칸 있으면 비활성) │
│ 예상 결과: 불합격 → 보류(THK_OOS)                            │
└────────────────────────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
go test ./internal/quality/ -run JudgeMeasurements -v
curl.exe -s -b "$env:TEMP\op.txt" -X POST localhost:8080/api/v1/lots/$LOT/track-out -H "Idempotency-Key: $([guid]::NewGuid())" `
  -d '{"run_id":21,"expected_version":9,"operator_confirmed":true,"measurements":[{"slot":1,"item":"THK_NM","value":100.2}]}' | jq
# → 422 MEASUREMENT_MISSING, detail.missing 확인
```

## ERD

```mermaid
erDiagram
    operation_run ||--o{ measurement : "계측"
    wafer ||--o{ measurement : "웨이퍼별"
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
    wafer {
        text id PK
        text lot_id FK
        smallint slot "1..25"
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
    spec_limit {
        bigint step_id PK, FK
        text item PK
        numeric lsl
        numeric usl
        text unit
    }
    sampling_plan {
        bigint step_id PK, FK
        int_arr slots
    }
```

이번 작업에서 **새로 만드는 테이블**: `measurement` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0006_measurement.up.sql / .down.sql` | measurement | DB |
| `db/queries/measurement.sql` | 계측 저장·조회 | DB |
| `internal/quality/{judge.go,judge_test.go,measurement.go}` | 규격 판정, 저장 | 백엔드 |
| `internal/execution/judge.go (수정)` | 스텁 → 실제 판정 | 백엔드 |
| `web/src/features/console/MeasurementTable.tsx (+ .test.tsx)` | 계측 입력 표 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

```go
type MeasurementInput struct{ Slot int; Item string; Value float64 }
type JudgeResult struct{ Judgement string; Missing, Invalid, OutOfSpec []SlotItem }
func JudgeMeasurements(specs []masterdata.SpecLimit, slots []int, in []MeasurementInput) JudgeResult
```

- 양끝 포함 `lsl ≤ v ≤ usl`. 모든 (샘플 슬롯 × 항목) 필요 → 없으면 422 `MEASUREMENT_MISSING` (`detail.missing`), 샘플 아닌 슬롯·모르는 항목·중복 → 422 `MEASUREMENT_INVALID`, 계측 단계가 아닌데 값이 오면 `MEASUREMENT_INVALID`.
- 하나라도 규격 밖 → FAIL. run.judgement 기록, measurement 행에 in_spec.
- 이력 `MeasurementsRecorded` payload: 항목별 min·max·out_of_spec_slots.
- 화면의 즉시 판정은 안내일 뿐, 최종 판정은 서버. 화면은 work-context의 specs·sample_slots로 표를 그린다.
- 불합격으로 HOLD가 나오는 경로는 W06-01 전까지 `HoldOpener`가 `ErrNotImplemented` → 시험은 가짜 HoldOpener로.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w05/W05-02-measurement.md`
- `- 요구사항: FR-EXE-07 / TC-EXE-008`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `db/queries/execution.sql` (W05-01)
  - `internal/execution/{trackout.go` (W05-01)
  - `internal/execution/handlers.go` (W05-01)
  - `internal/app/internal_handlers.go` (W05-01)
  - `test/concurrency/trackout_test.go` (W05-01)
  - `sim/mvp0/{__main__.py` (W05-01)
  - `sim/tests/test_runner.py` (W05-01)
  - `web/src/features/console/{RunPanel.tsx` (W05-01)
- 후속 작업(W06-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 보류 생성 (W06-01)
- SPC (심화)
- 계측값 수정

## 수용 기준

- [ ] TC-EXE-008 4장만 → 422 + 빠진 슬롯
- [ ] 경계 95.0 PASS / 94.99 FAIL / 105.0 PASS
- [ ] S30 102.0×5 → S40 이동
- [ ] S50 FAIL(rework 0) → R45 이동, rework_count 1
- [ ] 화면: 규격 밖 빨강, 빈 칸 있으면 버튼 비활성

## 확인 명령

```powershell
task gen lint test test-web check-headers
```

## 주의할 점

- numeric ↔ float64 변환을 한 곳에서. 경계값 시험을 꼭 둔다.

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w05/W05-02-measurement.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w05-02-measurement
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W05-02] 계측 입력 슬라이스 (샘플 슬롯·규격 판정·계측 입력 표)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
