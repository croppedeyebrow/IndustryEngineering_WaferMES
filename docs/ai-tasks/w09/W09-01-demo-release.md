<!--
파일: docs/ai-tasks/w09/W09-01-demo-release.md
목적: [W09-01] 데모·배포 슬라이스 (데모 시드·단일 바이너리·README·대본) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w09/README.md — 9주차 개요
  - docs/ai-tasks/w08/W08-03-timeline-verify.md — 선행 작업
  - docs/ai-tasks/w09/W09-02-release-v0.1.0.md — 후속 작업
  - 요구사항: —
-->

# [W09-01] 데모·배포 슬라이스 (데모 시드·단일 바이너리·README·대본)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w09-01-demo-release` |
| 주차 | 9주차 (02/01 ~ 02/07) — 데모·릴리스 |
| 계획 시간 | 5h |
| 선행 작업 (master 병합 필요) | [W08-03](../w08/W08-03-timeline-verify.md) `feat/w08-03-timeline-verify` |
| 관련 요구사항·시험 | — |

## 목표

명령 몇 개로 누구나 데모를 띄운다. 화면은 Go 바이너리에 내장되고, 데모 모드는 Q-time 4분·빠른 장비로 5분 안에 모든 시나리오를 보여준다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `seed --demo`: 데모 라우팅 개정(Q-time 4분) + 미리 배치한 LOT 5개 |
| 백엔드 | `web/dist` embed, `/` 정적 제공(SPA 폴백), `task build` |
| 캐싱 | 정적 파일 `Cache-Control`(해시 파일 1년, index.html no-cache) |
| 통신 | 같은 출처로 화면·API·SSE 제공 (프록시 불필요) |
| 프론트 | 프로덕션 빌드, 데모 안내 배너(데모 모드일 때) |
| 시험 | embed 서빙 시험(/, /lots/x 폴백, /api 404 구분), 데모 시드 후 verify 0건 |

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

데모 LOT 5개가 공정 흐름의 서로 다른 지점(정상, Q-time 진행, 재작업, 보류, 자격 거절)에 미리 놓인다.

## 와이어프레임 (UI/UX)

```
┌ ● DB ● 실시간 · 데모 모드 (Q-time 4분, 장비 100배속) ──────────────── pm01 ┐
│ 데모 LOT: DEMO-1 정상 · DEMO-2 Q-time 진행 · DEMO-3 재작업 · DEMO-4 보류 · DEMO-5 자격 │
└──────────────────────────────────────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
task build                                   # web 빌드 → go build -o bin/wafermes.exe
.\bin\wafermes.exe migrate up && .\bin\wafermes.exe seed && .\bin\wafermes.exe seed --demo
.\bin\wafermes.exe serve                         # http://localhost:8080
python -m sim.mvp0 --base-url http://localhost:8080 --token $env:SIM_TOKEN --speed 600 --equipment CLN-01,FUR-01,LIT-01,ASH-01,ETC-01
```

## ERD

```mermaid
erDiagram
    route_revision ||--o{ q_time_rule : "Q-time"
    route_revision ||--o{ lot : "개정 고정"
    route_revision {
        bigint id PK
        bigint product_rev_id FK
        text code
        int rev
        text status
        int rework_limit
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
| `seed/demo.yaml` | 데모 라우팅·LOT | DB |
| `internal/seed/demo.go` | 데모 시드 (서비스 호출로 LOT 진행) | 백엔드 |
| `internal/app/static.go (+ _test.go)` | embed·SPA 폴백·캐시 헤더 | 백엔드 |
| `Taskfile.yml (수정)` | build (web 빌드 → bin/wafermes.exe) | DX |
| `web/src/components/DemoBanner.tsx` | 데모 배너 | 프론트 |
| `docs/demo-script.md` | 5분 대본 | DX |
| `README.md` | 완성 | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 데모 시드

- 제품·라우팅 rev 2 (rev 1 RETIRED), 단계·이동 동일, Q-time `limit_minutes: 4`. 기존 LOT는 rev 1 고정이라 영향 없음.
- LOT를 **서비스 호출로** 진행시켜 이력이 정상이어야 한다:

| LOT | 상태 |
|---|---|
| DEMO-1 | S10 WAIT |
| DEMO-2 | S10 완료 직후 (Q-time 진행) |
| DEMO-3 | S50 WAIT, rework 1 |
| DEMO-4 | S30 WAIT_DECISION, 보류 THK_OOS |
| DEMO-5 | S20 WAIT (FUR-02 거절 시연) |

- `/system/status`에 `demo: true`.

### 대본 (docs/demo-script.md)

| 시간 | 장면 |
|---|---|
| 0:00 | WIP 현황판 — 공정 카드, Q-time 임박 |
| 0:40 | 작업 콘솔 — DEMO-5 FUR-02 거절, FUR-01 성공, 장비 패널 실시간 |
| 1:30 | DEMO-2 Q-time 경고 토스트 → 초과 보류 → 보류함 재세정 |
| 2:30 | DEMO-3 포토 계측 불합격 → R45 재작업 경로 |
| 3:20 | 터미널 `task test-concurrency ROUNDS=1000` (미리 녹화) |
| 4:00 | LOT 상세 타임라인, `wafermes verify` 0건 |
| 4:40 | 01-아키텍처 구조도 한 장 (잠금 순서·NOTIFY→SSE) |

### README

한 줄 소개, 증명 표(주장→시험 이름→결과), 빠른 실행, 구조도, 잠금 순서, 캐싱·통신 요약, 단순화한 것, 다음 단계(V1).

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w09/W09-01-demo-release.md`
- `- 요구사항: 없음 (기반 코드)`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `db/queries/timeline.sql` (W08-03)
  - `internal/execution/timeline.go` (W08-03)
  - `internal/verify/{replay.go` (W08-03)
  - `cmd/wafermes/verify.go` (W08-03)
  - `web/src/components/Timeline.tsx` (W08-03)
  - `web/src/features/lots/LotDetailPage.tsx` (W08-03)
  - `features/holds/HoldDetail.tsx` (W08-03)
- 후속 작업(W09-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 오프라인 설치 묶음 (V1)
- 영상 편집

## 수용 기준

- [ ] Docker Desktop만 있는 다른 윈도우 PC(또는 리눅스)에서 README대로 10분 안에 데모 기동
- [ ] `/`·`/lots/abc`는 index.html, `/api/v1/없는것`은 404 problem
- [ ] 데모 시드 후 verify 0건
- [ ] 대본 1회 완주

## 확인 명령

```powershell
task build
.\bin\wafermes.exe migrate up && .\bin\wafermes.exe seed --demo && .\bin\wafermes.exe verify
```

## 주의할 점

- (없음)

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w09/W09-01-demo-release.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w09-01-demo-release
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W09-01] 데모·배포 슬라이스 (데모 시드·단일 바이너리·README·대본)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
