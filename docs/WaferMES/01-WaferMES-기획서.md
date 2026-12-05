<!--
파일: docs/WaferMES/01-WaferMES-기획서.md
목적: WaferMES의 목표·범위·공정 규칙·요구사항·설계·검증을 정의하는 기준 문서.
기능: 개요, 지표, 사용자·권한, 반도체 공정 흐름, 범위, 요구사항(FR), 시나리오, 화면, 데이터·보안, 시스템 구성, 일정, 검증, 리스크, 부록(상태·알고리즘·DDL·API·사유 코드)
연관:
  - docs/WaferMES/03-WBS.md — 9주 일정·작업 분해 (11장 일정의 상세)
  - docs/ai-tasks/README.md — 작업 지시문서 목록
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신·ERD·파일 구조
  - docs/ai-tasks/00-공통규칙.md — 개발 환경·코드 규칙
-->

# WaferMES — 반도체 공정 흐름·생산 실행 — 기획서

| 항목 | 내용 |
|---|---|
| 문서 번호 | PLAN-01 |
| 버전 | 1.2 |
| 작성일 | 2026-12-04 (1.2 개정 2026-12-05) |
| 작성자 | Eyelid (DataGrizzly) |
| 상태 | 착수 준비 (W01 대기) |
| 저장소 | https://github.com/croppedeyebrow/IndustryEngineering_WaferMES (공개) |
| 로컬 경로 | `C:\Dev\sideproject\Engineering\WaferMES` |
| 문서 원본 | `C:\Users\leejaesung\Desktop\Engineering\Dev_Project\P01_WaferMES 문서 모음` |

## 목차

0. 이번 개정에서 바뀐 것
1. 개요와 용어
2. 목표와 성공 지표
3. 사용자, 이해관계자, 권한
4. 실제 산업 공정·기준
5. 범위와 가정
6. 기능과 상세 요구사항
7. 핵심 시나리오 (단계별)
8. 화면 구성
9. 데이터 구성과 보안
10. 시스템 구성과 기술
11. 단계별 계획과 일정
12. 검증 계획
13. 리스크와 대응
14. 예산·자원
15. 학습 계획
16. 포트폴리오 산출물과 데모 대본
17. 연결 문서와 변경 이력
18. 부록 (상태 전이표, 알고리즘, DDL, API 예시, 사유 코드, 미결 사항)

---

## 0. 이번 개정에서 바뀐 것

### v1.2 (2026-12-05)

| # | 바뀐 것 | 내용 |
|---|---|---|
| 1 | 일정 | 18주(MVP 184h) → **9주(MVP 123h, 2027-02-07 마감)**. 운영·부가 기능은 V1으로 (5장 C안 범위) |
| 2 | 작업 방식 | **수직 슬라이스**: 작업 하나에 DB·백엔드·캐싱·통신·프론트·시험 전부 (11장, `docs/ai-tasks/`) |
| 3 | 개발 환경 | **윈도우 네이티브** + PowerShell 7 + Docker Desktop, 명령은 Taskfile, CI는 리눅스(ubuntu) (10장) |
| 4 | 실시간·캐싱 | SSE + PostgreSQL LISTEN/NOTIFY, 서버 메모리 캐시 + 브라우저 쿼리 캐시 추가. 판정은 캐시를 읽지 않음 (10장) |
| 5 | ORM | 금지 명시 (sqlc + 손으로 쓴 SQL) |
| 6 | 저장소 | GitHub `croppedeyebrow/IndustryEngineering_WaferMES`, Go 모듈 경로 동일 |

### v1.1 (2026-12-04)

v1.0을 구현 가능한 수준으로 구체화하면서, 서로 맞지 않던 부분을 아래처럼 정리했다.

| # | v1.0의 문제 | v1.1의 결정 |
|---|---|---|
| 1 | 흐름 규칙은 "Q-time 초과 시 자동 보류 **후 재세정 경로로 보낸다**", 시나리오 ②는 "**품질 담당자 판단으로** 재세정" | **보류는 자동, 재세정은 사람 결정.** 시스템은 보류만 만들고, 품질 담당자가 REWORK(재세정)·REJECT 중 고른다. 자동 경로 변경은 하지 않는다. |
| 2 | LOT 상태에서 HOLD가 WAIT/RUN을 대체("해제 → 원래 상태")해 다중 보류와 충돌 | **보류는 별도 차원.** LOT는 공정 상태(WAIT/RUN)를 유지하고, 활성 보류가 1건 이상이면 `on_hold=true`. 모든 보류가 닫혀야 진행 가능. |
| 3 | 재작업 경로의 "감광막 제거"가 라우팅 단계 목록에 없음 | 재작업 전용 단계 **R45 감광막 제거(STRIP)** 를 라우팅에 추가 (정상 흐름에서는 지나가지 않음). |
| 4 | 재작업 "한도 2회를 넘기면 보류"의 셈 기준이 모호 | 포토 계측 **불합격 1·2번째 → 재작업, 3번째 → 보류(REWORK_LIMIT)**. |
| 5 | F-11 오프라인 설치는 MVP, 11장 V1 단계에도 "오프라인 설치" | **MVP에서 만들고, V1에서 장애·폐쇄망 시험으로 검증**한다. |
| 6 | 일정표의 "MVP (W01~W06)"이 12~19주와 맞지 않음 | **W는 주(week)가 아니라 작업 묶음(Work package)** 번호다. 달력 일정은 11장에 따로 둔다. |
| 7 | 장비 행 잠금 외에 타이머·자재·보류 행의 잠금 순서가 없음 | **전역 잠금 순서**를 정의 (18장 B). |

---

## 1. 개요와 용어

### 프로젝트 요약

> LOT가 공정 흐름(라우팅)을 따라 이동하는 전 과정을 관리하는 MES.
> 작업 시작·완료, 장비·레시피 확인, 대기 시간 제한, 재작업, 보류, 자재, 검사를 하나의 이력으로 잇는다.

| 항목 | 내용 |
|---|---|
| 분야 | 스마트팩토리 (반도체 팹) |
| 우선순위 | P0 · 첫 대표작 |
| 목표 직무 | MES·스마트팩토리 백엔드 개발자 |
| 언어 | Go, PostgreSQL, React(화면), Python(장비 시뮬레이터·검사 심화) |
| 개발 환경 | Windows 네이티브 · PowerShell 7 · Docker Desktop · Taskfile / CI는 GitHub Actions ubuntu |
| 저장소 | https://github.com/croppedeyebrow/IndustryEngineering_WaferMES |
| 한 줄 소개 (면접용) | "라우팅을 데이터로 정의하고, 동시 요청·재시작에도 생산 기록이 틀리지 않음을 시험으로 증명한 반도체 MES" |

### 기획 목적

- 반도체 MES의 핵심인 **공정 흐름 관리**(라우팅, 작업 시작·완료, 대기 시간 제한, 재작업, 보류)를 실제 업무 규칙대로 구현한다.
- 동시 요청·장애·재시작에서도 생산 기록이 틀리지 않는다는 것을 시험으로 증명한다.
- 첫 지원용 데모로, 요구사항 → 설계 → 시험 → 결과가 이어진 문서 세트를 함께 낸다.

### 왜 만드나 (해결할 문제 → 이 프로젝트의 답)

| 현장 문제 | 시스템의 답 | 증명 방법 |
|---|---|---|
| LOT가 지금 어느 공정에 있는지, 왜 멈췄는지 바로 알기 어렵다 | LOT당 현재 위치 1개 + 보류 사유 코드 + 시간순 이력 | SCR-01·02, TC-LOT-003 |
| 순서를 건너뛰거나 허용되지 않은 장비·레시피로 작업된다 | Track-in 5조건을 잠금 뒤 재확인, 위반 시 사유 코드로 거절 | TC-EXE-001~004 |
| 세정 뒤 산화까지 대기 한도를 넘긴 LOT가 진행된다 | 타이머 작업 + Track-in 직접 계산의 이중 방어 | TC-QT-001~005 |
| 재작업·분할 LOT의 이력이 끊긴다 | 시도(attempt) 번호, 재작업 카운터, 계보 테이블 | TC-RW-001~003, TC-GEN-001 |
| 자재 이중 차감, 검사·보류가 작업 기록과 따로 논다 | 자재 원장 고유키, 보류·자재·작업을 run_id로 연결 | TC-MAT-001~004 |

### 용어

| 용어 | 뜻 | 이 프로젝트에서 |
|---|---|---|
| LOT | 함께 처리되는 웨이퍼 묶음 | 25장 고정. `LOT-YYMMDD-NNN` |
| 웨이퍼 | 개별 기판 | `{lot_id}-{slot:02}` (슬롯 1~25) |
| 라우팅(Route) | 제품이 거치는 공정 순서와 이동 규칙 | `route_revision` + `route_step` + `route_transition` |
| 공정 단계(Step) | 라우팅 안의 한 공정 | 10단위 번호(S10, S20…)로 사이 삽입 여유 |
| Track-in / Track-out | 작업 시작 / 완료 등록 | API 2개, 각각 한 트랜잭션 |
| WIP | 공정 중인 재공 LOT | 공정별 WAIT·RUN·보류 수 |
| Q-time | 두 공정 사이 최대 대기 시간 | S10 완료 → S20 시작 240분 |
| 재작업(Rework) | 불합격 LOT를 앞 공정으로 되돌려 다시 처리 | S50 불합격 → R45 → S40 |
| 보류(Hold) | LOT 진행을 막는 품질 조치 | 다중 보류 허용, 사람이 결정 |
| 레시피 | 장비 처리 조건 묶음 | 개정 단위로 관리, 승인 뒤 불변 |
| 장비 자격(Capability) | 공정별 사용 가능 장비 | `(equipment, step)` 쌍 |
| 시도(Attempt) | 같은 LOT가 같은 공정을 몇 번째 수행하는지 | 재작업·재세정 때 증가 |
| execution_ref | 장비에 보낸 작업 지시의 ID | SEMI E40 Process Job ID에 대응 |
| 멱등키 | 같은 요청을 여러 번 보내도 한 번만 반영하는 키 | `Idempotency-Key` 헤더 |
| inbox / outbox | 외부 이벤트 수신·발신 대기 테이블 | 중복 수신 차단, 트랜잭션과 발신 분리 |

---

## 2. 목표와 성공 지표

| 구분 | 지표 | 목표 | 측정 방법 |
|---|---|---|---|
| 기능 | MVP 필수 요구사항 구현율 | 100% (FR 기준) | 추적표에서 FR별 통과 TC 존재 여부 |
| 정합성 | 순서·장비·레시피 위반 Track-in 통과 | 0건 | 위반 케이스 조합 시험(TC-EXE-001~004) + 무작위 1,000건 퍼징 |
| 정합성 | Q-time 초과 LOT의 열산화 Track-in 통과 | 0건 | 가짜 시계로 경계값(239:59, 240:00, 240:01) 시험, 타이머 작업 정지 상태 시험 |
| 동시성 | 같은 장비 동시 Track-in 이중 성공 | 0건 | 50 고루틴 동시 출발, 1,000회 반복 |
| 동시성 | 자재 이중 차감·음수 잔액 | 0건 | 동시 신청 + 재전송, 원장 합계와 잔액 대조 |
| 성능 (V1 보고서) | Track-in/out 응답 p95 | 1초 이하 | k6, LOT 200개·가상 작업자 10명·30분 |
| 성능 | (참고) 잠금 대기 p95 | 기록만 | `pg_stat_activity` 샘플링 + 애플리케이션 계측 |
| 운영 (V1) | 인터넷 차단 설치 | 성공, 외부 호출 0건 | `--network none` VM에서 설치 스크립트 실행 |
| 운영 (V1) | 복원 시간 (DB 200 LOT + 파일) | 10분 이하 | 백업 → 새 VM 복원 → 검증 스크립트까지 측정 |
| 문서 | 시험 항목이 없는 요구사항 | 0개 | 추적표 자동 검사 스크립트 |
| 학습 | 라우팅·Q-time·멱등성·잠금 순서 설명 | 5분 데모 가능 | 16장 데모 대본 녹화 |

---

## 3. 사용자, 이해관계자, 권한

### 사용자

| 사용자 | 하는 일 | 가장 중요한 것 |
|---|---|---|
| 현장 작업자 | LOT 스캔, 작업 시작·완료, 계측값 입력 | 빠르고 틀리지 않는 판단, 거절 이유가 명확함 |
| 생산 관리자 | LOT 투입, WIP·병목 확인, 우선순위 조정 | 어디가 막혔는지 한눈에 |
| 품질 담당자 | 보류 판단, 재작업·불합격 결정, LOT 분할 | 판단 근거가 한 화면에 |
| 기준정보 관리자 | 라우팅·레시피·규격 개정 | 진행 중 LOT에 영향 없이 개정 |
| 시스템 운영자 | 설치·백업·복원·장애 대응 | 재현 가능한 절차 |
| 채용 담당자·면접관 | 포트폴리오 평가 | 요구사항–설계–시험 연결 |

### 누가 무엇을 판단하나

