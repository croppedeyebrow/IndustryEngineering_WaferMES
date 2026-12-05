<!--
파일: docs/ai-tasks/w07/README.md
목적: 7주차 작업의 목표·순서·점검 기준을 한 곳에 둔다.
기능: 주간 목표, 작업 순서표(브랜치 포함), 주말 점검, 위험
연관:
  - docs/ai-tasks/README.md — 전체 작업 목록
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙
  - docs/ai-tasks/01-아키텍처.md — 아키텍처
  - docs/ai-tasks/w07/W07-01-qtime.md — 작업 지시문서
  - docs/ai-tasks/w07/W07-02-qtime-guard-reclean.md — 작업 지시문서
  - docs/ai-tasks/w07/W07-03-photo-rework.md — 작업 지시문서
-->

# 7주차 — Q-time 이중 방어·재작업

| 항목 | 내용 |
|---|---|
| 기간 | 01/18 ~ 01/24 |
| 가용 시간 | 16h |
| 계획 시간 | 16h (여유 0h) |

## 이번 주 목표

Q-time 경고·초과가 화면에 실시간으로 뜨고, 초과 LOT는 어떤 경우에도 열산화에 들어가지 않으며, 재세정·재작업 경로가 화면에서 보인다.

## 작업 순서

한 작업 = 한 브랜치 = 한 PR = DB부터 화면까지. 앞 작업이 master에 병합된 뒤 다음 브랜치를 만든다.

| 순서 | 작업 | 제목 | 브랜치 | 시간 | 선행 |
|---|---|---|---|---|---|
| 1 | [W07-01](W07-01-qtime.md) | Q-time 슬라이스 (타이머·주기 검사·실시간 경고·Q-time 막대) | `feat/w07-01-qtime` | 9 | W06-03 |
| 2 | [W07-02](W07-02-qtime-guard-reclean.md) | Q-time 이중 방어·재세정 슬라이스 | `feat/w07-02-qtime-guard-reclean` | 4 | W07-01 |
| 3 | [W07-03](W07-03-photo-rework.md) | 포토 재작업 슬라이스 (재작업 경로·횟수·화면 표시) | `feat/w07-03-photo-rework` | 3 | W07-02 |

## 주말 점검

시나리오 ②·③을 가짜 시계 자동 시험 + 화면으로 확인.

## 이번 주 위험

스캐너와 Track-in이 동시에 초과를 발견하는 경쟁. 보류가 한 건만 생기는지 꼭 시험한다.
