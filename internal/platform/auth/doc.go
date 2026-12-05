// 파일: internal/platform/auth/doc.go
// 목적: auth 패키지 설명을 한 곳에 둔다 (00-공통규칙 6장).
// 기능: package auth 문서 주석
// 연관:
//   - internal/platform/auth/password.go — argon2id 해시·검증
//   - internal/platform/auth/session.go — 세션 발급·조회·만료·로그아웃
//   - internal/platform/auth/middleware.go — 인증·권한 미들웨어
//   - internal/platform/auth/actor.go — 요청의 행위자와 역할 이름
//   - docs/ai-tasks/00-공통규칙.md — 3장 역할 이름·사유 코드
//   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
//   - 요구사항: FR-SEC-02

// Package auth 는 "누가 이 요청을 보냈는가"와 "그 사람이 이 일을 할 수 있는가"만 다룬다.
// 업무 판단은 하지 않는다 — 역할이 맞아도 순서·장비·Q-time 위반은 각 업무 서비스가 따로 막는다.
//
// 비밀번호는 argon2id 해시로만, 세션 토큰은 sha256 해시로만 저장한다.
// DB 가 새더라도 평문 비밀번호나 쓸 수 있는 쿠키가 바로 나오지 않게 하기 위해서다.
package auth