| 사용자 | 판단할 것 | 근거 |
|---|---|---|
| 현장 작업자 | 이 LOT를 이 장비에 올려도 되나 | 현재 공정, 장비 자격·상태, 레시피, Q-time 남은 시간 |
| 생산 관리자 | 어디가 막혀 있나, 무엇부터 처리하나 | 공정별 대기 LOT, Q-time 임박 LOT, 장비 상태 |
| 품질 담당자 | 보류 유지, 재검, 해제 중 무엇을 할까 | 계측값·규격, 검사 결과, 재작업 이력 |
| 시스템 운영자 | 장애 뒤 무엇을 복구해야 하나 | 수신·발신 대기 기록, 재처리 상태, 로그 |

### 권한 매트릭스

O = 허용, — = 불가, R = 조회만

| 행위 | 작업자 | 생산 관리자 | 품질 승인자 | 기준정보 관리자 | 감사자 | 장비 서비스 | 운영자 |
|---|---|---|---|---|---|---|---|
| LOT 투입 | — | O | — | — | — | — | — |
| Track-in / Track-out | O | O | — | — | — | — | — |
| 계측값 입력 | O | — | O | — | — | — | — |
| 자재 투입·반납 | O | O | — | — | — | — | — |
| 우선순위 변경 | — | O | — | — | — | — | — |
| 수동 보류 생성 | O | O | O | — | — | — | — |
| 보류 결정 (해제·재검·재작업·불합격) | — | — | O | — | — | — | — |
| LOT 분할 (V1) | — | — | O | — | — | — | — |
| 기준정보 초안 작성 | — | — | — | O | — | — | — |
| 기준정보 승인 | — | — | O | — (작성자 본인 승인 금지) | — | — | — |
| 장비 상태 변경 | — | O | — | — | — | O (이벤트로만) | — |
| 장비 이벤트 송신 | — | — | — | — | — | O | — |
| 이력·감사 조회 | R(자기 공정) | R | R | R | R(전체) | — | R |
| 백업·복원·재처리 | — | — | — | — | — | — | O |

- 기준정보는 **작성자와 승인자를 분리**한다 (4-eyes). 같은 사람이 초안과 승인을 할 수 없다.
- 장비 서비스 계정은 `/internal/v1/*` 만 호출할 수 있고 DB 직접 접근 권한이 없다.

---

## 4. 실제 산업 공정·기준

### MES가 맡는 일

MES 기능 분류(MESA-11)를 기준으로, 이 프로젝트가 어디까지 하는지 정했다.

| MES 기능 | 이 프로젝트에서 하는 일 | 단계 |
|---|---|---|
| 공정 관리 | 라우팅(공정 순서·분기·재작업 경로), 공정별 조건 | MVP |
| 제품 추적·계보 | LOT·웨이퍼 이동 이력 | MVP |
| 제품 추적·계보 | LOT 분할·병합 | V1 |
| 자원 할당·상태 | 장비 상태, 공정별 사용 가능 장비(장비 자격) | MVP |
| 문서 관리 | 제품·라우팅·레시피·규격 개정 | MVP |
| 데이터 수집 | 장비 시작·완료, 계측값 | MVP 고정 입력, V1 FabSim |
| 품질 관리 | 계측 규격 판정, 검사, 보류·해제 | MVP |
| 품질 관리 | SPC 관리도 | 심화 |
| 디스패칭 | 장비별 대기 LOT 목록과 우선순위 | V1 |
| 성과 분석 | 사이클 타임, 공정별 대기 시간, 수율 | V1 |
| 자원(자재) | 소모성 자재 투입 원장 | MVP (포토 공정 1곳) |
| 작업 스케줄링 | 하지 않음 (APS 영역) | 제외 |
| 인력·유지보수 관리 | 역할 권한만 | 제외 |

### 공정 흐름

실제 팹 공정은 수백 단계다. 아래는 **흐름 규칙을 보여주기 위해 단순화한 라우팅**이다. 정상 흐름 7단계 + 재작업 전용 1단계.

```mermaid
flowchart LR
    S10["S10 세정"] --> S20["S20 열산화"]
    S20 --> S30["S30 두께 계측"]
    S30 --> S40["S40 포토"]
    S40 --> S50["S50 포토 계측"]
    S50 --> S60["S60 식각"]
    S60 --> S70["S70 검사"]
    S70 --> DONE["완료"]
    S50 -.->|"불합격 1·2회"| R45["R45 감광막 제거<br/>(재작업 전용)"]
    R45 -.-> S40
    S50 -.->|"불합격 3회째"| HOLD["보류"]
    S30 -.->|"규격 밖"| HOLD
    S70 -.->|"결함"| HOLD
    S10 -.->|"Q-time 240분 초과"| HOLD
    HOLD -.->|"품질 결정: 재세정"| S10
```

### 공정별 상세 (가상값)

모든 수치는 **시연용 가상값**이다. 실제 공정값이 아니다.

| 단계 | 공정 코드 | 장비 (가상) | 레시피 | 계측·확인 항목 | 규격 (가상) | 샘플 | 표준 처리 시간 |
|---|---|---|---|---|---|---|---|
| S10 | CLN | CLN-01 | clean-r1 | 완료 시각 → Q-time 시작 | — | — | 30분 |
| S20 | OXD | FUR-01 (FabSim, V1부터 ESP32) | oxide-demo-r1 | Q-time 안, 레시피, 장비 실행 증거 | — | — | 120분 |
| S30 | THK | MET-01 | thk-r1 | 산화막 두께 (nm) | 95.0 ~ 105.0 | 25장 중 5장 (슬롯 1·7·13·19·25) | 15분 |
| S40 | PHO | LIT-01 | photo-r1 | 레시피, 감광막 자재 투입 | — | — | 45분 |
| R45 | STRIP | ASH-01 | strip-r1 | 감광막 제거 완료 | — | — | 20분 |
| S50 | PCD | MET-02 | cd-r1 | 선폭 CD (nm) | 240 ~ 260 | 25장 중 5장 | 15분 |
| S60 | ETC | ETC-01 | etch-r1 | 레시피 | — | — | 60분 |
| S70 | INS | INS-01 (심화: 카메라·모델) | insp-r1 | 웨이퍼당 결함 수 | 웨이퍼당 3개 이하 | 25장 전수 | 30분 |

- 장비는 공정당 1대가 기본이고, **S20·S40만 2대**(FUR-02, LIT-02)를 두어 장비 선택·자격 거절·대기 목록을 시연한다. FUR-02는 S20 자격이 없는 상태로 시작해 "자격 없는 장비" 시나리오에 쓴다.
- 실제 열산화로는 여러 LOT를 한 번에 처리하는 배치 장비지만, 이 프로젝트는 **장비 1대 = 동시에 LOT 1개**로 단순화한다. (배치는 미결 사항 18장 H)

### 이동 규칙 (route_transition)

| 출발 | 판정 결과 | 도착 | 종류 | 부수 효과 |
|---|---|---|---|---|
| S10 | PASS | S20 | NORMAL | Q-time 타이머 QT-01 시작 (240분) |
| S20 | PASS | S30 | NORMAL | QT-01 정지 (Track-in 시점에 이미 정지) |
| S30 | PASS | S40 | NORMAL | — |
| S30 | FAIL | (현재 위치 유지) | HOLD | 보류 THK_OOS |
| S40 | PASS | S50 | NORMAL | 자재 확정 차감 |
| S50 | PASS | S60 | NORMAL | — |
| S50 | FAIL & rework_count < 2 | R45 | REWORK | rework_count + 1 |
| S50 | FAIL & rework_count = 2 | (현재 위치 유지) | HOLD | 보류 REWORK_LIMIT |
| R45 | PASS | S40 | NORMAL | S40 attempt + 1 |
| S60 | PASS | S70 | NORMAL | — |
| S70 | PASS | COMPLETED | END | — |
| S70 | FAIL | (현재 위치 유지) | HOLD | 보류 DEFECT + 재검 작업 |
| (Q-time 초과) | — | (현재 위치 유지) | HOLD | 보류 QTIME_EXCEEDED |
| (보류 결정 REWORK, 사유 QTIME) | — | S10 | RECLEAN | reclean_count + 1 (한도 1회), 새 attempt |

"현재 위치 유지"는 LOT가 판정한 공정의 **다음 대기 위치로 옮기지 않는다**는 뜻이다. 보류된 LOT는 판정 공정 뒤 대기 상태(`WAIT_DECISION`)로 남는다. 자세한 상태는 18장 A.

### 흐름 규칙

- **Q-time (대기 시간 제한):**
  - 시작: S10 Track-out 확정 시각 (서버 시각).
  - 정지: S20 Track-in 확정 시각.
  - 경고: 경과 80% (192분 = 3시간 12분). 대기 목록 맨 위, 화면 주황.
  - 초과: 240분 이상. 자동 보류 `QTIME_EXCEEDED`. **경로 변경은 품질 담당자 결정**.
  - 보류 중에도 시계는 멈추지 않는다 (실제 팹과 같음). 해제(RELEASE)를 택해도 Track-in 직접 계산이 다시 막으므로, 초과 LOT는 사실상 재세정·불합격만 가능하다. 예외 승인은 V1 이후 미결 사항.
  - 재세정 한도: LOT당 1회. 두 번째 초과는 REJECT만 가능.
- **재작업:** S50 불합격 1·2회째는 R45 → S40. 3회째 불합격은 보류 `REWORK_LIMIT`. 재작업마다 S40·S50의 attempt가 1씩 오른다.
- **샘플링:** 계측 공정은 샘플 슬롯 5장 전부 입력해야 Track-out 가능. 5장 모두 규격 안이면 PASS, 하나라도 밖이면 FAIL.
- **장비 자격:** 공정마다 쓸 수 있는 장비가 정해져 있다. 다른 장비로는 작업을 시작할 수 없다.
- **장비 상태:** Track-in은 장비가 E10의 `STANDBY`일 때만 가능. Track-in 시 `PRODUCTIVE`, Track-out 시 `STANDBY`로 바뀐다.

---

## 5. 범위와 가정

**포함**

- 제품 1개, 정상 7단계 + 재작업 1단계 라우팅 1개
- 가상 장비 공정마다 1대 (S20·S40은 2대), 그중 열산화는 FabSim
- LOT 25장 단위, 웨이퍼 ID 추적
- 한국어 화면, 단일 공장·단일 시간대 (Asia/Seoul 표시, 저장은 UTC)

**제외**

- 실제 수백 공정, 실제 레시피·규격값
- 생산 계획 최적화(APS), 반송 자동화(AMHS), 레티클 관리
- 구매·회계, 실제 팹 연결
- 모델이 자동으로 합격시키는 기능
- 배치 장비(여러 LOT 동시 처리), 다국어, 다중 공장

**MVP(9주, C안) 범위 조정**

| 기능 | 기획 단계 | 9주 MVP에서 | 이유 |
|---|---|---|---|
| F-01 기준정보 개정 | MVP | 시드 YAML + 조회 화면·불변 트리거만. 편집·승인 화면, 개정 비교는 V1 | 일정 |
| F-08 자재 | MVP | Track-out 때 차감만. 예약·반납은 V1 | 일정 (이중 차감 방어는 유지) |
| F-11 오프라인 설치·복원 | MVP | V1 | 일정 |
| Track-in 취소 | MVP | V1 | 일정 |
| 부하 시험 보고서 | V1 | V1 (변경 없음) | — |
| **유지** | — | 동시성 방어, 멱등키, Q-time 이중 방어, 감사, 강제 종료 시험, 이력 재생 검증 | 프로젝트 핵심 |

**가정**

| 가정 | 깨지면 |
|---|---|
| 작업자는 USB 스캐너(키보드 입력)로 LOT·장비·자재 ID를 입력한다 | 화면 입력 칸 수동 입력으로 대체 |
| 개발은 윈도우 PC 한 대 (Docker Desktop), 배포·CI는 리눅스 컨테이너 | 같은 Taskfile로 리눅스에서도 실행 |
| 서버 1대, PostgreSQL 1대 (복제 없음) | 고가용성은 범위 밖, 복원 시간으로 대신 증명 |
| 개발 노트북은 GPU 없음, 고성능 시뮬레이션 불가 | 검사 모델은 CPU 경량 모델로 한정 |
| 주 12시간 작업 | 11장 일정 재산정 |

---

## 6. 기능과 상세 요구사항

### 기능 목록

| ID | 기능 | 설명 | 단계 |
|---|---|---|---|
| F-01 | 기준정보 개정 관리 | 제품·라우팅·레시피·규격·Q-time·장비 자격을 개정 단위로 관리, 승인 후 불변 | MVP (편집 화면 V1) |
| F-02 | LOT 투입 | 개정 고정, 웨이퍼 25장 ID 등록 | MVP |
| F-03 | Track-in | 5가지 조건 확인, 위반 시 사유 코드로 거절 | MVP |
| F-04 | Track-out·다음 공정 결정 | 계측 판정 → 다음 공정 / 재작업 / 보류 | MVP |
| F-05 | Q-time 관리 | 타이머, 80% 경고, 초과 시 자동 보류 | MVP |
| F-06 | 재작업 관리 | 재작업 경로, 횟수 한도 | MVP |
| F-07 | 품질 보류·결정 | 다중 보류, 재검·해제·재작업·불합격 | MVP |
| F-08 | 자재 투입 | 포토 감광막 투입, 잔액 관리 | MVP (예약 V1) |
| F-09 | WIP 현황·LOT 이력 | 공정별 현황, 시간순 이력 | MVP |
| F-10 | 감사·권한 | 역할별 권한, 모든 쓰기 감사 기록 | MVP |
| F-11 | 오프라인 설치·복원 | 이미지 묶음, 백업·복원 | V1 |
| F-12 | 장비 연동 | FabSim 작업 지시·시작·완료 이벤트 | V1 |
| F-13 | LOT 분할·병합 | 계보 기록 | V1 |
| F-14 | 장비별 대기 목록 | Q-time 임박 우선 정렬 | V1 |
| F-15 | 생산 지표 | 사이클 타임, 공정별 대기, 수율 | V1 |
| F-16 | 검사 모델 | CPU 결함 검출, 검토 후보로만 | 심화 |
| F-17 | SPC 관리도 | 두께·선폭 관리도와 이탈 알림 | 심화 |

