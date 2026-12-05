<!--
파일: .github/pull_request_template.md
목적: PR 본문 형식을 통일한다.
기능: 작업·변경·확인·리뷰 포인트·소요 시간 칸
연관:
  - docs/ai-tasks/00-공통규칙.md — 2장 PR 규칙, 5장 완료 정의
  - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
-->

## 작업

- 지시문서: `docs/ai-tasks/...`
- 브랜치:
- 관련 FR / TC:

## 변경 내용

-

## 확인

- [ ] `task lint test`
- [ ] 동시성 시험 (해당 시)
- [ ] 마이그레이션 up → down → up (해당 시)
- [ ] 쓰기 API 멱등키·감사 기록 (해당 시)
- [ ] 계층 6칸 완성 (DB·백엔드·캐싱·통신·프론트·시험), 화면 캡처 첨부
- [ ] 모든 새·수정 파일 헤더 주석, `task check-headers`

```
(확인 명령 출력 요약)
```

## 리뷰 포인트

- 트랜잭션 경계:
- 잠금 순서:
- 만들지 않은 것:

## 소요 시간

계획 h / 실제 h
