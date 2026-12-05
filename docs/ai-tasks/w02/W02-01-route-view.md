<!--
파일: docs/ai-tasks/w02/W02-01-route-view.md
목적: [W02-01] 기준정보·공정 흐름 보기 슬라이스 (스키마·시드·검증·라우팅 캐시·흐름 화면) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w02/README.md — 2주차 개요
  - docs/ai-tasks/w01/W01-03-login.md — 선행 작업
  - docs/ai-tasks/w02/W02-02-lot-start.md — 후속 작업
  - 요구사항: FR-MD-01, FR-MD-02, FR-MD-05 / TC-MD-001, 002, 005
-->

# [W02-01] 기준정보·공정 흐름 보기 슬라이스 (스키마·시드·검증·라우팅 캐시·흐름 화면)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w02-01-route-view` |
| 주차 | 2주차 (12/14 ~ 12/20) — 기준정보 보기·LOT 투입 |
| 계획 시간 | 8h |
| 선행 작업 (master 병합 필요) | [W01-03](../w01/W01-03-login.md) `feat/w01-03-login` |
| 관련 요구사항·시험 | FR-MD-01, FR-MD-02, FR-MD-05 / TC-MD-001, 002, 005 |

## 목표

반도체 7+1단계 라우팅을 데이터로 넣고, 기준정보 관리자·작업자가 화면에서 공정 흐름(단계·이동 규칙·규격·Q-time)을 본다. 승인된 기준정보는 바뀌지 않는다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0003_masterdata`: product/route/step/transition/recipe/spec/sampling/q_time_rule/equipment/capability, 승인 불변 트리거 |
| 백엔드 | `masterdata.LoadRoute`, `ValidateRoute`, `wafermes seed`, `GET /api/v1/routes/active`, `GET /api/v1/routes/{routeRevId}`, `GET /api/v1/equipment` |
| 캐싱 | `route:{id}` 만료 없는 캐시 (승인 개정 불변이므로 무효화 불필요) |
| 통신 | REST 조회만 |
| 프론트 | `features/route/RoutePage` — 공정 흐름도(`components/RouteFlow`), 단계 표, 규격·샘플·Q-time 패널 |
| 시험 | 불변 트리거, 활성 레시피 1개, 검사기 항목별, 시드 2회 실행, RouteFlow Vitest |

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
    class S10,S20,S30,S40,R45,S50,S60,S70 hl
```

이 작업은 **흐름 전체를 데이터로 정의**한다. 굵은 선은 정상 흐름, 점선은 재작업·보류·재세정. 화면의 RouteFlow가 이 그림을 그대로 그린다.

## 와이어프레임 (UI/UX)

```
/master/route   (모든 역할 조회, 메뉴는 기준정보 관리자·생산 관리자)
┌ 라우팅 R-WAFER-DEMO r1 · APPROVED · 재작업 한도 2 ─────────────────────────┐
│ [S10 세정]→[S20 열산화]→[S30 두께계측]→[S40 포토]→[S50 포토계측]→[S60 식각]→[S70 검사]→(완료) │
│      ⏱ 240분 ┘          ↓규격밖:보류        ↑      ↓불합격1·2  ↓3회:보류    ↓결함:보류 │
│                                        [R45 감광막 제거]←┘                              │
├ 선택한 단계: S30 두께 계측 ─────────────────────────────────────────────────┤
│ 공정 THK · 레시피 thk-r1 · 증거 작업자 확인 · 자격 장비 MET-01                │
│ 규격 THK_NM 95.0 ~ 105.0 nm · 샘플 슬롯 1, 7, 13, 19, 25                      │
│ 이동: PASS → S40 / FAIL → 보류(THK_OOS)                                       │
└──────────────────────────────────────────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
go run ./cmd/wafermes migrate up
go run ./cmd/wafermes seed                 # 처음엔 비밀번호·sim 토큰 출력
go run ./cmd/wafermes seed                 # 두 번째: 변화 없음
curl.exe -s -b "$env:TEMP\c.txt" localhost:8080/api/v1/routes/active | jq '.steps[].step_code'
# 라우팅을 바꾸고 싶으면 seed/master.yaml에서 rev를 올린다 (승인 개정은 수정 불가)
```