### MVP 상세 요구사항

SRS(01-SRS)의 FR 번호 초안이다. 각 FR은 검증 TC와 1:1 이상으로 연결한다 (12장).

**F-01 기준정보 개정 관리**

| FR | 요구사항 | 수용 기준 |
|---|---|---|
| FR-MD-01 | 기준정보는 DRAFT → APPROVED → RETIRED 상태를 가진다 | APPROVED 행의 UPDATE는 DB 트리거가 거부 |
| FR-MD-02 | 공정별 활성(APPROVED, 미폐기) 레시피 개정은 하나 | 두 번째 승인 시 이전 개정 자동 RETIRED, 부분 고유 인덱스로 보장 |
| FR-MD-03 | 작성자와 승인자는 달라야 한다 | 같은 사용자 승인 시 403 `SELF_APPROVAL` |
| FR-MD-04 | 라우팅 개정 비교 화면에서 단계·이동 규칙·Q-time 차이를 보여준다 | 추가·삭제·변경 3색 표시 |
| FR-MD-05 | 승인 시 라우팅 무결성을 검사한다 | 도달 불가 단계, 판정별 도착 중복, 끝 없는 순환 → 승인 거부 |

**F-02 LOT 투입**

| FR | 요구사항 | 수용 기준 |
|---|---|---|
| FR-LOT-01 | 투입 시 제품·라우팅 개정을 LOT에 고정한다 | 이후 라우팅 개정이 승인돼도 기존 LOT의 경로는 불변 |
| FR-LOT-02 | 웨이퍼 25장을 슬롯 1~25로 등록한다 | 웨이퍼 ID 고유, 장수 ≠ 25이면 422 |
| FR-LOT-03 | 투입 직후 상태는 S10 WAIT | 이력에 `LotStarted` 1건 |

**F-03 Track-in**

| FR | 요구사항 | 수용 기준 |
|---|---|---|
| FR-EXE-01 | 5가지 조건(18장 B)을 잠금 뒤 다시 확인한다 | 조건별 사유 코드 422 |
| FR-EXE-02 | 요청에 `expected_version`을 받는다 | LOT 버전이 다르면 409 `VERSION_CONFLICT` |
| FR-EXE-03 | 같은 장비에 RUN 중인 LOT가 있으면 거절 | 422 `EQUIPMENT_BUSY`, 동시 50요청 중 1건만 성공 |
| FR-EXE-04 | 거절 응답은 실패한 조건 **전부**를 반환한다 | 작업자 화면에 체크 목록으로 표시 |
| FR-EXE-05 | 성공 시 operation_run, 이력, 장비 상태, 감사, outbox를 한 트랜잭션으로 쓴다 | 중간 강제 종료 시 부분 반영 0건 |

**F-04 Track-out**

| FR | 요구사항 | 수용 기준 |
|---|---|---|
| FR-EXE-06 | 장비 완료 증거가 있어야 한다 | MVP: 시뮬레이터 완료 보고 또는 작업자 확인, V1 FabSim 공정은 COMPLETED 이벤트만 인정 |
| FR-EXE-07 | 계측 공정은 샘플 슬롯 전부 입력해야 한다 | 누락 시 422 `MEASUREMENT_MISSING` + 누락 슬롯 목록 |
| FR-EXE-08 | 판정 결과로 이동 규칙 하나를 고른다 | 판정별 도착이 0개 또는 2개 이상이면 500이 아니라 승인 단계(FR-MD-05)에서 막혀 있어야 함 |
| FR-EXE-09 | 같은 LOT 동시 Track-out은 1건만 성공 | 두 번째는 409 또는 멱등 응답 |

**F-05 Q-time**

| FR | 요구사항 | 수용 기준 |
|---|---|---|
| FR-QT-01 | 출발 공정 Track-out 때 타이머를 만든다 | `q_time_timer` ACTIVE 1건, 만료 시각 = 시작 + 240분 |
| FR-QT-02 | 타이머 작업은 30초마다 경고·초과를 판정한다 | 경고 지연 ≤ 30초, 초과 보류 지연 ≤ 30초 |
| FR-QT-03 | Track-in 때 서버 시각으로 직접 다시 계산한다 | 타이머 작업을 멈춘 상태에서도 초과 LOT 거절 |
| FR-QT-04 | 도착 공정 Track-in 때 타이머를 STOPPED로 닫는다 | 남은 시간 기록 |

**F-06 재작업**

| FR | 요구사항 | 수용 기준 |
|---|---|---|
| FR-RW-01 | 재작업 횟수를 LOT·재작업 루프별로 센다 | `lot.rework_count` + 이력 |
| FR-RW-02 | 한도 초과 시 보류 | 3번째 불합격 → `REWORK_LIMIT` |
| FR-RW-03 | 재작업으로 돌아온 공정은 attempt를 올린다 | (lot, step, attempt) 고유 위반 0건 |

**F-07 품질 보류·결정**

| FR | 요구사항 | 수용 기준 |
|---|---|---|
| FR-HLD-01 | 한 LOT에 보류 여러 건 가능 | 모든 보류가 RESOLVED여야 진행 |
| FR-HLD-02 | 결정은 RECHECK / RELEASE / REWORK / REJECT | REJECT → SCRAPPED (되돌릴 수 없음) |
| FR-HLD-03 | 결정 시 `expected_hold_version`과 근거(코멘트 + 계측·검사 참조 1개 이상) 필수 | 없으면 422 `EVIDENCE_REQUIRED`, 버전 불일치 409 |
| FR-HLD-04 | 결정 이력은 추가만 가능 | UPDATE·DELETE 트리거 거부 |
| FR-HLD-05 | 늦게 도착한 과거 결과는 이력에만 추가하고 현재 판정을 바꾸지 않는다 | attempt가 현재보다 작으면 `superseded=true` |

**F-08 자재**

| FR | 요구사항 | 수용 기준 |
|---|---|---|
| FR-MAT-01 | S40 Track-in 때 감광막 자재 LOT 스캔 → 10 mL 예약 | 가용량(on_hand − reserved) 부족 시 422 `MATERIAL_INSUFFICIENT` |
| FR-MAT-02 | S40 Track-out 때 예약분 확정 차감 | on_hand −10, reserved −10 |
| FR-MAT-03 | Track-in 취소·장비 중단 시 예약 해제 | RELEASE 원장 1건 |
| FR-MAT-04 | 같은 (run_id, scan_ref) 재전송은 한 번만 반영 | 원장 고유키 위반 → 기존 결과 반환 |
| FR-MAT-05 | 유효기간 지난 자재 LOT 사용 금지 | 422 `MATERIAL_EXPIRED` |

**F-09 WIP·이력**

| FR | 요구사항 | 수용 기준 |
|---|---|---|
| FR-WIP-01 | 공정별 WAIT·RUN·보류 수, Q-time 임박 수 | 200 LOT 기준 응답 300ms 이하 |
| FR-WIP-02 | LOT 타임라인: 이동·Track-in/out·계측·보류·결정·자재를 시간순 한 목록으로 | 이력 재생으로 현재 상태를 다시 계산하면 `lot` 행과 일치 |

**F-10 감사·권한**

| FR | 요구사항 | 수용 기준 |
|---|---|---|
| FR-SEC-01 | 모든 쓰기 요청은 감사 기록 1건 이상 | 누가·언제·무엇을·이전값·이후값·request_id |
| FR-SEC-02 | 권한 매트릭스(3장) 외 행위는 403 | 역할×엔드포인트 전수 시험 |
| FR-SEC-03 | 같은 멱등키 + 다른 본문은 409 | `IDEMPOTENCY_KEY_REUSED` |

**F-11 설치·복원**

| FR | 요구사항 | 수용 기준 |
|---|---|---|
| FR-OPS-01 | 이미지·마이그레이션·시드를 tar 묶음 하나로 배포 | SHA-256 체크섬 파일 동봉, 설치 스크립트가 검증 |
| FR-OPS-02 | 백업은 DB 덤프 + 첨부 파일 + 버전 정보 | `wafermes backup` 한 명령 |
| FR-OPS-03 | 복원 후 무결성 검사 | 이력 재생 결과 = 현재 상태, outbox 미발신 수 보고 |

---

## 7. 핵심 시나리오 (단계별)

각 단계에 **시스템이 쓰는 데이터**를 함께 적는다. 시험 케이스는 이 표를 그대로 옮긴다.

### ① 정상 흐름

| # | 행위자 | 행동 | 시스템 처리 | 기록 |
|---|---|---|---|---|
| 1 | 생산 관리자 | LOT 투입 | 라우팅 r1 고정, 웨이퍼 25장 생성 | lot(S10, WAIT), wafer×25, lot_history `LotStarted` |
| 2 | 작업자 | LOT·장비 CLN-01 스캔, Track-in | 5조건 통과 | operation_run(attempt 1, RUNNING), equipment PRODUCTIVE, `LotTrackedIn` |
| 3 | 시뮬레이터 | 완료 보고 | 완료 증거 기록 | operation_run.completed_at |
| 4 | 작업자 | Track-out | 판정 PASS → S20 | lot(S20, WAIT), q_time_timer ACTIVE, `LotTrackedOut`, `LotMoved` |
| 5 | … | S20~S70 반복 | 계측 공정은 5장 입력 | measurement×5 |
| 6 | 작업자 | S70 Track-out PASS | END 규칙 | lot COMPLETED |

### ② Q-time 초과

| # | 시각 (S10 완료 기준) | 일어나는 일 | 기록 |
|---|---|---|---|
| 1 | 0:00 | S10 Track-out, 타이머 시작 | q_time_timer(expire_at = +240분) |
| 2 | 3:12 | 타이머 작업이 경고 | timer.warned_at, `QTimeWarning`, SCR-01 주황 표시 |
| 3 | 4:00 | 타이머 작업이 초과 판정 | quality_hold(QTIME_EXCEEDED, OPEN), lot.on_hold = true, `QTimeExceeded`, `QualityHoldOpened` |
| 4 | 4:05 | 작업자가 FUR-01에 Track-in 시도 | 422 `LOT_ON_HOLD`, `QTIME_EXCEEDED` 두 사유 반환 |
| 5 | 4:30 | 품질 담당자가 REWORK(재세정) 결정 | quality_decision, hold RESOLVED, lot → S10 WAIT (attempt 2), reclean_count 1 |
| 6 | — | 재세정 Track-out | 새 타이머 (이전 타이머는 EXPIRED로 남음) |

**타이머 작업이 멈춘 경우 (이중 방어):** 3·4번이 일어나지 않은 상태에서 Track-in이 오면, Track-in 트랜잭션이 `now() ≥ expire_at`을 직접 계산해 422 `QTIME_EXCEEDED`로 거절하고 **같은 트랜잭션에서 보류를 생성**한다. (거절 응답은 롤백되지 않도록, 보류 생성은 거절 판정 뒤 별도 커밋 — 18장 B 참고)

### ③ 포토 재작업

| # | 일어나는 일 | rework_count | S40 attempt |
|---|---|---|---|
| 1 | S50 계측 5장 중 슬롯 13이 262nm → FAIL | 0 → 1 | 1 |
| 2 | R45 감광막 제거 → S40 재포토 | 1 | 2 |
| 3 | S50 다시 FAIL | 1 → 2 | 2 → 3 |
| 4 | S50 세 번째 FAIL | 2 (증가 없음) | 3 |
| 5 | 보류 `REWORK_LIMIT`, 품질 담당자 결정 대기 | — | — |

재작업 때 감광막 자재가 매번 새로 예약·차감되므로, 원장에 같은 LOT의 S40 투입이 attempt별로 3건 남는다.

### ④ 장비 작업 (V1, FabSim)

```mermaid
sequenceDiagram
    participant OP as 작업자 화면
    participant MES as WaferMES
    participant DB as PostgreSQL
    participant RL as outbox 중계
    participant EQ as FabSim FUR-01

    OP->>MES: POST track-in (Idempotency-Key)
    MES->>DB: BEGIN, LOT→장비 잠금, 조건 재확인
    MES->>DB: operation_run(START_REQUESTED), equipment_dispatch, outbox(WorkRunDispatched)
    MES->>DB: COMMIT
    MES-->>OP: 202 Accepted (run_id, execution_ref)
    RL->>DB: outbox 미발신 조회 (SKIP LOCKED)
    RL->>EQ: WorkRunDispatched.v1
    EQ-->>MES: EquipmentRunObserved STARTED
    MES->>DB: inbox 중복 확인 → run RUNNING
    EQ-->>MES: EquipmentRunObserved COMPLETED
    MES->>DB: inbox 중복 확인 → run PROCESS_REPORTED
    OP->>MES: POST track-out
    MES->>DB: 완료 증거 확인 → 다음 공정
```

