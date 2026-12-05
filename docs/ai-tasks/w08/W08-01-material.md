<!--
파일: docs/ai-tasks/w08/W08-01-material.md
목적: [W08-01] 자재 슬라이스 (감광막 차감·잔량 캐시·자재 화면) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w08/README.md — 8주차 개요
  - docs/ai-tasks/w07/W07-03-photo-rework.md — 선행 작업
  - docs/ai-tasks/w08/W08-02-wip.md — 후속 작업
  - 요구사항: FR-MAT-01·04·05 (간소화) / TC-MAT-001, 002, 004
-->

# [W08-01] 자재 슬라이스 (감광막 차감·잔량 캐시·자재 화면)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w08-01-material` |
| 주차 | 8주차 (01/25 ~ 01/31) — 자재·WIP 현황·이력 검증 |
| 계획 시간 | 5h |
| 선행 작업 (master 병합 필요) | [W07-03](../w07/W07-03-photo-rework.md) `feat/w07-03-photo-rework` |
| 관련 요구사항·시험 | FR-MAT-01·04·05 (간소화) / TC-MAT-001, 002, 004 |

## 목표

포토 공정 Track-out 때 작업자가 감광막 자재를 스캔하면 10 mL가 차감된다. 동시 요청·재전송에도 두 번 빠지거나 음수가 되지 않고, 자재 화면 잔량이 실시간으로 줄어든다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0009_material`: material_lot, material_balance(on_hand ≥ 0), material_movement((run, scan_ref, kind) 고유), 시드 |
| 백엔드 | `material.Service.Issue`(Track-out 트랜잭션 안), `GET /api/v1/materials` |
| 캐싱 | `material:balances` 30초 캐시, `material.changed`로 무효화 (조회 전용 — 차감 판정은 잠근 행) |
| 통신 | `material.changed` 발행 |
| 프론트 | 콘솔 S40에 [자재 스캔] 칸, `features/materials/MaterialsPage`(잔량·유효기간·최근 차감) |
| 시험 | TC-MAT-001(동시), 002(재전송), 004(속성 1,000건), 만료·공정 불일치, 불변식 4, MaterialsPage Vitest |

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
    class S40 hl
```

S40(포토)은 감광액(Photoresist)을 웨이퍼에 바르는 공정이라 소모성 자재 원장이 필요하다. 유효기간이 지난 감광액은 쓰지 않는다 (값은 가상).

## 와이어프레임 (UI/UX)

```
/console (S40 포토 · RUN)
│ 자재  [ PR-A           ▌]  감광막 PR-DEMO · 잔량 990 mL · 유효 2027-12-31 │
│ ✘ PR-C는 유효기간이 지났습니다 (MATERIAL_EXPIRED)                       │
│                                [ Track-out ]                           │

/materials
┌ 자재 잔량 ─────────────────────────────────────────────┐
│ 자재 LOT │ 품목     │ 공정 │ 잔량(mL) │ 유효기간    │ 최근 │
│ PR-A     │ PR-DEMO  │ PHO  │ 980 ▼    │ 2027-12-31 │ 방금 │ ← material.changed
│ PR-B     │ PR-DEMO  │ PHO  │ 15  ⚠    │ 2027-12-31 │      │
│ PR-C     │ PR-DEMO  │ PHO  │ 500 만료 │ 2026-01-01 │      │
└────────────────────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
go run ./cmd/wafermes seed                   # materials 섹션 추가분 반영
curl.exe -s -b "$env:TEMP\pm.txt" localhost:8080/api/v1/materials | jq
task test-concurrency ROUNDS=100             # TC-MAT-001
```

## ERD

