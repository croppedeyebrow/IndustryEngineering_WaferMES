<!--
파일: docs/ai-tasks/w09/W09-02-release-v0.1.0.md
목적: [W09-02] 릴리스 점검과 v0.1.0 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w09/README.md — 9주차 개요
  - docs/ai-tasks/w09/W09-01-demo-release.md — 선행 작업
  - 요구사항: 전체
-->

# [W09-02] 릴리스 점검과 v0.1.0

| 항목 | 내용 |
|---|---|
| 브랜치 | `chore/w09-02-release-v0.1.0` |
| 주차 | 9주차 (02/01 ~ 02/07) — 데모·릴리스 |
| 계획 시간 | 2h |
| 선행 작업 (master 병합 필요) | [W09-01](../w09/W09-01-demo-release.md) `feat/w09-01-demo-release` |
| 관련 요구사항·시험 | 전체 |

## 목표

모든 시험·검증을 한 번에 돌려 결과를 기록하고 v0.1.0을 태그한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | verify 실행 |
| 백엔드 | 전체 시험 |
| 캐싱 | 상태 API 캐시 통계 기록 |
| 통신 | SSE·NOTIFY 재연결 시험 결과 기록 |
| 프론트 | `task test-web`, 데모 화면 점검 |
| 시험 | lint·test·concurrency(1000)·chaos·headers·권한 전수 |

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
```

전체 공정 흐름 시나리오(정상·Q-time·재작업)가 데모에서 끝까지 도는지 마지막으로 확인한다.

## 와이어프레임 (UI/UX)

(화면 변경 없음)

## 개발자 흐름 (DX)

```powershell
task lint test test-web check-headers && task test-concurrency ROUNDS=1000 && task test-chaos
.\bin\wafermes.exe verify
git tag -a v0.1.0 -m "WaferMES MVP"    # master 병합 후 사람이 실행
```

## ERD

이번 작업은 DB 테이블을 만들거나 바꾸지 않는다. 전체 ERD는 [01-아키텍처 5장](../01-아키텍처.md).

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `docs/release-check-v0.1.0.md` | 점검 결과 | DX |
| `docs/WaferMES/05-추적표.csv` | FR–TC 상태 | DX |
| `CHANGELOG.md` | 변경 기록 | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

| 항목 | 명령 | 기준 |
|---|---|---|
| 린트·시험 | `task lint test test-web` | 녹색 |
| 헤더 주석 | `task check-headers` | 0건 |
| 동시성 | `task test-concurrency ROUNDS=1000` | 이중 성공 0, 시간 기록 |
| 강제 종료 | `task test-chaos` | 전 지점 |
| 이력 검증 | `wafermes verify` (데모 후) | 0 |
| 권한 전수 | `go test ./internal/app -run Permission` | 통과 |
| 추적표 | `python scripts/trace_check.py` | TC 없는 FR 0 (미룬 FR은 DEFERRED) |
| 데모 | 대본 완주 | 5분 이내 |

측정 환경(CPU·RAM·Windows 버전·Docker Desktop·PG·Go·Node 버전)과 미룬 FR·V1 계획을 문서 끝에.

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w09/W09-02-release-v0.1.0.md`
- `- 요구사항: 전체`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `seed/demo.yaml` (W09-01)
  - `internal/seed/demo.go` (W09-01)
  - `internal/app/static.go` (W09-01)
  - `web/src/components/DemoBanner.tsx` (W09-01)
  - `docs/demo-script.md` (W09-01)
- 후속 작업(없음)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 새 기능

## 수용 기준

- [ ] 점검 문서 모든 항목에 결과
- [ ] 미통과 항목은 원인·계획 기록

## 확인 명령

```powershell
task lint test test-web check-headers && task test-concurrency ROUNDS=1000 && task test-chaos
```

## 주의할 점

- `scripts/trace_check.py`가 없으면 이 작업에서 만든다 (W01-01 추적표 틀 미포함 시).

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w09/W09-02-release-v0.1.0.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c chore/w09-02-release-v0.1.0
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W09-02] 릴리스 점검과 v0.1.0"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