## ERD

```mermaid
erDiagram
    product_revision ||--o{ route_revision : "제품의 라우팅"
    route_revision ||--|{ route_step : "단계"
    route_revision ||--o{ route_transition : "이동 규칙"
    route_step ||--o{ route_transition : "출발"
    recipe_revision ||--o{ route_step : "레시피"
    route_step ||--o{ spec_limit : "규격"
    route_step ||--o| sampling_plan : "샘플"
    route_revision ||--o{ q_time_rule : "Q-time"
    equipment ||--o{ equipment_capability : "자격"
    product_revision {
        bigint id PK
        text product_code
        int rev
        text status "DRAFT|APPROVED|RETIRED"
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
    recipe_revision {
        bigint id PK
        text process_code
        text code
        int rev
        text status
        jsonb params "material_ml"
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
    q_time_rule {
        bigint id PK
        bigint route_rev_id FK
        bigint from_step_id FK
        bigint to_step_id FK
        int limit_minutes
        numeric warn_ratio
        int reclean_limit
    }
    equipment {
        text id PK
        text name
        text state "E10"
        int version
    }
    equipment_capability {
        text equipment_id PK, FK
        text process_code PK
    }
```

이번 작업에서 **새로 만드는 테이블**: `product_revision`, `route_revision`, `route_step`, `route_transition`, `recipe_revision`, `spec_limit`, `sampling_plan`, `q_time_rule`, `equipment`, `equipment_capability` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0003_masterdata.up.sql / .down.sql` | 기준정보 테이블·불변 트리거 | DB |
| `db/queries/masterdata.sql` | 라우팅·단계·이동·규격·Q-time·장비 조회 | DB |
| `internal/masterdata/{model.go,load.go,validate.go,handlers.go}` | 모델, 캐시된 로더, 검사기, 조회 API | 백엔드 |
| `internal/seed/{model.go,apply.go}` | YAML → DB (한 트랜잭션) | 백엔드 |
| `cmd/wafermes/seed.go` | seed 명령 | 백엔드 |
| `seed/master.yaml` | 공정·장비·사용자·토큰 시드 | DB |
| `web/src/features/route/{RoutePage.tsx,api.ts}` | 공정 흐름 화면 | 프론트 |
| `web/src/components/RouteFlow.tsx (+ .test.tsx)` | 흐름도 컴포넌트 (LOT 상세에서 재사용) | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### DB

01-아키텍처 ERD의 기준정보 테이블. 핵심 제약:

- `route_step` UNIQUE (route_rev_id, step_code), (route_rev_id, seq).
- `route_transition` UNIQUE (from_step_id, judgement, condition); `kind IN (NORMAL,REWORK)` ⇔ to_step_id 있음; `kind=HOLD` ⇔ hold_reason 있음. condition ∈ `ALWAYS | REWORK_LT_LIMIT | REWORK_AT_LIMIT`.
- `recipe_revision` 부분 고유: `(process_code) WHERE status='APPROVED'`.
- 불변 트리거: 부모 개정이 APPROVED면 자식(step·transition·spec·sampling·q_time) 변경 금지, APPROVED 개정 자체는 RETIRED로만 변경.
- `equipment.state` CHECK E10 6개, 기본 STANDBY.

### seed/master.yaml (핵심 부분)

```yaml
# 파일: seed/master.yaml  (헤더 주석 전체는 6장 형식으로)
# 모든 수치는 시연용 가상값
product: { code: WAFER-DEMO, rev: 1 }
recipes:
  - { process: CLN, code: clean, rev: 1 }
  - { process: OXD, code: oxide-demo, rev: 1 }
  - { process: THK, code: thk, rev: 1 }
  - { process: PHO, code: photo, rev: 1, params: { material_ml: 10 } }
  - { process: STRIP, code: strip, rev: 1 }
  - { process: PCD, code: cd, rev: 1 }
  - { process: ETC, code: etch, rev: 1 }
  - { process: INS, code: insp, rev: 1 }