```mermaid
erDiagram
    material_lot ||--|| material_balance : "잔량"
    material_lot ||--o{ material_movement : "원장"
    operation_run ||--o{ material_movement : "투입 실행"
    material_lot {
        text id PK
        text material_code
        text allowed_process_code
        timestamptz expires_at
    }
    material_balance {
        text material_lot_id PK, FK
        numeric on_hand_ml ">=0"
        int version
    }
    material_movement {
        bigint id PK
        text material_lot_id FK
        bigint run_id FK
        text scan_ref
        text kind "RECEIVE|ISSUE"
        numeric qty_ml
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

이번 작업에서 **새로 만드는 테이블**: `material_lot`, `material_balance`, `material_movement` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0009_material.up.sql / .down.sql` | 자재 테이블 | DB |
| `db/queries/material.sql` | 잠금·차감·원장·잔량 조회 | DB |
| `internal/material/{service.go,handlers.go,invariants.go}` | 차감, 조회 API, 불변식 4 | 백엔드 |
| `internal/execution/trackout.go (수정)` | needs_material 단계 차감 호출 | 백엔드 |
| `seed/master.yaml, internal/seed/apply.go (수정)` | 자재 시드 | DB |
| `test/concurrency/material_test.go` | TC-MAT-001 | 시험 |
| `web/src/features/console/MaterialScan.tsx` | 자재 스캔 | 프론트 |
| `web/src/features/materials/{MaterialsPage.tsx,api.ts}` | 자재 화면 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

시드:

```yaml
materials:
  - { id: PR-A, code: PR-DEMO, process: PHO, on_hand_ml: 1000, expires_at: "2027-12-31T00:00:00Z" }
  - { id: PR-B, code: PR-DEMO, process: PHO, on_hand_ml: 15,   expires_at: "2027-12-31T00:00:00Z" }
  - { id: PR-C, code: PR-DEMO, process: PHO, on_hand_ml: 500,  expires_at: "2026-01-01T00:00:00Z" }
```

(RECEIVE 원장 함께)

- Track-out(needs_material): `material:{material_lot_id, scan_ref}` 없으면 422 `MATERIAL_REQUIRED`. 잠금 lot → equipment → (timer) → **material_balance**. 만료 `MATERIAL_EXPIRED`, 공정 불일치 `MATERIAL_NOT_ALLOWED`, 잔량 < recipe.params.material_ml → `MATERIAL_INSUFFICIENT`. ISSUE 원장 + 잔량 차감 + 이력 `MaterialIssued` + 감사 + Publish(material.changed).
- C안 간소화: 예약(RESERVE) 없음 (V1).
- `GET /api/v1/materials` → `[{material_lot_id, code, process, on_hand_ml, expires_at, expired, last_issued_at}]` (캐시).
- 불변식 4: RECEIVE합 − ISSUE합 = on_hand ≥ 0.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w08/W08-01-material.md`
- `- 요구사항: FR-MAT-01·04·05 (간소화) / TC-MAT-001, 002, 004`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `internal/execution/trackout.go` (W07-03)
  - `internal/execution/rework_test.go` (W07-03)
  - `web/src/components/RouteFlow.tsx` (W07-03)
  - `web/src/features/lots/LotDetailPage.tsx` (W07-03)
  - `features/console/TrackOutButton.tsx` (W07-03)
- 후속 작업(W08-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 예약·반납 (V1)
- 입고 화면

## 수용 기준

- [ ] TC-MAT-001 PR-B(15 mL) 동시 2건 → 1 성공·1 MATERIAL_INSUFFICIENT·잔량 5
- [ ] TC-MAT-002 같은 (run, scan_ref) 재차감 → 1회만
- [ ] TC-MAT-004 무작위 1,000건 후 불변식 4
- [ ] PR-C → MATERIAL_EXPIRED
- [ ] 화면: 차감 직후 자재 화면 잔량 갱신

## 확인 명령

```powershell
task gen lint test test-web check-headers
task test-concurrency ROUNDS=100
```

## 주의할 점

- 자재 잔량 캐시를 차감 판정에 쓰지 않는다.

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w08/W08-01-material.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w08-01-material
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W08-01] 자재 슬라이스 (감광막 차감·잔량 캐시·자재 화면)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