| 예외 | 판단 | 결과 |
|---|---|---|
| STARTED가 5분 안에 안 옴 | 지시 만료 시각 경과 | run UNKNOWN, 예외함에 표시, LOT는 RUN 유지 |
| execution_ref 불일치 | 지시에 없는 실행 | inbox REJECTED, 운영자 알림 |
| 레시피 개정 불일치 | 보고 레시피 ≠ 지시 레시피 | run UNKNOWN + 보류 `RECIPE_MISMATCH_REPORTED` |
| COMPLETED가 STARTED보다 먼저 도착 | seq 역전 | inbox에 보관, STARTED 처리 뒤 재처리 |
| 같은 이벤트 재전송 | (source_id, event_id) 중복 | 무시, 200 반환 |
| 장비 재부팅 | stream_epoch 변경 | seq 초기화 허용, 이전 epoch의 미완료 run은 UNKNOWN |

### ⑤ 검사 이상과 보류 해제

1. S70 Track-out에서 결함 수가 규격 초과인 웨이퍼 3장 → FAIL → 보류 `DEFECT` + 재검 작업(inspection_job, attempt 2).
2. 품질 담당자가 보류함에서 계측·검사 결과·재작업 이력을 확인한다.
3. 결정 입력: 결정 종류 + 코멘트 + 근거 참조 + `expected_hold_version`.
4. 다른 담당자가 먼저 결정했다면 409 → 화면이 최신 버전을 다시 불러온다.
5. 늦게 도착한 attempt 1 검사 결과는 `superseded=true`로 이력에만 추가.

### ⑥ LOT 분할 (V1)

1. 25장 중 결함 웨이퍼 3장(슬롯 4·11·20)을 선택해 분할.
2. 자식 LOT `LOT-…-001.01` 생성, 웨이퍼 3장 이동, 자식에 보류 복사.
3. 부모는 22장으로 줄고, 부모의 보류는 결정 RELEASE로 닫혀 다음 공정으로 진행.
4. lot_genealogy(parent, child, SPLIT, wafer 목록). 자식 타임라인 조회 시 분할 이전 부모 이력을 함께 보여준다.

---

## 8. 화면 구성

