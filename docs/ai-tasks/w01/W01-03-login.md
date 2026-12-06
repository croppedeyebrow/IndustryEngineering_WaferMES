<!--
파일: docs/ai-tasks/w01/W01-03-login.md
목적: [W01-03] 로그인 슬라이스 (사용자·세션·역할·로그인 화면) 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w01/README.md — 1주차 개요
  - docs/ai-tasks/w01/W01-02-system-status.md — 선행 작업
  - docs/ai-tasks/w02/W02-01-route-view.md — 후속 작업
  - 요구사항: FR-SEC-02
-->

# [W01-03] 로그인 슬라이스 (사용자·세션·역할·로그인 화면)

| 항목 | 내용 |
|---|---|
| 브랜치 | `feat/w01-03-login` |
| 주차 | 1주차 (12/07 ~ 12/13) — 기반 슬라이스: 부트스트랩·시스템 상태·로그인 |
| 계획 시간 | 6h |
| 선행 작업 (master 병합 필요) | [W01-02](../w01/W01-02-system-status.md) `feat/w01-02-system-status` |
| 관련 요구사항·시험 | FR-SEC-02 |

## 목표

작업자·관리자·품질 담당자가 로그인하고, 역할에 맞는 메뉴만 보며, 권한 없는 API는 403이 된다. 세션 조회는 캐시로 가볍게 한다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `0002_auth`: `users`, `sessions`, `service_token`; sqlc 쿼리 |
| 백엔드 | argon2id, 로그인·로그아웃·`/me`, 인증 미들웨어(세션·서비스 토큰), Router의 Roles 검사, 개발용 `wafermes user add` 명령 |
| 캐싱 | `session:{token_hash}` 60초 캐시, 로그아웃 시 즉시 Invalidate |
| 통신 | 세션 쿠키, `/internal/v1`은 Bearer 토큰만; SSE `/api/v1/events`에 세션 인증 적용 |
| 프론트 | `features/auth/LoginPage`, `useMe`, `AuthGuard`(401 → /login), 역할별 메뉴, 로그아웃 버튼 |
| 시험 | 로그인·만료·잘못된 비밀번호, 서비스 토큰 범위, **권한 전수 시험 틀**(`Router.Routes()` 순회), LoginPage Vitest |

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

공정 기능 없음. 역할은 공정의 '누가 무엇을 판단하나'(기획서 3장)를 그대로 따른다: 작업자=Track-in/out, 생산 관리자=LOT 투입, 품질 승인자=보류 결정.

## 와이어프레임 (UI/UX)

```
/login
┌──────────── WaferMES ────────────┐
│  사용자 ID  [ op01            ]  │
│  비밀번호   [ ••••••••        ]  │
│            [   로그인 (Enter) ]  │
│  ⚠ 아이디 또는 비밀번호가 틀립니다 │
└──────────────────────────────────┘

로그인 후 (AppShell)
┌ ● DB ● 실시간 ─────────────────────── op01 (작업자) [로그아웃] ┐
│ 메뉴: 작업 콘솔 | LOT 목록 | WIP           ← 역할별로 다름     │
└──────────────────────────────────────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
go run ./cmd/wafermes migrate up
go run ./cmd/wafermes user add --id op01 --name 작업자1 --roles OPERATOR --password devpass   # 개발용 (W02-01 시드가 대체)
curl.exe -s -c "$env:TEMP\c.txt" -X POST localhost:8080/api/v1/auth/login -d '{"user_id":"op01","password":"devpass"}'
curl.exe -s -b "$env:TEMP\c.txt" localhost:8080/api/v1/me | jq
```

## ERD

```mermaid
erDiagram
    users ||--o{ sessions : "로그인"
    users {
        text id PK
        text display_name
        text password_hash "argon2id"
        text_arr roles
        boolean active
    }
    sessions {
        bytea token_hash PK
        text user_id FK
        timestamptz expires_at
    }
    service_token {
        text id PK
        bytea token_hash UK
        text_arr roles
        boolean active
    }
```

이번 작업에서 **새로 만드는 테이블**: `users`, `sessions`, `service_token` (나머지는 기존 테이블 참조)

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `db/migrations/0002_auth.up.sql / .down.sql` | users, sessions, service_token | DB |
| `db/queries/auth.sql` | 사용자·세션·토큰 조회/생성/삭제 | DB |
| `internal/platform/auth/{password.go,session.go,middleware.go,actor.go}` | 해시, 세션, 인증·인가, Actor | 백엔드 |
| `internal/app/auth_handlers.go` | login, logout, me | 백엔드 |
| `cmd/wafermes/user.go` | user add (개발용) | 백엔드 |
| `internal/platform/testkit/login.go` | LoginAs(t, srv, role) 시험 헬퍼 | 시험 |
| `internal/app/permission_test.go` | 권한 전수 시험 | 시험 |
| `web/src/features/auth/{LoginPage.tsx,useMe.ts,api.ts}` | 로그인 화면·현재 사용자 | 프론트 |
| `web/src/app/{AuthGuard.tsx,Nav.tsx,routes.tsx}` | 가드, 역할별 메뉴, 라우팅 | 프론트 |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