route:
  code: R-WAFER-DEMO
  rev: 1
  rework_limit: 2
  steps:
    - { code: S10, seq: 10, process: CLN, name: 세정, evidence: SIMULATOR }
    - { code: S20, seq: 20, process: OXD, name: 열산화, evidence: SIMULATOR }
    - { code: S30, seq: 30, process: THK, name: 두께 계측, evidence: OPERATOR,
        specs: [{ item: THK_NM, lsl: 95.0, usl: 105.0, unit: nm }], sample_slots: [1, 7, 13, 19, 25] }
    - { code: S40, seq: 40, process: PHO, name: 포토, evidence: SIMULATOR, needs_material: true }
    - { code: R45, seq: 45, process: STRIP, name: 감광막 제거, evidence: SIMULATOR, rework_only: true }
    - { code: S50, seq: 50, process: PCD, name: 포토 계측, evidence: OPERATOR,
        specs: [{ item: CD_NM, lsl: 240, usl: 260, unit: nm }], sample_slots: [1, 7, 13, 19, 25] }
    - { code: S60, seq: 60, process: ETC, name: 식각, evidence: SIMULATOR }
    - { code: S70, seq: 70, process: INS, name: 검사, evidence: OPERATOR,
        specs: [{ item: DEFECT_COUNT, lsl: 0, usl: 3, unit: ea }], sample_slots: all }
  transitions:
    - { from: S10, judgement: PASS, kind: NORMAL, to: S20 }
    - { from: S20, judgement: PASS, kind: NORMAL, to: S30 }
    - { from: S30, judgement: PASS, kind: NORMAL, to: S40 }
    - { from: S30, judgement: FAIL, kind: HOLD, hold_reason: THK_OOS }
    - { from: S40, judgement: PASS, kind: NORMAL, to: S50 }
    - { from: S50, judgement: PASS, kind: NORMAL, to: S60 }
    - { from: S50, judgement: FAIL, condition: REWORK_LT_LIMIT, kind: REWORK, to: R45 }
    - { from: S50, judgement: FAIL, condition: REWORK_AT_LIMIT, kind: HOLD, hold_reason: REWORK_LIMIT }
    - { from: R45, judgement: PASS, kind: NORMAL, to: S40 }
    - { from: S60, judgement: PASS, kind: NORMAL, to: S70 }
    - { from: S70, judgement: PASS, kind: END }
    - { from: S70, judgement: FAIL, kind: HOLD, hold_reason: DEFECT }
  q_time: [{ from: S10, to: S20, limit_minutes: 240, warn_ratio: 0.8, reclean_limit: 1 }]
equipment:
  - { id: CLN-01, name: 세정기, processes: [CLN] }
  - { id: FUR-01, name: 산화로 1, processes: [OXD] }
  - { id: FUR-02, name: 산화로 2, processes: [] }      # 자격 없음 시연용
  - { id: MET-01, name: 두께 계측기, processes: [THK] }
  - { id: LIT-01, name: 노광기 1, processes: [PHO] }
  - { id: LIT-02, name: 노광기 2, processes: [PHO] }
  - { id: ASH-01, name: 애셔, processes: [STRIP] }
  - { id: MET-02, name: CD 계측기, processes: [PCD] }
  - { id: ETC-01, name: 식각기, processes: [ETC] }
  - { id: INS-01, name: 검사기, processes: [INS] }