| ID | 화면 | 사용자 | 핵심 내용 | 주요 API |
|---|---|---|---|---|
| SCR-01 | WIP 현황 | 생산 관리자 | 공정별 대기·진행·보류 수, Q-time 임박 LOT | GET /wip |
| SCR-02 | LOT 상세·이력 | 모두 | 현재 공정·상태, 시간순 이력, 웨이퍼·계측·보류·자재 탭 | GET /lots/{id}, /timeline |
| SCR-03 | 작업 콘솔 | 작업자 | 스캐너 입력, 조건 체크 목록, 거절 사유 | POST track-in/out |
| SCR-04 | 보류함 | 품질 담당자 | 보류 목록, 원인·계측·이력, 결정 입력 | GET /holds, POST decisions |
| SCR-05 | 기준정보 | 기준정보 관리자 | 라우팅 순서·이동 규칙·Q-time, 개정 비교 | /master-data/* |
| SCR-06 | 장비 현황·대기 목록 (V1) | 생산 관리자 | 장비 상태(E10), 대기 LOT 정렬 | GET dispatch-list |
| SCR-07 | 운영 콘솔 (V1) | 운영자 | inbox·outbox 적체, UNKNOWN run, 재처리 버튼 | /ops/* |

### SCR-03 작업 콘솔 (가장 중요한 화면)

```
┌ 작업 콘솔 ── 작업자: kim01 ── 공정 필터: S20 열산화 ─────────────┐
│ [LOT 스캔 ▌ LOT-261207-004      ]  [장비 스캔 ▌ FUR-01        ] │
├──────────────────────────────────────────────────────────────────┤
│ LOT-261207-004  현재 S20 열산화 · WAIT · v7                       │
│ Q-time  ██████████████░░░  2:48 / 4:00  (남은 1:12)               │
├ Track-in 조건 ───────────────────────────────────────────────────┤
│ ✔ 공정 일치       S20 WAIT                                       │
│ ✔ 장비 자격       FUR-01 → S20 허용, 상태 STANDBY                │
│ ✔ 레시피          oxide-demo-r1 (라우팅 r1과 일치)               │
│ ✔ Q-time          한도 안                                         │
│ ✔ 보류            없음                                            │
├──────────────────────────────────────────────────────────────────┤
│                       [ Track-in  (Enter) ]                      │
└──────────────────────────────────────────────────────────────────┘
```

- 스캐너는 끝에 Enter를 보내므로, LOT → 장비 → (자재) 순으로 포커스가 자동 이동한다.
- 조건 체크는 **화면 미리보기용(GET /lots/{id}/track-in-check)** 이고, 실제 판정은 POST에서 다시 한다. 화면이 통과로 보여도 서버가 거절할 수 있음을 거절 사유로 안내한다.
- 거절 시 빨간 줄 + 사유 코드 + 사람이 읽는 문장 + "누구에게 문의" (예: QTIME_EXCEEDED → 품질 담당자).
- Track-in 버튼은 응답 전까지 비활성, 같은 멱등키로 재시도.

### 화면별 빈 상태·오류 상태

| 화면 | 빈 상태 | 오류 상태 |
|---|---|---|
| SCR-01 | "진행 중 LOT 없음" + LOT 투입 버튼(권한 있을 때) | 서버 연결 끊김 배너, 마지막 갱신 시각 |
| SCR-03 | 스캔 대기 안내 | 409 → "다른 곳에서 먼저 처리됨, 새로고침" |
| SCR-04 | "열린 보류 없음" | 결정 409 → 최신 내용 비교 화면 |

와이어프레임 전체는 `docs/WaferMES/01-SRS` 3장에 있다.

---

## 9. 데이터 구성과 보안

### 시드·시험 데이터

| 데이터 | 양 | 만드는 방법 |
|---|---|---|
| 제품·라우팅·레시피·규격·Q-time | 제품 1, 라우팅 r1·r2(심화 개정용) | `seed/master.yaml` → `wafermes seed` |
| 장비 | 10대 (공정별 1 + FUR-02·LIT-02) | 같은 파일 |
| 사용자 | 역할별 1~3명, 작업자 10명 | 같은 파일, 비밀번호는 설치 때 생성 |
| 자재 | 감광막 LOT 3개 (1개는 유효기간 지남) | 같은 파일 |
| LOT | 200개 | `wafermes seed --lots 200 --scenario mix` |
| 계측값 | 정상 분포 + 예외 | 두께 N(100, 1.5), CD N(250, 3), 예외 LOT는 규격 밖 값 주입 |

**시나리오 묶음 (시험 가정과 일치):** 정상 1개, 예외 6개 — 순서 위반, Q-time, 재작업, 동시성, 장비 단절, 검사 시간 초과. 각 묶음은 시드 옵션 하나로 재현한다.

**실물 시험:** 인쇄한 LOT·장비·자재 QR + USB 스캐너. 열산화 장비는 V1에서 ESP32.

실제 공정값·수율은 현장 검증이 필요하다.

### 보안

| 항목 | 방식 |
|---|---|
| 인증 | 로컬 계정 + argon2id 비밀번호 해시, 서버 세션 쿠키(HttpOnly, SameSite=Strict), 8시간 만료 |
| 장비 서비스 인증 | 장비별 API 토큰 (DB에는 해시만), `/internal/v1/*` 전용 |
| 인가 | 역할 기반, 엔드포인트별 허용 역할 표를 코드 한 곳에 둠 |
| DB 권한 | 앱 계정은 감사·이력·결정 테이블에 INSERT·SELECT만, 마이그레이션 계정 분리 |
| 전송 | 폐쇄망 자체 서명 인증서 (설치 스크립트가 생성) |
| 감사 | 모든 쓰기 → audit_entry (이전·이후 JSON, request_id, 사용자, IP) |
| 비밀값 | 환경변수 파일, 저장소에는 예시 파일만 |

- 역할: 작업자 / 생산 관리자 / 품질 승인자 / 기준정보 관리자 / 감사자 / 장비 서비스 / 마이그레이션 / 운영자
- 보안 시험: 권한 없는 보류 해제, 작업자의 라우팅 수정 시도, 같은 키의 다른 내용, 동시 Track-in, 장비 토큰으로 사용자 API 호출, 승인된 레시피 직접 UPDATE

---

## 10. 시스템 구성과 기술

### 구조도

```mermaid
flowchart LR
    subgraph Browser["브라우저 (React)"]
        UI["작업·관제·품질 화면"] --> QC["TanStack Query 캐시"]
        SSEC["SSE 수신"] --> QC
    end
    subgraph API["WaferMES · Go 단일 바이너리"]
        H["API·서비스<br/>트랜잭션·잠금·규칙"] --> BUS["bus.Publish<br/>outbox + pg_notify"]
        LSN["Listener<br/>LISTEN"] --> CACHE["메모리 캐시 무효화"]
        LSN --> HUB["SSE 허브"]
        JOB["Q-time 주기 검사"] --> H
    end
    UI -->|"REST /api/v1"| H
    HUB -->|"SSE /api/v1/events"| SSEC
    H --> DB[("PostgreSQL")]
    DB -->|"NOTIFY (커밋 시)"| LSN
    SIM["가상 장비 (Python)"] -->|"REST /internal/v1"| H
    FE["FabSim·ESP32 (V1)"] -.-> H
```

상세 구조(캐시 키, 이벤트, 쿼리 키, 전체 ERD)는 `docs/ai-tasks/01-아키텍처.md`.

### 개발·배포 환경

```mermaid
flowchart LR
    subgraph PC["개발 PC (Windows)"]
        IDE["편집기 + PowerShell 7"] --> TASK["Taskfile (task)"]
        TASK --> GO["Go · Node · Python"]
        TASK --> DD["Docker Desktop<br/>(Linux 컨테이너)"]
        DD --> PG[("PostgreSQL 16<br/>개발·시험 DB")]
        DD --> SQLC["sqlc (이미지)"]
    end
    PC -->|"git push (브랜치)"| GH["GitHub<br/>IndustryEngineering_WaferMES"]
    GH --> CI["GitHub Actions<br/>ubuntu-latest<br/>lint · test -race · 동시성 · web · 헤더"]
    CI -->|"녹색 + PR"| MASTER["master (보호)"]
```

| 항목 | 값 |
|---|---|
| 저장소 | https://github.com/croppedeyebrow/IndustryEngineering_WaferMES |
| Go 모듈 | `github.com/croppedeyebrow/IndustryEngineering_WaferMES` |
| 로컬 경로 | `C:\Dev\sideproject\Engineering\WaferMES` |
| 로컬 OS·셸 | Windows 네이티브, PowerShell 7.4 이상 |
| 명령 실행기 | Taskfile (go-task) — 윈도우·리눅스 공용 |
| 컨테이너 | Docker Desktop (PostgreSQL, 시험 DB, sqlc) |
| CI | GitHub Actions ubuntu-latest — 로컬 윈도우 + CI 리눅스 두 OS 검증, `-race`는 CI에서 |
| 줄바꿈 | LF 고정 (`.gitattributes`) |
| 브랜치 | master 보호, 작업마다 브랜치 → PR → Squash merge |

### 기술 선택

| 기술 | 고른 이유 | 대안 |
|---|---|---|
| Go 모듈형 모놀리스 | Track-in/out·재고·품질 변경을 한 트랜잭션으로 묶기 쉽다. 단일 바이너리라 폐쇄망 배포가 단순하다. | Spring은 생태계가 넓고 국내 공고와 맞지만 주력 언어에서 벗어난다. |
| 라우팅을 데이터로 정의 | 공정 순서·분기·재작업 경로를 테이블로 두고 코드는 규칙만 해석한다. | 상태를 코드에 하드코딩하면 제품이 늘 때마다 수정해야 한다. |
| PostgreSQL, golang-migrate, pgx, sqlc | 제약조건·잠금으로 동시 Track-in과 이중 차감을 DB에서도 막는다. SQL이 그대로 보여 잠금 설명이 쉽다. | ORM은 트랜잭션 경계가 흐려진다. |
| React, TypeScript, TanStack Query | LOT 위치·Q-time 남은 시간·허용 장비를 타입으로 표현, SSE 이벤트로 쿼리 캐시 무효화 | 화면이 적으면 Go 템플릿+htmx. |
| SSE + PostgreSQL LISTEN/NOTIFY | 커밋된 변경만 알림이 나가고(트랜잭션 NOTIFY), 서버 한 대에 별도 브로커가 필요 없다 | WebSocket(양방향 불필요), Redis Pub/Sub(구성 요소 추가) |
| 서버 메모리 캐시 | 단일 바이너리·폐쇄망 배포와 맞고, NOTIFY로 무효화. 판정은 캐시를 읽지 않음 | Redis (V1 이후 필요 시) |
| Taskfile + Docker Desktop | 윈도우에서 개발하고 리눅스 CI에서 같은 명령 실행. sqlc는 이미지로 실행해 설치 문제 회피 | Makefile(윈도우 불편), WSL2 |
| Python 장비 시뮬레이터 | 공정마다 가상 장비를 빠르게 만든다. | — |
| Vitest + Testing Library | 화면 컴포넌트·이벤트 무효화 로직 시험 | Jest |
| k6 (V1) | 부하 시험 스크립트를 저장소에 함께 둠 | vegeta |
| Docker Compose | 개발 DB, (V1) 폐쇄망 설치 묶음 단위 | 단일 바이너리 + systemd (리눅스 학습 겸 V1에서 문서화) |

### 저장소 구조

전체 트리와 파일별 설명은 `docs/ai-tasks/01-아키텍처.md` 6장. 핵심만:

```
WaferMES/  (C:\Dev\sideproject\Engineering\WaferMES)
├─ CLAUDE.md, Taskfile.yml, sqlc.yaml, .gitattributes, .gitignore
├─ cmd/wafermes/          serve | migrate | seed | verify
├─ internal/platform/     db, apperr, httpx, clock, auth, audit, idempotency, bus, cache, sse, failpoint, testkit
├─ internal/{masterdata,execution,quality,material,jobs,verify,seed}/
├─ db/migrations/, db/queries/      손으로 쓴 SQL (ORM 없음)
├─ seed/, sim/mvp0/, scripts/, test/{concurrency,chaos}/
├─ web/src/{lib,components,features,app}/
└─ docs/{WaferMES,ai-tasks}/
```

**모듈 규칙**

- 모듈끼리는 공개 서비스 함수만 호출. 트랜잭션은 서비스 계층에서 열고 같은 `pgx.Tx`를 넘겨 묶는다.
- 시간은 `clock.Clock`으로만 읽는다 (가짜 시계로 Q-time 경계 시험).
- ORM·쿼리 빌더 금지.

### 백그라운드 작업

| 작업 | 주기 | 하는 일 | 여러 인스턴스 대비 |
|---|---|---|---|
| qtime_scanner | 30초 | 경고·초과 타이머 처리 | `FOR UPDATE SKIP LOCKED`, 한 번에 100건 |
| outbox_relay | 1초 (빈 경우 5초) | 미발신 이벤트 전송, 실패 시 지수 백오프 (최대 10회 → DEAD) | SKIP LOCKED |
| dispatch_watchdog (V1) | 30초 | STARTED 미수신 지시 → UNKNOWN | SKIP LOCKED |
| idempotency_gc | 1시간 | 24시간 지난 멱등키 삭제 | 단일 DELETE |

### 관측

- 로그: JSON 한 줄, `request_id`·`lot_id`·`correlation_id` 필수 필드.
- 지표: `/metrics` (Prometheus 형식) — Track-in/out 지연, 거절 사유별 건수, outbox 적체, Q-time 경고·초과 건수, 잠금 대기 시간.
- 폐쇄망 시연용으로 Grafana는 선택, 기본은 운영 콘솔(SCR-07).

---

## 11. 단계별 계획과 일정

### 단계 정의

| 단계 | 만드는 것 | 완료 조건 | 시기 |
|---|---|---|---|
| **MVP (9주)** | 7+1단계 라우팅, LOT 투입·Track-in/out, 장비 자격, 계측 판정, Q-time 이중 방어, 재작업·재세정, 보류·결정, 자재 차감, WIP·타임라인, 이력 검증, 실시간 화면, 데모 모드 | `v0.1.0`: 화면에서 LOT 하나가 Q-time·재작업·보류를 거쳐 완료, 동시성·강제 종료·이력 검증 통과 | 2026-12-07 ~ **2027-02-07** |
| V1 | FabSim·ESP32 연동, LOT 분할·병합, 장비별 대기 목록, 생산 지표, 자재 예약·반납, 기준정보 편집·개정 비교, 오프라인 설치·백업·복원, 부하 시험 보고서 | 12장 '증명할 것' 전부 | v0.1.0 이후 재산정 |
| 심화 | 검사 모델(CPU), SPC 관리도, 라우팅 개정 이행 | 버전별 재검률, 관리도 이탈 알림 | V1 이후 |
| 후속 | 두 번째 제품·라우팅, SmartFactory Control 연결 | 같은 LOT 이력이 라인 화면과 일치 | — |

### 9주 MVP 일정 요약

주 16h(연휴 주 12h), 가용 136h · 계획 **123h** · 작업 21개. 작업 하나 = 브랜치 하나 = DB부터 화면까지.

| 주 | 기간 | 작업 | 시간 |
|---|---|---|---|
| 1 | 12/07~12/13 | 부트스트랩, 시스템 상태(DB·SSE·캐시 골격), 로그인 | 16 |
| 2 | 12/14~12/20 | 기준정보·공정 흐름 보기, LOT 투입·목록(멱등·감사·이벤트 버스) | 16 |
| 3 | 12/21~12/27 | 작업 콘솔 미리보기, LOT 상세·공정 위치 | 11 |
| 4 | 12/28~01/03 | **Track-in 실행 (동시성 1,000회)** | 10 |
| 5 | 01/04~01/10 | 장비 완료·Track-out, 계측 입력 | 15 |
| 6 | 01/11~01/17 | 보류·보류함, 보류 결정, 장애 복구 | 16 |
| 7 | 01/18~01/24 | Q-time, Q-time 이중 방어·재세정, 포토 재작업 | 16 |
| 8 | 01/25~01/31 | 자재, WIP 현황판, 타임라인·이력 검증 | 16 |
| 9 | 02/01~02/07 | 데모·배포, 릴리스 점검 **v0.1.0** | 7 (+여유 9) |

작업별 계층 분해·마일스톤·축소 순서·진척 규칙은 `docs/WaferMES/03-WBS.md`, 작업별 지시문서는 `docs/ai-tasks/`.

### 줄이는 순서 (일정이 밀릴 때)

1. LOT 목록 필터·최근 이력 패널 → 2. 계측 표 즉시 판정 표시 → 3. 자재 슬라이스 V1 이동 → 4. WIP 캐시 단순화 → 5. 강제 종료 지점 축소
**절대 줄이지 않는 것:** 동시성 시험, 멱등키, Q-time 이중 방어, 감사 기록, 이력 재생 검증

## 12. 검증 계획

### 증명할 것

| 검증 | 시험 방법 | 통과 기준 |
|---|---|---|
| 공정 순서 | 공정 건너뛰기, 자격 없는 장비, 다른 레시피로 Track-in | 모두 거절 |
| Q-time | 한도를 넘긴 LOT를 열산화에 Track-in | 100% 차단, 자동 보류, 품질 결정 뒤 재세정 경로 |
| 재작업 | 포토 계측 불합격 반복 | 이력이 끊기지 않음, 3번째 불합격 시 보류 |
| 동시성 | 한 장비에 두 LOT 동시 Track-in, 같은 LOT 동시 Track-out 두 번 | 각각 1건만 성공 |
| 수량 | 가용 자재 1회분을 두 요청이 동시 신청, 재전송 | 이중 차감·음수 잔액 0건 |
| 계보 (V1) | 분할된 LOT에서 역추적 | 원래 LOT와 이전 공정 이력 누락 0건 |
| 장비 연동 (V1) | 이벤트 응답 유실, 재시작, 순서 뒤바뀜 | 중복 반영·잘못된 완료 0건 |
| 품질 결정 | 모델 시간 초과 뒤 재검, 늦게 온 결과 | 근거 없는 해제·과거 결과 덮어쓰기 0건 |
| 지표 (V1) | 이력으로 사이클 타임·공정별 대기 시간 재계산 | 화면 지표와 일치 |
| 성능 | LOT 수백 개·동시 작업 부하 | Track-in/out p95 1초 목표, 잠금 대기 기록 |
| 운영 | 인터넷 차단 설치, DB·파일 복원 | 외부 호출 0건, 복원 10분 목표 |

**시험 가정:** LOT 200개, 가상 작업자 10명, 정상 1개·예외 6개 시나리오 (순서 위반, Q-time, 재작업, 동시성, 장비 단절, 검사 시간 초과).

### 시험 케이스 목록 (초안)

| TC | 대상 FR | 내용 | 종류 |
|---|---|---|---|
| TC-MD-001 | FR-MD-01 | 승인된 레시피 UPDATE → 트리거 거부 | 통합 |
| TC-MD-002 | FR-MD-02 | 같은 공정 레시피 2개 승인 → 활성 1개 | 통합 |
| TC-MD-003 | FR-MD-03 | 작성자 본인 승인 → 403 | API |
| TC-MD-005 | FR-MD-05 | 도달 불가 단계가 있는 라우팅 승인 → 거부 | 단위 |
| TC-LOT-001 | FR-LOT-01 | 투입 후 라우팅 r2 승인, 기존 LOT는 r1 경로 | 통합 |
| TC-LOT-003 | FR-LOT-03 | 투입 직후 S10 WAIT, 이력 1건 | API |
| TC-EXE-001 | FR-EXE-01 | S10 WAIT LOT를 S30 장비에 Track-in → STEP_MISMATCH | API |
| TC-EXE-002 | FR-EXE-01 | FUR-02(자격 없음)로 S20 Track-in → EQUIPMENT_NOT_QUALIFIED | API |
| TC-EXE-003 | FR-EXE-01 | 레시피 r0 지정 → RECIPE_MISMATCH | API |
| TC-EXE-004 | FR-EXE-04 | 3가지 조건 동시 위반 → 사유 3개 모두 반환 | API |
| TC-EXE-005 | FR-EXE-03 | 서로 다른 LOT 50개가 FUR-01에 동시 Track-in, 1,000회 반복 → 매회 성공 1건 | 동시성 |
| TC-EXE-006 | FR-EXE-02 | expected_version 불일치 → 409 | API |
| TC-EXE-007 | FR-EXE-05 | Track-in 트랜잭션 중 각 쓰기 지점 뒤 프로세스 강제 종료 → 부분 반영 0건 | 혼돈 |
| TC-EXE-008 | FR-EXE-07 | 계측 4장만 입력 후 Track-out → MEASUREMENT_MISSING | API |
| TC-EXE-009 | FR-EXE-09 | 같은 LOT Track-out 동시 2건(다른 멱등키) → 1건 성공 | 동시성 |
| TC-EXE-010 | FR-EXE-05 | 응답 직전 연결 끊김 → 같은 키 재요청 시 기존 결과 | 혼돈 |
| TC-QT-001 | FR-QT-01 | S10 Track-out → 타이머 만료 시각 = +240분 | 통합 |
| TC-QT-002 | FR-QT-02 | 가짜 시계 +192분 → 경고 1건 (중복 경고 없음) | 통합 |
| TC-QT-003 | FR-QT-02 | +240분 → 보류 1건 | 통합 |
| TC-QT-004 | FR-QT-03 | 스캐너 정지 + 239:59 성공, 240:00 거절 | 통합 |
| TC-QT-005 | FR-QT-03 | 스캐너와 Track-in 동시 실행 → 보류 중복 0건 | 동시성 |
| TC-RW-001 | FR-RW-01 | S50 불합격 → R45로 이동, count 1 | API |
| TC-RW-002 | FR-RW-02 | 세 번째 불합격 → REWORK_LIMIT 보류 | API |
| TC-RW-003 | FR-RW-03 | 재작업 후 S40 attempt 2·3, 고유키 위반 없음 | 통합 |
| TC-HLD-001 | FR-HLD-01 | 보류 2건 중 1건만 해제 → Track-in 거절 | API |
| TC-HLD-002 | FR-HLD-03 | 근거 없이 해제 → EVIDENCE_REQUIRED | API |
| TC-HLD-003 | FR-HLD-03 | 두 담당자가 같은 보류 동시 결정 → 1건 성공, 1건 409 | 동시성 |
| TC-HLD-005 | FR-HLD-05 | attempt 1 검사 결과가 attempt 2 뒤 도착 → superseded | 통합 |
| TC-MAT-001 | FR-MAT-01 | 가용 10 mL, 두 LOT 동시 예약 → 1건 성공 | 동시성 |
| TC-MAT-002 | FR-MAT-04 | 같은 (run_id, scan_ref) 3회 재전송 → 원장 1건 | API |
| TC-MAT-003 | FR-MAT-03 | Track-in 취소 → 예약 해제, 잔액 원복 | API |
| TC-MAT-004 | — | 무작위 1만 건 뒤 원장 합계 = 잔액, 음수 0 | 속성 |
| TC-WIP-002 | FR-WIP-02 | 이력 재생 상태 = lot 행 (200 LOT 전수) | 통합 |
| TC-SEC-001 | FR-SEC-01 | 쓰기 API 전수 → 감사 기록 존재 | API |
| TC-SEC-002 | FR-SEC-02 | 역할 × 엔드포인트 전수 권한 시험 | API |
| TC-SEC-003 | FR-SEC-03 | 같은 키 다른 본문 → 409 | API |
| TC-OPS-001 | FR-OPS-01 | 네트워크 없는 VM에 설치 → 성공, 외부 DNS 질의 0건 | 운영 |
| TC-OPS-002 | FR-OPS-02·03 | 백업 → 새 VM 복원 → verify 통과, 10분 이하 | 운영 |
| TC-PERF-001 | — | k6 30분, 작업자 10명, LOT 200 → p95 ≤ 1초 | 부하 |

### 시험 방법 메모

- **동시성 시험:** 고루틴 N개를 `sync.WaitGroup` + 시작 채널로 묶어 동시에 출발시키고, 끝난 뒤 DB 상태를 불변식으로 검사한다 (장비당 RUNNING run ≤ 1 등). 한 번 통과로 끝내지 않고 반복한다.
- **강제 종료 시험:** 서비스 코드에 시험 빌드 태그로만 켜지는 `failpoint("trackin.after_run_insert")`를 두고, 그 지점에서 `os.Exit`. 재시작 뒤 불변식 검사.
- **불변식 목록** (모든 통합 시험 끝에 자동 실행):
  1. LOT당 현재 위치 1개
  2. 장비당 RUNNING run ≤ 1
  3. on_hold = (OPEN 보류 수 > 0)
  4. 자재 on_hand ≥ reserved ≥ 0, 원장 합계 = 잔액
  5. 이력 재생 상태 = 현재 상태

---

## 13. 리스크와 대응

| 리스크 | 영향 | 가능성 | 조기 경보 신호 | 대응 |
|---|---|---|---|---|
| MVP 범위가 커서 일정이 늘어남 | 첫 지원 데모 지연 | 높음 | W03이 48h를 넘김 | 11장의 줄이는 순서를 따른다 |
| 반도체 공정 지식 부족으로 규칙이 비현실적 | 면접에서 설득력 저하 | 중간 | 공개 자료와 용어가 안 맞는 곳 발견 | 공개 자료로 공정 흐름 확인, 단순화한 부분을 문서에 명시 (5장·18장 H) |
| Go 트랜잭션·잠금 설계 실수 | 동시성 결함 | 중간 | 동시성 시험이 간헐적으로 실패 | 동시성 통합 시험을 먼저 작성, 실패는 반복 횟수 늘려 재현 후 수정 |
| 교착 상태 | 요청 지연·실패 | 중간 | `deadlock detected` 로그 | 전역 잠금 순서(18장 B) 고정, 코드 리뷰 체크리스트 항목 |
| 국내 MES 공고가 Java·C# 요구 | 지원 범위 제한 | 중간 | 지원 대상 공고의 70% 이상이 Java | 공고별 확인, 필요 시 자재 모듈 Spring 재구현 비교 과제 |
| 혼자 개발해 리뷰가 없음 | 품질 저하 | 중간 | PR 체크리스트 생략이 잦음 | PR 체크리스트로 자체 리뷰, 블로그로 설계 공개 |
| 화면 작업이 백엔드 시간을 잠식 | 핵심 증명 지연 | 중간 | 작업이 계획의 1.5배 | 와이어프레임 범위로 고정, 디자인은 V1 이후 |
| 윈도우·리눅스 차이 (줄바꿈, 경로, cgo) | CI에서만 실패 | 중간 | 로컬 녹색·CI 빨강 | `.gitattributes` LF, 경로 `/`, `-race`는 CI, bash 스크립트 금지 |
| Docker Desktop·testcontainers 불안정 | 시험 지연 | 낮음 | 컨테이너 기동 실패 | 초기설정 문서 10장 점검표, `WAFERMES_TEST_DB_URL`로 고정 DB 사용 |

---

## 14. 예산·자원

| 항목 | 비용 | 비고 |
|---|---|---|
| 소프트웨어 (Go, PostgreSQL, React, Docker Desktop, Task, k6) | 무료 | Docker Desktop은 개인·소규모 무료 조건 확인 |
| USB 바코드 스캐너 (선택) | 수만 원 (추정, 구매 시 확인) | 키보드 입력 방식, 2D(QR) 지원 확인 |
| ESP32 개발 보드 (V1) | 1만 원 안팎 (추정) | 열산화 장비 대체 |
| 개발 장비 | 기존 윈도우 PC | GPU 불필요, 디스크 여유 20 GB 이상 (Docker·캐시) |
| 시간 | MVP 123시간 (9주) | V1·심화는 v0.1.0 이후 재산정 |

가격은 추정치다. 실제 구매 전에 판매처에서 확인한다.

---

## 15. 학습 계획

| 시점 | 개념 | 확인 방법 |
|---|---|---|
| 착수 전 | 라우팅, Track-in/out, WIP, Q-time, 재작업 | 7단계 흐름을 상태표로 그릴 수 있다 (18장 A를 안 보고) |
| 착수 전 | MESA-11 기능, SEMI E40·E90·E10 개요 | 이 프로젝트의 기능 대응표를 설명할 수 있다 |
| W01 | PostgreSQL 잠금 (행 잠금, SKIP LOCKED, 교착), 격리 수준 | 두 세션으로 교착을 직접 만들고 로그를 읽는다 |
| W03 | 트랜잭션·잠금 순서·멱등성 | 동시 Track-in과 재시작 상황을 화이트보드로 설명할 수 있다 |
| W07 | outbox 패턴, 최소 한 번 전달, 이벤트 순서 | 순서 역전·중복 시 결과가 같은 이유를 설명할 수 있다 |
| V1 | 이력 기반 지표 | 사이클 타임을 이력에서 다시 계산할 수 있다 |
| 심화 | SPC, 검사 모델 | 관리도 이탈과 모델 결과를 결정에 연결할 수 있다 |
| 병행 (별도) | 리눅스·우분투 (셸, 패키지, systemd, 네트워크, Docker) | WaferMES 단일 바이너리를 우분투에 systemd 서비스로 올려 운영할 수 있다 |

---

## 16. 포트폴리오 산출물과 데모 대본

### 산출물

- GitHub 저장소 https://github.com/croppedeyebrow/IndustryEngineering_WaferMES (코드, 마이그레이션, 시험, CI)
- 설계 문서 세트 `docs/WaferMES/` (기획서, WBS, 추적표, 릴리스 점검) + 작업 지시문서 `docs/ai-tasks/`
- 시험 결과 보고서 (부하·장애·복원 측정값 + 측정 환경)
- 5분 데모 영상
- 블로그 글 3편: 라우팅을 데이터로 정의한 이유, 동시 Track-in 방어, Q-time 이중 방어

### README 첫 화면 구성

1. 한 줄 소개 + 데모 GIF (Q-time 경고 → 보류)
2. "이 프로젝트가 증명하는 것" 표 (12장 요약, 시험 이름 링크)
3. 빠른 실행: Docker Desktop 켜기 → `task build` → `bin\wafermes.exe migrate up` → `seed --demo` → `serve`
4. 구조도, 잠금 순서 그림
5. 문서 세트 링크

### 데모 대본 (5분)

| 시간 | 화면 | 보여줄 것 | 말할 것 |
|---|---|---|---|
| 0:00–0:30 | SCR-01 | WIP 현황, 주황색 Q-time 임박 LOT | "LOT 200개가 7공정을 도는 팹을 단순화했습니다" |
| 0:30–1:30 | SCR-03 | 자격 없는 FUR-02로 Track-in → 거절, FUR-01로 성공 | "조건 5개를 잠금 뒤 다시 확인합니다" |
| 1:30–2:15 | SCR-03 | 포토 계측 불합격 → R45 재작업 경로 | "경로는 코드가 아니라 테이블에 있습니다" |
| 2:15–3:00 | SCR-04 | 검사 결함 → 분할 → 3장만 보류, 근거 입력 뒤 해제 | "결정은 버전과 근거가 있어야 합니다" |
| 3:00–3:45 | 터미널 | 동시 Track-in 시험 실행, 1,000회 중 이중 성공 0 | "LOT → 장비 순서로 잠가 교착도 막습니다" |
| 3:45–4:30 | SCR-02 | 완료 LOT 타임라인, 각 판단의 근거 | "이력만으로 현재 상태를 다시 계산하면 일치합니다" |
| 4:30–5:00 | 보고서 | p95, 복원 시간, 측정 노트북 사양 | "수치는 이 환경에서 나왔습니다" |

---

## 17. 연결 문서와 변경 이력

| 구분 | 위치 |
|---|---|
| 저장소 | https://github.com/croppedeyebrow/IndustryEngineering_WaferMES |
| 로컬 프로젝트 | `C:\Dev\sideproject\Engineering\WaferMES` |
| 문서 원본 폴더 | `C:\Users\leejaesung\Desktop\Engineering\Dev_Project\P01_WaferMES 문서 모음` (저장소 `docs/`로 복사) |
| WBS | `docs/WaferMES/03-WBS.md` |
| 작업 지시문서 | `docs/ai-tasks/README.md` (주차별 `w01`~`w09`) |
| 아키텍처 | `docs/ai-tasks/01-아키텍처.md` |
| 공통 규칙·초기 설정 | `docs/ai-tasks/00-공통규칙.md`, `docs/ai-tasks/00-초기설정-명령.md` |
| AI 세션 안내 | `CLAUDE.md` |

| 버전 | 날짜 | 내용 |
|---|---|---|
| 1.0 | 2026-12-04 | 정식 기획서 초판 (v2.3 계획 기반) |
| 1.1 | 2026-12-04 | 상세화: 용어, 권한, 공정별 가상 규격, 이동 규칙, FR·TC, 저장소 구조, DDL·API, 사유 코드, 불일치 7건 정리 |
| 1.2 | 2026-12-05 | 9주 MVP(123h, 2027-02-07), 수직 슬라이스, 윈도우 네이티브 개발·리눅스 CI, SSE·NOTIFY·캐싱, ORM 금지, 저장소·로컬 경로 확정 |

## 18. 부록

### A. 상태와 전이

#### 모듈 책임

| 모듈 | 소유하는 것 |
|---|---|
| 기준정보 | 제품·라우팅·레시피·규격 개정 (승인 뒤 불변) |
| 공정 실행 | LOT 현재 위치·상태, Track-in/out, Q-time 타이머, 재작업 횟수, 이동 이력 |
| 장비 | 장비 상태, 공정별 장비 자격, 장비별 대기 목록 |
| 품질 | 계측값·규격 판정, 검사, 보류·결정 |
| 자재 | 자재 LOT, 예약·투입·반납, 잔액 |
| 연동 | 외부 이벤트 수신·검증·재처리·발신 |

라우팅 판단과 품질 상태는 MES만 바꾼다. 장비와 Python 서비스에는 DB 쓰기 권한을 주지 않는다.

#### LOT 상태

LOT는 **공정 상태**와 **보류 여부**를 따로 가진다.

| 공정 상태 | 뜻 |
|---|---|
| WAIT | 현재 단계 시작 대기 |
| RUN | 현재 단계 작업 중 |
| WAIT_DECISION | 판정이 HOLD로 끝나 다음 위치 미정 (보류 결정이 위치를 정함) |
| COMPLETED | 라우팅 끝 (종료) |
| SCRAPPED | 불합격 처리 (종료) |

| 현재 | 사건 | 조건 | 다음 |
|---|---|---|---|
| (없음) | LOT 투입 | — | S10 WAIT |
| WAIT | Track-in | 5조건 통과 | RUN |
| RUN | Track-out | 판정 → NORMAL/REWORK/RECLEAN | 도착 단계 WAIT |
| RUN | Track-out | 판정 → HOLD | WAIT_DECISION (+보류) |
| RUN | Track-out | 판정 → END | COMPLETED |
| RUN | Track-in 취소 | 장비 시작 전 (V1: STARTED 미수신) | WAIT (자재 예약 해제) |
| WAIT_DECISION | 보류 결정 RELEASE (모든 보류 닫힘) | — | 원래 규칙의 PASS 도착 단계 WAIT |
| WAIT_DECISION | 보류 결정 REWORK | 지정 단계 | 지정 단계 WAIT, attempt + 1 |
| 어디서든 (종료 제외) | 보류 결정 REJECT | — | SCRAPPED |
| 어디서든 (종료 제외) | 보류 생성 | — | 공정 상태 유지, on_hold = true |

- `on_hold = true`이면 Track-in 불가. RUN 중 보류가 생기면 장비 안의 웨이퍼는 꺼내야 하므로 **Track-out은 허용**하고, 판정과 무관하게 `WAIT_DECISION`으로 둔다.
- Q-time 초과 보류는 WAIT 상태의 LOT에 걸린다. 결정이 REWORK(재세정)면 S10 WAIT으로 간다.

#### 공정 실행 (operation_run)

```
MVP:   RUNNING → COMPLETED → (Track-out) CLOSED
       RUNNING → CANCELLED

V1 장비 연동:
START_REQUESTED → RUNNING → PROCESS_REPORTED → CLOSED
        │             │
        │             └─(ABORTED 보고)→ ABORTED → 보류 EQUIPMENT_ABORT
        └─(만료 시각까지 STARTED 없음)→ UNKNOWN (사람이 확인: RUNNING으로 인정 / CANCELLED)
```

#### 검사·보류

- 검사: REQUESTED → RUNNING → OBSERVED / FAILED / TIMED_OUT. TIMED_OUT은 자동 재시도 2회 뒤 품질 확인 경로.
- 보류: OPEN → RESOLVED. 결정은 RECHECK(보류 유지, 재검 작업 생성) / RELEASE / REJECT / REWORK. RECHECK만 보류를 열린 채 둔다.

#### 장비 (E10 단순화)

| 상태 | Track-in | 바뀌는 계기 |
|---|---|---|
| STANDBY | 가능 | Track-out, 정비 종료 |
| PRODUCTIVE | 불가 (EQUIPMENT_BUSY) | Track-in |
| ENGINEERING | 불가 | 생산 관리자 |
| SCHEDULED_DOWN | 불가 | 생산 관리자 |
| UNSCHEDULED_DOWN | 불가 | 장비 고장 이벤트 (V1) |
| NON_SCHEDULED | 불가 | 생산 관리자 |

### B. Track-in 알고리즘과 트랜잭션 규칙

**Track-in 조건 (모두 만족)**

1. LOT가 그 공정의 WAIT 상태
2. 장비가 그 공정에 자격이 있고, STANDBY 상태
3. 레시피 개정이 LOT에 고정된 라우팅의 해당 단계 레시피와 일치
4. Q-time 한도 안 (해당 공정이 도착 공정인 활성 타이머가 있으면)
5. 활성 보류 없음

**Track-out 조건**

1. 장비 완료 증거 (FabSim 공정은 COMPLETED 이벤트)
2. 필수 계측값 입력 (샘플 슬롯 전부)
3. 규격 판정 → 이동 규칙 하나로 결정

**전역 잠금 순서** — 모든 트랜잭션이 이 순서로만 잠근다.

```
lot  →  equipment  →  q_time_timer  →  material_balance  →  quality_hold
```

여러 LOT를 잠가야 하면(분할·병합) `lot_id` 오름차순. 여러 장비도 `equipment_id` 오름차순.

**Track-in 의사코드 (Go 서비스 계층)**

```go
func (s *Service) TrackIn(ctx context.Context, req TrackInReq) (TrackInRes, error) {
    // 0. 멱등키: 미들웨어가 처리. 같은 키+같은 본문이면 저장된 응답 반환.
    now := s.clock.Now()
    return db.InTx(ctx, s.pool, func(tx pgx.Tx) (TrackInRes, error) {
        lot, err := s.q.LockLot(ctx, tx, req.LotID)          // SELECT ... FOR UPDATE
        if lot.Version != req.ExpectedVersion {
            return conflict("VERSION_CONFLICT")
        }
        eq, err := s.q.LockEquipment(ctx, tx, req.EquipmentID) // 두 번째로 잠금
        timer, _ := s.q.LockActiveTimerForArrival(ctx, tx, lot.ID, lot.StepID)

        var reasons []Reason
        if lot.State != WAIT                 { reasons = append(reasons, LOT_NOT_WAITING) }
        if !s.cap.Qualified(tx, eq.ID, lot.StepID) { reasons = append(reasons, EQUIPMENT_NOT_QUALIFIED) }
        if eq.State != STANDBY               { reasons = append(reasons, EQUIPMENT_BUSY_OR_DOWN(eq.State)) }
        if req.Recipe != s.route.RecipeFor(tx, lot.RouteRevID, lot.StepID) {
            reasons = append(reasons, RECIPE_MISMATCH)
        }
        qtExceeded := timer != nil && !now.Before(timer.ExpireAt)
        if qtExceeded                        { reasons = append(reasons, QTIME_EXCEEDED) }
        if lot.OnHold                        { reasons = append(reasons, LOT_ON_HOLD) }

        if len(reasons) > 0 {
            if qtExceeded && timer.Status == ACTIVE {
                // 스캐너보다 먼저 초과를 발견: 보류를 만들고 커밋한 뒤 거절을 돌려준다.
                s.quality.OpenHold(ctx, tx, lot, "QTIME_EXCEEDED", now)
                s.q.ExpireTimer(ctx, tx, timer.ID, now)
                return rejectedButCommit(reasons)  // InTx는 이 값이면 COMMIT 후 422
            }
            return rejected(reasons)               // ROLLBACK 후 422
        }

        run := s.q.InsertRun(ctx, tx, lot, eq, req.Recipe, lot.Attempt) // (lot,step,attempt) 고유
        if lot.StepID == S40 { s.material.Reserve(ctx, tx, run, req.MaterialScan) }
        if timer != nil { s.q.StopTimer(ctx, tx, timer.ID, now) }
        s.q.SetLotRunning(ctx, tx, lot.ID, run.ID)   // version + 1
        s.q.SetEquipmentState(ctx, tx, eq.ID, PRODUCTIVE)
        s.history.Append(ctx, tx, LotTrackedIn{...})
        s.audit.Write(ctx, tx, ...)
        s.outbox.Add(ctx, tx, "LotTrackedIn.v1", ...)
        return ok(run), nil
    })
}
```

- 트랜잭션 안에서 네트워크 호출을 하지 않는다. 장비 지시는 outbox에만 쓴다.
- Go 코드: 트랜잭션은 서비스 계층 한 곳에서 열고, HTTP 핸들러에서는 열지 않는다.
- 격리 수준은 READ COMMITTED + 명시적 행 잠금. 잠근 뒤 다시 읽은 값으로만 판단한다.
- `lock_timeout = 3s`. 넘으면 503 `LOCK_TIMEOUT`, 클라이언트는 같은 멱등키로 재시도.

**Q-time 스캐너**

```sql
-- 30초마다. 잠금 순서를 지키려고 timer가 아니라 lot부터 잠근다.
SELECT l.id FROM lot l
JOIN q_time_timer t ON t.lot_id = l.id AND t.status = 'ACTIVE'
WHERE t.warn_at <= $now OR t.expire_at <= $now
ORDER BY t.expire_at
LIMIT 100
FOR UPDATE OF l SKIP LOCKED;
-- 이어서 각 LOT의 timer를 잠그고 상태 재확인 → 경고 또는 보류
```

**중복 요청 방어 (두 겹)**

1. API 멱등키: 사용자 + 엔드포인트 + 요청 ID. 본문 해시가 같으면 이전 응답, 다르면 409. 처리 중인 같은 키가 오면 409 `REQUEST_IN_PROGRESS`.
2. 업무 키: Track-in은 (lot_id, route_step_id, attempt) 고유, 자재는 (run_id, scan_ref) 고유.

### C. 테이블

**기준정보**

| 테이블 | 역할 | 핵심 제약 |
|---|---|---|
| product_revision | 제품 개정 | 승인 뒤 불변 |
| route_revision, route_step | 라우팅과 공정 순서 | (라우팅, 순번) 고유 |
| route_transition | 공정 사이 이동 규칙 (정상 / 재작업 / 재세정 / 보류 / 끝) | (출발, 판정, 조건) 당 도착 하나 |
| recipe_revision, spec_limit | 공정별 레시피와 계측 규격 | 공정별 활성 개정 하나 |
| q_time_rule | 공정 사이 대기 한도 | (출발 공정, 도착 공정) 고유 |
| sampling_plan | 계측 샘플 슬롯 | 공정별 |
| equipment, equipment_capability | 장비와 공정별 자격 | (장비, 공정) 고유 |

**실행**

| 테이블 | 역할 | 핵심 제약 |
|---|---|---|
| lot, wafer | LOT 현재 공정·상태·버전, 웨이퍼 | LOT당 현재 위치 하나 |
| lot_history | Track-in/out·이동·보류 이력 | 추가만 가능 |
| operation_run | 공정 실행 (장비·레시피·시도) | (LOT, 공정, 시도) 고유, (장비, execution_ref) 고유, 장비당 RUNNING 하나 |
| equipment_dispatch | 장비 작업 지시 | execution_ref 고유 |
| q_time_timer | 진행 중인 대기 한도 | LOT·규칙당 ACTIVE 타이머 하나 |
| lot_genealogy (V1) | 분할·병합 관계 | 자식은 부모 하나 이상 |
| measurement | 계측값 | (run, 웨이퍼, 항목) 고유 |

**자재·품질·연동**

| 테이블 | 역할 | 핵심 제약 |
|---|---|---|
| material_lot, material_balance | 자재 LOT와 잔액 | on_hand ≥ reserved ≥ 0 |
| material_movement | 자재 이동 원장 (RESERVE / ISSUE / RELEASE / RECEIVE) | (run_id, scan_ref, 종류) 고유 |
| inspection_job, inspection_observation | 검사 | (run, 시편, 시도) 고유 |
| quality_hold, quality_decision | 보류와 결정 | 결정 이력은 추가만 가능 |
| api_idempotency, event_inbox, event_outbox | 중복 방지·수신·발신 | (source_id, event_id) 고유 |
| audit_entry | 감사 | 앱·서비스 계정은 UPDATE·DELETE 불가 |

**핵심 DDL 초안**

```sql
CREATE TABLE lot (
  id               text PRIMARY KEY,
  product_rev_id   bigint NOT NULL REFERENCES product_revision(id),
  route_rev_id     bigint NOT NULL REFERENCES route_revision(id),
  step_id          bigint REFERENCES route_step(id),        -- 종료 시 NULL
  state            text NOT NULL CHECK (state IN ('WAIT','RUN','WAIT_DECISION','COMPLETED','SCRAPPED')),
  on_hold          boolean NOT NULL DEFAULT false,
  attempt          int NOT NULL DEFAULT 1,                  -- 현재 단계 시도 번호
  rework_count     int NOT NULL DEFAULT 0 CHECK (rework_count BETWEEN 0 AND 2),
  reclean_count    int NOT NULL DEFAULT 0 CHECK (reclean_count BETWEEN 0 AND 1),
  current_run_id   bigint,
  priority         smallint NOT NULL DEFAULT 5,
  wafer_count      smallint NOT NULL CHECK (wafer_count BETWEEN 1 AND 25),
  version          int NOT NULL DEFAULT 1,
  created_at       timestamptz NOT NULL,
  CHECK ((state IN ('COMPLETED','SCRAPPED')) = (step_id IS NULL))
);

CREATE TABLE operation_run (
  id               bigserial PRIMARY KEY,
  lot_id           text NOT NULL REFERENCES lot(id),
  step_id          bigint NOT NULL REFERENCES route_step(id),
  attempt          int NOT NULL,
  equipment_id     text NOT NULL REFERENCES equipment(id),
  recipe_rev_id    bigint NOT NULL REFERENCES recipe_revision(id),
  execution_ref    text,
  status           text NOT NULL,
  started_at       timestamptz NOT NULL,
  completed_at     timestamptz,
  closed_at        timestamptz,
  UNIQUE (lot_id, step_id, attempt),
  UNIQUE (equipment_id, execution_ref)
);
-- 장비당 진행 중 실행 하나: DB가 최후 방어선
CREATE UNIQUE INDEX one_active_run_per_equipment
  ON operation_run (equipment_id)
  WHERE status IN ('START_REQUESTED','RUNNING','PROCESS_REPORTED');

CREATE TABLE q_time_timer (
  id            bigserial PRIMARY KEY,
  lot_id        text NOT NULL REFERENCES lot(id),
  rule_id       bigint NOT NULL REFERENCES q_time_rule(id),
  started_at    timestamptz NOT NULL,
  warn_at       timestamptz NOT NULL,
  expire_at     timestamptz NOT NULL,
  warned_at     timestamptz,
  status        text NOT NULL CHECK (status IN ('ACTIVE','STOPPED','EXPIRED','CANCELLED')),
  closed_at     timestamptz
);
CREATE UNIQUE INDEX one_active_timer
  ON q_time_timer (lot_id, rule_id) WHERE status = 'ACTIVE';

CREATE TABLE material_balance (
  material_lot_id text PRIMARY KEY REFERENCES material_lot(id),
  on_hand_ml      numeric(10,2) NOT NULL,
  reserved_ml     numeric(10,2) NOT NULL,
  version         int NOT NULL DEFAULT 1,
  CHECK (on_hand_ml >= reserved_ml AND reserved_ml >= 0)
);

CREATE TABLE material_movement (
  id              bigserial PRIMARY KEY,
  material_lot_id text NOT NULL,
  run_id          bigint NOT NULL REFERENCES operation_run(id),
  scan_ref        text NOT NULL,
  kind            text NOT NULL CHECK (kind IN ('RECEIVE','RESERVE','ISSUE','RELEASE')),
  qty_ml          numeric(10,2) NOT NULL CHECK (qty_ml > 0),
  created_at      timestamptz NOT NULL,
  UNIQUE (run_id, scan_ref, kind)
);

CREATE TABLE quality_hold (
  id           bigserial PRIMARY KEY,
  lot_id       text NOT NULL REFERENCES lot(id),
  reason_code  text NOT NULL,
  source_run_id bigint REFERENCES operation_run(id),
  status       text NOT NULL CHECK (status IN ('OPEN','RESOLVED')),
  version      int NOT NULL DEFAULT 1,
  opened_at    timestamptz NOT NULL,
  resolved_at  timestamptz
);
-- 같은 원인으로 같은 LOT에 열린 보류는 하나 (스캐너·Track-in 동시 발견 대비)
CREATE UNIQUE INDEX one_open_hold_per_reason
  ON quality_hold (lot_id, reason_code) WHERE status = 'OPEN';

CREATE TABLE api_idempotency (
  user_id      text NOT NULL,
  endpoint     text NOT NULL,
  key          text NOT NULL,
  body_sha256  bytea NOT NULL,
  status       text NOT NULL CHECK (status IN ('IN_PROGRESS','DONE')),
  response     jsonb,
  http_status  int,
  created_at   timestamptz NOT NULL,
  PRIMARY KEY (user_id, endpoint, key)
);
```

승인된 기준정보와 추가 전용 테이블은 `BEFORE UPDATE OR DELETE` 트리거로 막는다.

### D. API

| 메서드·경로 | 하는 일 | 권한 |
|---|---|---|
| POST /api/v1/lots | LOT 투입 (제품·라우팅 개정 고정) | 생산 관리자 |
| GET /api/v1/lots/{lotId} | LOT 현재 상태 | 모두 |
| GET /api/v1/lots/{lotId}/track-in-check?equipmentId= | 화면용 조건 미리보기 (판정 아님) | 작업자 |
| POST /api/v1/lots/{lotId}/track-in | 작업 시작 (장비, 레시피, 예상 버전, 자재 스캔) | 작업자 |
| POST /api/v1/lots/{lotId}/track-in/cancel | 시작 취소 (장비 시작 전) | 작업자 |
| POST /api/v1/lots/{lotId}/track-out | 작업 완료 (계측값 포함) → 다음 공정 결정 | 작업자 |
| POST /api/v1/lots/{lotId}/holds | 수동 보류 | 작업자 이상 |
| POST /api/v1/lots/{lotId}/split | LOT 분할 (V1) | 품질 승인자 |
| POST /api/v1/runs/{runId}/material-movements | 자재 투입·반납 | 작업자 |
| GET /api/v1/holds?status=OPEN | 보류함 | 품질 승인자 |
| POST /api/v1/holds/{holdId}/decisions | 보류 결정 | 품질 승인자 |
| GET /api/v1/equipment/{id}/dispatch-list | 장비별 대기 LOT 목록 (V1) | 생산 관리자·작업자 |
| GET /api/v1/wip | 공정별 대기·진행 LOT 현황 | 모두 |
| GET /api/v1/lots/{lotId}/timeline | LOT 전체 이력 | 모두 |
| POST /api/v1/master-data/{kind}/revisions | 기준정보 초안 | 기준정보 관리자 |
| POST /api/v1/master-data/{kind}/revisions/{id}/approve | 승인 | 품질 승인자 |
| POST /internal/v1/equipment-dispatches | 장비에 작업 지시 전달 (장비 쪽이 받음) | outbox 중계 |
| POST /internal/v1/equipment-events | 장비 시작·완료 보고 수신 | 장비 서비스 |
| POST /internal/v1/inspection-results | 검사 결과 수신 | 검사 worker |

**응답 규칙:** 201·202 성공, 403 권한, 409 충돌·버전 불일치·멱등키 재사용, 422 업무 조건 위반 (사유 코드 배열), 503 잠금 시간 초과. 오류 본문은 RFC 9457(problem+json) 형식.

**Track-in 요청·응답 예시**

```http
POST /api/v1/lots/LOT-261207-004/track-in
Idempotency-Key: 6f1c2a0e-7d4b-4f7e-9d0a-1b2c3d4e5f60
Content-Type: application/json

{
  "equipment_id": "FUR-02",
  "recipe_revision": "oxide-demo-r1",
  "expected_version": 7
}
```

```http
HTTP/1.1 422 Unprocessable Content
Content-Type: application/problem+json

{
  "type": "https://wafermes.local/problems/track-in-rejected",
  "title": "Track-in 조건 불충족",
  "status": 422,
  "lot_id": "LOT-261207-004",
  "lot_version": 7,
  "reasons": [
    {
      "code": "EQUIPMENT_NOT_QUALIFIED",
      "message": "FUR-02는 S20 열산화에 자격이 없습니다",
      "contact_role": "PRODUCTION_MANAGER"
    }
  ],
  "request_id": "req-01JF..."
}
```

**Track-out 요청 예시 (계측 공정)**

```json
{
  "run_id": 1042,
  "expected_version": 9,
  "measurements": [
    { "slot": 1,  "item": "CD_NM", "value": 251.2 },
    { "slot": 7,  "item": "CD_NM", "value": 249.8 },
    { "slot": 13, "item": "CD_NM", "value": 262.1 },
    { "slot": 19, "item": "CD_NM", "value": 250.4 },
    { "slot": 25, "item": "CD_NM", "value": 248.9 }
  ]
}
```

응답: `200`, `{"judgement":"FAIL","transition":"REWORK","next_step":"R45","rework_count":1,"lot_version":10}`

**대기 목록 정렬 (V1):** Q-time 남은 비율 오름차순(경고 구간 우선) → 우선순위 → 현재 단계 도착 시각.

### E. 사유 코드

| 코드 | HTTP | 뜻 | 화면 안내 대상 |
|---|---|---|---|
| STEP_MISMATCH | 422 | LOT 현재 공정과 장비 공정이 다름 | 작업자 |
| LOT_NOT_WAITING | 422 | LOT가 WAIT가 아님 (RUN·결정 대기·종료) | 작업자 |
| EQUIPMENT_NOT_QUALIFIED | 422 | 이 공정에 자격 없는 장비 | 생산 관리자 |
| EQUIPMENT_BUSY | 422 | 장비가 다른 LOT 작업 중 | 작업자 |
| EQUIPMENT_DOWN | 422 | 장비가 정지·엔지니어링 상태 | 생산 관리자 |
| RECIPE_MISMATCH | 422 | 레시피 개정이 라우팅과 다름 | 기준정보 관리자 |
| QTIME_EXCEEDED | 422 | Q-time 초과 | 품질 담당자 |
| LOT_ON_HOLD | 422 | 열린 보류 있음 | 품질 담당자 |
| MEASUREMENT_MISSING | 422 | 샘플 계측값 누락 | 작업자 |
| EQUIPMENT_COMPLETION_MISSING | 422 | 장비 완료 증거 없음 | 작업자 |
| MATERIAL_INSUFFICIENT | 422 | 자재 가용량 부족 | 생산 관리자 |
| MATERIAL_EXPIRED | 422 | 자재 유효기간 지남 | 생산 관리자 |
| MATERIAL_NOT_ALLOWED | 422 | 이 공정에 쓸 수 없는 자재 | 작업자 |
| EVIDENCE_REQUIRED | 422 | 보류 결정 근거 없음 | 품질 담당자 |
| RECLEAN_LIMIT | 422 | 재세정 한도 초과 (REJECT만 가능) | 품질 담당자 |
| SELF_APPROVAL | 403 | 작성자 본인 승인 | — |
| PERMISSION_DENIED | 403 | 역할 권한 없음 | — |
| VERSION_CONFLICT | 409 | LOT·보류 버전 불일치 | 화면 새로고침 |
| IDEMPOTENCY_KEY_REUSED | 409 | 같은 키 다른 본문 | 개발자 |
| REQUEST_IN_PROGRESS | 409 | 같은 키 요청 처리 중 | 잠시 후 재시도 |
| LOCK_TIMEOUT | 503 | 잠금 대기 3초 초과 | 자동 재시도 |

보류 사유 코드: QTIME_EXCEEDED, THK_OOS, REWORK_LIMIT, DEFECT, EQUIPMENT_ABORT, RECIPE_MISMATCH_REPORTED, MANUAL.

### F. 이벤트

| 방향 | 이벤트 |
|---|---|
| MES 내부 | LotStarted, LotTrackedIn, LotTrackedOut, LotMoved, LotReworked, QTimeWarning, QTimeExceeded, LotSplit, QualityHoldOpened, QualityHoldResolved, MaterialIssued (모두 .v1) |
| MES → 장비 | WorkRunDispatched.v1 (execution_ref, 장비, 레시피 개정, 대상 웨이퍼, 만료 시각) |
| 장비 → MES | EquipmentRunObserved.v1 (outcome: STARTED / COMPLETED / ABORTED) |

- `correlation_id`는 LOT 단위로, `causation_id`는 바로 앞 사건을 가리킨다.
- 발신은 중복 전달을 전제로 하고, 받는 쪽 inbox가 중복을 막는다.
- 수신 처리 순서: ① (source_id, event_id) 중복 확인 → ② 스키마 검증 → ③ stream_epoch·seq 확인 (역전이면 보관) → ④ execution_ref·레시피 대조 → ⑤ 업무 반영 + inbox PROCESSED를 한 트랜잭션.

**장비 시작 보고 예시**

```json
{
  "event_type": "EquipmentRunObserved",
  "schema_version": 1,
  "event_id": "evt-sim-0003",
  "source_id": "furnace-sim-01",
  "stream_epoch": "boot-001",
  "seq": 3,
  "occurred_at": "2026-12-01T00:00:10Z",
  "correlation_id": "lot-demo-001",
  "payload": {
    "execution_ref": "exec-demo-001",
    "route_step": 2,
    "recipe_revision": "oxide-demo-r1",
    "phase": "LOAD",
    "outcome": "STARTED",
    "data_origin": "SIMULATED"
  }
}
```

완료 보고는 같은 형식에 `phase: "UNLOAD"`, `outcome: "COMPLETED"`이다. 이벤트의 `route_step: 2`는 장비 쪽 표기(순번)이며, MES 안에서는 S20으로 대응시킨다.

### G. SEMI 표준 용어 맞추기와 장애 대응

원문은 유료라서 공개 개요 수준으로 이름과 상태만 맞추고, 정식 적합성은 주장하지 않는다.

| 이 프로젝트의 개념 | 표준 | 맞출 내용 |
|---|---|---|
| Track-in 시 작업 지시, execution_ref | E40 Process Job | 공정 작업 ID, 레시피·대상 웨이퍼, 작업 상태 |
| 캐리어 단위 작업 묶음 | E94 Control Job | 여러 공정 작업을 캐리어 단위로 시작·정지 |
| LOT 캐리어, 슬롯 | E87 Carrier Management | 캐리어 ID와 슬롯 맵 확인 뒤 시작 |
| wafer | E90 Substrate Tracking | 웨이퍼 위치와 처리 상태 이력 |
| 장비 상태 | E10 | 생산·대기·엔지니어링·계획 정지·비계획 정지·비가동 6개 상태 |
| 장비 통신 | E5·E30(SECS-II·GEM), E37(HSMS) | 심화에서 HSMS 모사 어댑터 |

**적용 순서:** MVP는 이름·상태값(E40·E90·E10) → V1은 슬롯 맵 확인(E87) → 심화는 캐리어 묶음·HSMS 모사(E94·E37).

| 위험 | 대응 | 시험 |
|---|---|---|
| DB 저장 전에 종료 / 저장 후 응답 유실 | 롤백 또는 같은 키로 기존 결과 확인. 저장 지점별 강제 종료 시험 | TC-EXE-007·010 |
| 장비 완료 보고 누락 | LOT를 RUN에 두고 UNKNOWN 검토. 자동 Track-out 하지 않음 | V1 TC-INT-* |
| Q-time 타이머 작업이 멈춤 | Track-in 때 한 번 더 직접 계산해 막는다 | TC-QT-004 |
| 스캐너와 Track-in이 동시에 초과 발견 | 열린 보류 부분 고유 인덱스로 하나만 생성 | TC-QT-005 |
| 라우팅 개정 중 진행 LOT | LOT는 투입 때 고정한 개정을 따른다. 바꾸려면 명시적 이행 작업 (심화) | TC-LOT-001 |
| 검사 worker 다운·적체 | lease와 시도 번호, 재시도 상한, 품질 확인 경로 | 심화 |
| outbox 발신 계속 실패 | 10회 뒤 DEAD, 운영 콘솔에서 수동 재처리 | V1 |
| 폐쇄망 설치·롤백 | 이미지·모델 해시 고정, 새·이전 버전 동작 확인, DB와 파일 함께 복원 | TC-OPS-001·002 |

### H. 미결 사항

| # | 질문 | 기본안 | 언제 정하나 |
|---|---|---|---|
| 1 | Q-time 초과 LOT를 예외 승인으로 진행시킬 수 있게 할까 | MVP는 불가 (재세정·불합격만) | V1 시작 전 |
| 2 | 배치 장비(열산화로 여러 LOT 동시) 지원 | 범위 밖, 1장비 1LOT | 후속 |
| 3 | 웨이퍼 단위 Track-in(일부 웨이퍼만 처리) | 범위 밖, LOT 단위만 | 후속 |
| 4 | 우선순위 변경 시 대기 목록 즉시 반영 방식 | 화면 폴링 10초 | V1 |
| 5 | 감광막 사용량을 고정 10 mL로 둘지, 레시피에 둘지 | 레시피 속성으로 둠 | W05 |
| 6 | 시간대 표시 | 저장 UTC, 화면 Asia/Seoul 고정 | W01 |
| 7 | 실시간 갱신 (SSE) 도입 | MVP 폴링, V1에서 SSE 검토 | V1 |

### 면접 데모 (5분)

LOT 하나가 7공정을 지나며 **Q-time 경고 → 포토 재작업 → 검사 결함으로 분할·보류 → 해제 → 완료**까지 가는 과정을 재현한다. 그리고 그 LOT의 이력 화면에서 각 판단의 근거를 보여준다. 어디서 잠그고 왜 그 순서인지, 성능 수치가 어떤 노트북·부하에서 나왔는지 설명한다. 시간 배분은 16장 대본을 따른다.