- 비밀번호: argon2id m=19456 t=2 p=1, 솔트 16B, 키 32B, PHC 문자열 저장, 상수 시간 비교.
- 세션: 쿠키 `wm_session`(32B 난수 base64url), DB엔 sha256, HttpOnly·SameSite=Strict·Path=/, Secure는 `WAFERMES_COOKIE_SECURE`, 8시간(clock 기준).
- 캐시: 인증 미들웨어는 `session:{hash}`를 60초 캐시. 만료 시각은 캐시 값에도 넣어 캐시 적중 시에도 검사. 로그아웃은 DB 삭제 + 캐시 Invalidate.
- 서비스 토큰: `Authorization: Bearer`, `/internal/v1/`만. `/api/v1/`은 세션만.
- 인가: Route.Roles에 Actor 역할이 하나라도 있으면 통과. Roles가 비어 있는 라우트는 공개 목록(`/system/status`, `/auth/login`)에 있어야 하며, 아니면 서버 기동 시 패닉.
- 응답: 401 `UNAUTHENTICATED`, 403 `PERMISSION_DENIED`, 로그인 실패 401 (사용자 없음과 비밀번호 틀림 구분 없음).
- `GET /api/v1/me` → `{"user_id":"op01","display_name":"작업자1","roles":["OPERATOR"]}`.
- 권한 전수 시험: `Router.Routes()`의 모든 라우트 × 모든 역할 → 허용 역할은 403이 아니고, 그 외는 403. 이후 작업에서 라우트가 늘면 자동으로 검사된다.
- 프론트: `AuthGuard`가 `useMe` 401이면 `/login?next=`로. 메뉴 표:

| 역할 | 메뉴 |
|---|---|
| OPERATOR | 작업 콘솔, LOT 목록, WIP |
| PRODUCTION_MANAGER | LOT 목록, WIP, 작업 콘솔, 기준정보 |
| QUALITY_APPROVER | 보류함, LOT 목록, WIP |
| MASTERDATA_ADMIN | 기준정보, LOT 목록, WIP ([W02-01](../w02/W02-01-route-view.md)에서 추가 — 그 와이어프레임의 "메뉴는 기준정보 관리자·생산 관리자") |
| 그 외 | LOT 목록, WIP |

(아직 없는 화면 메뉴는 "준비 중" 표시 — 화면이 들어온 항목만 링크가 된다)

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w01/W01-03-login.md`
- `- 요구사항: FR-SEC-02`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - `db/migrations.go` (W01-02)
  - `db/migrations/0001_platform.up.sql` (W01-02)
  - `db/queries/platform.sql` (W01-02)
  - `internal/platform/db/{db.go` (W01-02)
  - `internal/platform/apperr/apperr.go` (W01-02)
  - `internal/platform/clock/clock.go` (W01-02)
  - `internal/platform/httpx/{middleware.go` (W01-02)
  - `internal/app/{app.go` (W01-02)
  - `internal/config/config.go` (W01-02)
  - `cmd/wafermes/{serve.go` (W01-02)
- 후속 작업(W02-01)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- 비밀번호 변경·사용자 관리 화면
- 로그인 시도 제한
- CSRF 토큰 (SameSite=Strict로 대체)

## 수용 기준

- [ ] 로그인 → 쿠키 → `/me`
- [ ] 틀린 비밀번호 401, 8시간 1분 뒤(Fake 시계) 401
- [ ] 로그아웃 직후 같은 쿠키 401 (캐시가 남아 있어도)
- [ ] 서비스 토큰으로 `/api/v1/me` 401
- [ ] 권한 전수 시험 통과
- [ ] SSE 연결도 로그인 필요
- [ ] 화면: 미로그인 시 /login, 역할별 메뉴

## 확인 명령

```powershell
task gen lint test test-web check-headers
```

## 주의할 점

- 캐시 적중 경로에서도 만료를 검사하지 않으면 로그아웃·만료가 최대 60초 늦게 반영된다.

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w01/W01-03-login.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c feat/w01-03-login
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W01-03] 로그인 슬라이스 (사용자·세션·역할·로그인 화면)"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
