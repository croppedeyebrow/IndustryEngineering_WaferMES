<!--
파일: docs/ai-tasks/README.md
목적: 9주(C안) MVP 개발을 AI와 수직 슬라이스로 진행하기 위한 지시문서 전체 목록과 사용법.
기능: 읽는 순서, 사용법, 브랜치 규칙, 제외 범위, 주차별 작업·브랜치 목록, 핵심 점검 시점
연관:
  - CLAUDE.md — AI 세션 안내
  - docs/ai-tasks/00-초기설정-명령.md — 초기 구조 명령
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙
  - docs/ai-tasks/01-아키텍처.md — 아키텍처
  - docs/ai-tasks/진척.md — 작업 상태 현황판·주간 메모·마일스톤
  - docs/ai-tasks/w01/README.md — 1주차
  - docs/ai-tasks/w02/README.md — 2주차
  - docs/ai-tasks/w03/README.md — 3주차
  - docs/ai-tasks/w04/README.md — 4주차
  - docs/ai-tasks/w05/README.md — 5주차
  - docs/ai-tasks/w06/README.md — 6주차
  - docs/ai-tasks/w07/README.md — 7주차
  - docs/ai-tasks/w08/README.md — 8주차
  - docs/ai-tasks/w09/README.md — 9주차
  - docs/WaferMES/01-WaferMES-기획서.md — 기획서
-->

# WaferMES — AI 코딩 지시문서 모음 (수직 슬라이스)

| 항목 | 내용 |
|---|---|
| 일정 | 2026-12-07 ~ 2027-02-07 (9주, C안) — 상세는 `docs/WaferMES/03-WBS.md` |
| 저장소 | https://github.com/croppedeyebrow/IndustryEngineering_WaferMES |
| 로컬 프로젝트 | `C:\Dev\sideproject\Engineering\WaferMES` (윈도우 네이티브 · PowerShell 7 · Docker Desktop · Taskfile) |
| CI | GitHub Actions ubuntu-latest |
| 작업 수 | 21개 (= 브랜치 21개, 각 작업이 DB~화면 전부) |
| 계획 시간 | 123h / 가용 136h (여유 13h) |
| 결과물 | `v0.1.0` — 데모 가능한 MVP |

## 처음 읽는 순서

1. [00-초기설정-명령](00-초기설정-명령.md) — 빈 컴퓨터에서 저장소 구조 만들기 (W01-01에서 실행)
2. [00-공통규칙](00-공통규칙.md) — 스택·Git·코드·시험·주석 규칙
3. [01-아키텍처](01-아키텍처.md) — 계층·캐싱·통신·이벤트·전체 ERD·파일 구조·반도체 공정 흐름
4. 이번 주 `wNN/README.md` → 작업 문서

## 작업 문서 구성

모든 작업 문서는 같은 순서다: 메타(브랜치·선행) → 목표 → **계층별 구성(DB·백엔드·캐싱·통신·프론트·시험)** → **공정 흐름에서의 위치** → **와이어프레임** → **개발자 흐름(DX)** → **ERD** → **파일 구조** → 상세 명세 → 헤더 주석 연관 정보 → 제외 범위 → 수용 기준 → 확인 명령 → 주의 → AI 지시문 → 완료 체크.

## 쓰는 방법

1. 작업 문서 맨 아래 **"AI에게 줄 지시문"**을 복사해 AI 세션을 시작한다. 한 세션에 작업 하나.
2. AI가 끝내면 사람이 리뷰(00-공통규칙 7장) — 특히 **화면까지 들어왔는지** 브라우저로 확인 → Squash merge → [진척.md](진척.md) 상태를 `병합`으로 갱신.
3. 주말에 주차 README의 "주말 점검" 확인.

## 브랜치 규칙

- `{feat|chore}/wNN-NN-설명`, 최신 master에서 생성, 선행 작업 병합 후 시작
- PR 제목 `[WNN-NN] 제목`, Squash merge 후 브랜치 삭제

## C안에서 뺀 것 (V1 이후)