users:   # op01~op10 OPERATOR, pm01 PRODUCTION_MANAGER, qa01·qa02 QUALITY_APPROVER, md01, aud01, ops01
service_tokens: [{ id: sim-01, roles: [EQUIPMENT_SERVICE] }]
```

- 시드는 `APPROVED`로 넣고 `created_by/approved_by = seed`. 자연키로 있으면 건너뛰고, 내용이 다르면 경고만.
- 비밀번호: `WAFERMES_SEED_PASSWORD` 있으면 그 값, 없으면 무작위 생성 후 처음 생성 때만 출력. `user add` 명령은 계속 둔다.

### 검사기 `ValidateRoute(r) []Issue`

NO_START, UNREACHABLE_STEP, MISSING_PASS, AMBIGUOUS_TRANSITION(REWORK_LT만 있고 AT 없음 등), NO_END, UNBOUNDED_CYCLE(순환에 REWORK_LT_LIMIT 간선 없음 — 강연결요소로 검사), QTIME_STEP_UNKNOWN, SAMPLE_WITHOUT_SPEC. 시드는 Issue가 있으면 전체 롤백.

### 백엔드·캐싱

```go
type Route struct{ ID int64; Code string; Rev int; ReworkLimit int; Steps []Step; ByCode map[string]*Step
                   Transitions map[TransitionKey]Transition; QTimeRules []QTimeRule }
func (s *Service) Route(ctx context.Context, routeRevID int64) (*Route, error) // cache route:{id}, APPROVED만 캐시
```

- `GET /api/v1/routes/active` → 활성 제품의 활성 라우팅 (RouteView: steps[ {step_code, name, process_code, recipe, evidence, rework_only, needs_material, specs, sample_slots, qualified_equipment} ], transitions[], q_time[]).
- `GET /api/v1/equipment` → `[{id, name, state, processes}]` (W04-01에서 실시간 갱신 추가).

### 프론트

- `RouteFlow` props: `route`, `highlight?: string[]`, `current?: string`, `onSelect?(step)`. 정상 흐름은 가로 박스, R45는 S40·S50 아래, 보류 이동은 단계 아래 작은 꼬리표. 순수 CSS·SVG (그래프 라이브러리 쓰지 않음).
- `RoutePage`: 흐름도 + 선택 단계 상세 패널.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w02/W02-01-route-view.md`
- `- 요구사항: FR-MD-01, FR-MD-02, FR-MD-05 / TC-MD-001, 002, 005`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `db/migrations/0002_auth.up.sql` (W01-03)
  - `db/queries/auth.sql` (W01-03)
  - `internal/platform/auth/{password.go` (W01-03)
  - `internal/app/auth_handlers.go` (W01-03)
  - `cmd/wafermes/user.go` (W01-03)
  - `internal/platform/testkit/login.go` (W01-03)
  - `internal/app/permission_test.go` (W01-03)
  - `web/src/features/auth/{LoginPage.tsx` (W01-03)
  - `web/src/app/{AuthGuard.tsx` (W01-03)
- 후속 작업(W02-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 기준정보 작성·승인 API와 편집 화면 (C안 제외)
- 개정 비교

## 수용 기준

- [ ] TC-MD-001 승인 레시피 수정 거부, TC-MD-002 활성 레시피 1개
- [ ] TC-MD-005 검사기 항목별 시험
- [ ] seed 두 번 → 행 수 동일 (단계 8, 이동 12, Q-time 1, 장비 10)
- [ ] `/routes/active` 두 번째 호출은 캐시 적중 (상태 API 통계로 확인)
- [ ] 화면에서 흐름도·단계 상세 표시, RouteFlow Vitest (current·highlight 렌더링)

## 확인 명령

```powershell
go run ./cmd/wafermes seed && go run ./cmd/wafermes seed
task gen lint test test-web check-headers
```

## 주의할 점

- 장비 자격은 process_code 기준 (라우팅 개정과 무관).
- sqlc는 트리거 함수 정의(plpgsql)를 해석하지 못할 수 있다 — 문제가 되면 트리거를 별도 마이그레이션 파일로 두고 sqlc schema 목록에서 제외.

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w02/W02-01-route-view.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w02-01-route-view
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W02-01] 기준정보·공정 흐름 보기 슬라이스 (스키마·시드·검증·라우팅 캐시·흐름 화면)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