기준정보 작성·승인 화면, 개정 비교, 오프라인 설치·백업·복원, 자재 예약·반납, Track-in 취소, 장비 연동(FabSim·ESP32), LOT 분할·병합, 장비별 대기 목록, 생산 지표, 부하 시험 보고서, Redis.

## 전체 목록

### [1주차 · 12/07 ~ 12/13 · 기반 슬라이스: 부트스트랩·시스템 상태·로그인](w01/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W01-01](w01/W01-01-repo-bootstrap.md) | 저장소 부트스트랩·헤더 주석 검사 | `chore/w01-01-repo-bootstrap` | 3h | Vite+React+TS 생성, `web/src/{lib,components,features,app}` 폴더 |
| [W01-02](w01/W01-02-system-status.md) | 시스템 상태 슬라이스 (DB·트랜잭션·HTTP·SSE·캐시 골격·상태 표시줄) | `feat/w01-02-system-status` | 7h | `lib/api.ts`(fetch·problem 처리), `lib/sse.ts`(EventSource·재연결 |
| [W01-03](w01/W01-03-login.md) | 로그인 슬라이스 (사용자·세션·역할·로그인 화면) | `feat/w01-03-login` | 6h | `features/auth/LoginPage`, `useMe`, `AuthGuard`(401 → /login |

### [2주차 · 12/14 ~ 12/20 · 기준정보 보기·LOT 투입](w02/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W02-01](w02/W02-01-route-view.md) | 기준정보·공정 흐름 보기 슬라이스 (스키마·시드·검증·라우팅 캐시·흐름 화면) | `feat/w02-01-route-view` | 8h | `features/route/RoutePage`  |
| [W02-02](w02/W02-02-lot-start.md) | LOT 투입·목록 슬라이스 (멱등키·감사·이벤트 버스·실시간 목록) | `feat/w02-02-lot-start` | 8h | `lib/idempotency.ts`(`useIdempotentMutation`), `lib/eventInv |

### [3주차 · 12/21 ~ 12/27 · 작업 콘솔 미리보기·LOT 상세](w03/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W03-01](w03/W03-01-console-preview.md) | 작업 콘솔 미리보기 슬라이스 (스캔·조건 판정기·장비 자격 캐시) | `feat/w03-01-console-preview` | 6h | `features/console/ConsolePage`: 스캔 입력(LOT→장비 포커스 이동), LOT 카드 |
| [W03-02](w03/W03-02-lot-detail.md) | LOT 상세·공정 위치 슬라이스 (라우팅 해석기·다음 공정 미리보기) | `feat/w03-02-lot-detail` | 5h | `features/lots/LotDetailPage`: 헤더, `RouteFlow`(current 강조),  |

### [4주차 · 12/28 ~ 01/03 · Track-in 실행 ★](w04/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W04-01](w04/W04-01-trackin.md) | Track-in 실행 슬라이스 ★ (잠금 순서·동시성·장비 실시간 상태) | `feat/w04-01-trackin` | 10h | 콘솔 [Track-in] 버튼(멱등 변이), 결과 표시(성공·사유 목록·409 새로고침 안내), 콘솔 옆 장 |

### [5주차 · 01/04 ~ 01/10 · 장비 완료·Track-out·계측](w05/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W05-01](w05/W05-01-trackout.md) | 장비 완료·Track-out 슬라이스 (가상 장비·완료 이벤트·다음 공정 이동) | `feat/w05-01-trackout` | 9h | 콘솔 RUN 상태 화면: 장비 완료 표시(실시간), 작업자 확인 체크, [Track-out], 결과(다음 공 |
| [W05-02](w05/W05-02-measurement.md) | 계측 입력 슬라이스 (샘플 슬롯·규격 판정·계측 입력 표) | `feat/w05-02-measurement` | 6h | `features/console/MeasurementTable`  |

### [6주차 · 01/11 ~ 01/17 · 보류·결정·장애 복구](w06/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W06-01](w06/W06-01-holds.md) | 보류·보류함 슬라이스 (보류 생성·다중 보류·실시간 보류함) | `feat/w06-01-holds` | 6h | `features/holds/HoldsPage`(목록·상세 패널), LOT 상세 [수동 보류] 버튼, 목록· |
| [W06-02](w06/W06-02-hold-decision.md) | 보류 결정 슬라이스 (재검·해제·재작업·불합격·동시 결정) | `feat/w06-02-hold-decision` | 5h | `features/holds/DecisionForm`: 결정 종류, 근거 체크박스, 코멘트, 재작업 도착 공 |
| [W06-03](w06/W06-03-resilience.md) | 장애 복구 슬라이스 (강제 종료 시험·재전송·재연결 UX) | `feat/w06-03-resilience` | 5h | `lib/idempotency.ts` 보강: 네트워크 실패 시 '재전송 중…' 표시·같은 키 재시도, 재생  |

### [7주차 · 01/18 ~ 01/24 · Q-time 이중 방어·재작업](w07/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W07-01](w07/W07-01-qtime.md) | Q-time 슬라이스 (타이머·주기 검사·실시간 경고·Q-time 막대) | `feat/w07-01-qtime` | 9h | `components/QTimeBar`(1초마다 남은 시간 계산, 80% 주황·초과 빨강), LOT 목록 Q |
| [W07-02](w07/W07-02-qtime-guard-reclean.md) | Q-time 이중 방어·재세정 슬라이스 | `feat/w07-02-qtime-guard-reclean` | 4h | DecisionForm: QTIME_EXCEEDED 보류면 해제 비활성·재작업 도착 S10 고정·남은 재세정 |
| [W07-03](w07/W07-03-photo-rework.md) | 포토 재작업 슬라이스 (재작업 경로·횟수·화면 표시) | `feat/w07-03-photo-rework` | 3h | LOT 상세 RouteFlow에 재작업 경로 강조(R45 화살표)·'재작업 1/2' 배지, 콘솔 S50 불합 |

### [8주차 · 01/25 ~ 01/31 · 자재·WIP 현황·이력 검증](w08/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W08-01](w08/W08-01-material.md) | 자재 슬라이스 (감광막 차감·잔량 캐시·자재 화면) | `feat/w08-01-material` | 5h | 콘솔 S40에 [자재 스캔] 칸, `features/materials/MaterialsPage`(잔량·유효기 |
| [W08-02](w08/W08-02-wip.md) | WIP 현황판 슬라이스 (집계 쿼리·5초 캐시·이벤트 묶음·현황판) | `feat/w08-02-wip` | 5h | `features/wip/WipPage`: 공정 카드 8개, Q-time 임박 목록, LOT 클릭→상세 |
| [W08-03](w08/W08-03-timeline-verify.md) | 타임라인·이력 검증 슬라이스 (시간순 이력·verify 명령·상세 타임라인) | `feat/w08-03-timeline-verify` | 6h | LOT 상세 `Timeline` 탭 (계측은 펼치기), 보류함 오른쪽 패널에서 재사용 |

### [9주차 · 02/01 ~ 02/07 · 데모·릴리스](w09/README.md)

| 작업 | 제목 | 브랜치 | 시간 | 화면 |
|---|---|---|---|---|
| [W09-01](w09/W09-01-demo-release.md) | 데모·배포 슬라이스 (데모 시드·단일 바이너리·README·대본) | `feat/w09-01-demo-release` | 5h | 프로덕션 빌드, 데모 안내 배너(데모 모드일 때) |
| [W09-02](w09/W09-02-release-v0.1.0.md) | 릴리스 점검과 v0.1.0 | `chore/w09-02-release-v0.1.0` | 2h | `task test-web`, 데모 화면 점검 |

## 핵심 점검 시점

| 날짜 | 확인 | 미달 시 |
|---|---|---|
| 12/13 | 로그인 + 상태 표시줄 실시간 갱신 | W02-02 LOT 목록 필터 미룸 |
| **01/03** | **동시 Track-in 1,000회 이중 성공 0** | W05-02 계측 표 단순화 |
| **01/10** | **화면 조작만으로 LOT 하나 S10→완료** | W08-01 자재를 V1로 |
| 01/24 | Q-time·재작업 시나리오 자동 시험 + 화면 | W08-02 WIP 캐시 단순화 |
| **02/07** | **v0.1.0 태그, 데모 녹화** | — |
