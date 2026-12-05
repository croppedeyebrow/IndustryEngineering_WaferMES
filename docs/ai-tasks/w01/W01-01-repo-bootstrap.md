<!--
파일: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
목적: [W01-01] 저장소 부트스트랩·헤더 주석 검사 작업을 AI와 함께 수직 슬라이스(DB·백엔드·캐싱·통신·프론트·시험)로 구현하기 위한 지시문서.
기능: 계층별 구성, 공정 흐름, 와이어프레임, 개발자 흐름, ERD, 파일 구조, 상세 명세, 수용 기준, AI 지시문
연관:
  - docs/ai-tasks/00-공통규칙.md — 공통 규칙 (0장 수직 슬라이스, 6장 주석)
  - docs/ai-tasks/01-아키텍처.md — 계층·캐싱·통신 규약, 전체 ERD·파일 구조
  - docs/ai-tasks/w01/README.md — 1주차 개요
  - docs/ai-tasks/w01/W01-02-system-status.md — 후속 작업
  - 요구사항: —
-->

# [W01-01] 저장소 부트스트랩·헤더 주석 검사

| 항목 | 내용 |
|---|---|
| 브랜치 | `chore/w01-01-repo-bootstrap` |
| 주차 | 1주차 (12/07 ~ 12/13) — 기반 슬라이스: 부트스트랩·시스템 상태·로그인 |
| 계획 시간 | 3h |
| 선행 작업 (master 병합 필요) | 없음 |
| 관련 요구사항·시험 | — |

## 목표

`00-초기설정-명령.md`를 실행해 Go·프론트·DB·CI가 모두 도는 빈 저장소를 만들고, 헤더 주석 검사기를 CI에 붙인다.

## 계층별 구성 (한 PR에서 모두 완성)

| 계층 | 이번 작업에서 할 일 |
|---|---|
| DB | `deploy/compose.dev.yml` 개발 DB, `sqlc.yaml` (마이그레이션은 W01-02) |
| 백엔드 | `cmd/wafermes/main.go` 하위 명령 분기 (help만 동작) |
| 캐싱 | 없음 — 기반 작업 |
| 통신 | 없음 — 기반 작업 (Vite 개발 프록시 `/api → :8080` 설정만) |
| 프론트 | Vite+React+TS 생성, `web/src/{lib,components,features,app}` 폴더, 빈 App |
| 시험 | Go 빈 시험 통과, Vitest 1개(샘플), `scripts/test_check_headers.py` |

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

공정 기능은 없다. 이후 모든 작업이 이 공정 흐름 위에 기능을 올린다.

## 와이어프레임 (UI/UX)

```
(화면 없음 — 빈 Vite 앱)
┌──────────────────────────────┐
│ WaferMES                     │
│ (W01-02에서 상태 표시줄 추가) │
└──────────────────────────────┘
```

## 개발자 흐름 (DX)

```powershell
# 처음 한 번
cat docs/ai-tasks/00-초기설정-명령.md      # 0~8단계 실행
task db-up && task lint test test-web check-headers
go run ./cmd/wafermes help
task web-dev                              # http://localhost:5173
```

## ERD

이번 작업은 DB 테이블을 만들거나 바꾸지 않는다. 전체 ERD는 [01-아키텍처 5장](../01-아키텍처.md).

## 파일 구조

| 경로 | 설명 | 계층 |
|---|---|---|
| `go.mod / go.sum` | Go 모듈 `github.com/croppedeyebrow/IndustryEngineering_WaferMES` (ORM 의존성 없음) | 백엔드 |
| `cmd/wafermes/main.go` | 하위 명령 분기: serve·migrate·seed·verify·help | 백엔드 |
| `Taskfile.yml` | 개발 명령 모음 (Makefile 대신): db-up, db-down, psql, gen, lint, check-headers, test, test-race, test-web, test-concurrency, test-chaos, run, dev, build | DX |
| `sqlc.yaml` | SQL → Go 생성 설정 (sqlc는 Docker 이미지로 실행) | DB |
| `deploy/compose.dev.yml` | 개발 PostgreSQL 16 (55432) | DB |
| `.env.example` | 환경변수 예시 | DX |
| `.golangci.yml` | Go 린트 규칙 | DX |
| `.github/workflows/ci.yml` | Go lint·test, web typecheck·test, 헤더 검사 | DX |
| `.github/pull_request_template.md` | PR 형식 | DX |
| `scripts/check_headers.py` | 헤더 주석 검사기 | DX |
| `scripts/test_check_headers.py` | 검사기 시험 (pytest) | 시험 |
| `web/vite.config.ts` | 개발 프록시, Vitest 설정 | 프론트 |
| `web/src/App.tsx` | 빈 앱 | 프론트 |
| `web/src/App.test.tsx` | Vitest 샘플 | 시험 |
| `README.md` | 한 줄 소개 + 실행법 (W09-01에서 완성) | DX |
| `CLAUDE.md, docs/ai-tasks/**, docs/WaferMES/**` | 지시문서·기획서 | DX |

전체 구조는 [01-아키텍처 6장](../01-아키텍처.md).

## 상세 명세

### 실행 순서

`docs/ai-tasks/00-초기설정-명령.md`를 순서대로 실행한다. **1단계 레포 연결(클론·첫 push·master 보호)은 이 브랜치를 만들기 전에 master에서 끝낸다.** 2단계는 점검 스크립트를 먼저 돌리고 `없음`·`버전 낮음` 항목만 설치한다 (이미 설치된 언어는 건너뜀). 설치 후 점검 스크립트 재실행 결과(모두 OK)를 PR 본문에 붙인다. `go.mod`의 go 지시어와 CI의 Go·Node 버전은 그 결과의 로컬 버전에 맞춘다.

### Taskfile.yml (Makefile 대신 — 윈도우·리눅스 공용)

```yaml
# 파일: Taskfile.yml  (헤더 주석 전체는 6장 형식으로)
version: '3'
vars:
  ROUNDS: '{{.ROUNDS | default "20"}}'
  SQLC_IMAGE: sqlc/sqlc:latest   # 설치 시점 최신 버전 태그로 고정할 것 (예: sqlc/sqlc:1.x.y)
tasks:
  db-up:      { cmds: ['docker compose -f deploy/compose.dev.yml up -d --wait'] }
  db-down:    { cmds: ['docker compose -f deploy/compose.dev.yml down'] }
  psql:       { cmds: ['docker compose -f deploy/compose.dev.yml exec db psql -U wafermes -d wafermes {{.CLI_ARGS}}'] }
  gen:        { cmds: ['docker run --rm -v "{{.USER_WORKING_DIR}}:/src" -w /src {{.SQLC_IMAGE}} generate'] }
  check-headers: { cmds: ['python scripts/check_headers.py'] }
  lint:       { cmds: ['golangci-lint run ./...', { task: check-headers }] }
  test:       { cmds: ['go test -count=1 -p 1 ./...'] }                  # 로컬(윈도우): race 없음
  test-race:  { cmds: ['go test -race -count=1 -p 1 ./...'] }            # CI(리눅스) 또는 C 컴파일러 있을 때
  test-web:   { dir: web, cmds: ['npm run typecheck', 'npm test'] }
  test-concurrency:
    env: { ROUNDS: '{{.ROUNDS}}' }
    cmds: ['go test -count=1 -tags concurrency ./test/concurrency/...']
  test-chaos: { cmds: ['go test -count=1 -tags chaos ./test/chaos/...'] }
  run:        { cmds: ['go run ./cmd/wafermes serve'] }
  web-dev:    { dir: web, cmds: ['npm run dev'] }
  dev:        { deps: [run, web-dev] }                                   # 두 프로세스 병렬
  build:
    cmds:
      - npm --prefix web ci
      - npm --prefix web run build
      - go build -o bin/wafermes{{exeExt}} ./cmd/wafermes
```

- **`dotenv`를 쓰지 않는다.** `.env`는 `.gitignore` 대상이라 CI에 없다. 설정 기본값은 Go 코드(`internal/config`)가 갖고, 로컬의 `.env`는 있으면 앱이 읽는다 (W01-02). 그래서 CI는 `.env` 없이 `task test-race`를 그대로 돈다.
- 여러 작업을 한 번에: `task lint test test-web check-headers`
- 변수 넘기기: `task test-concurrency ROUNDS=1000`
- CI(리눅스)는 같은 Taskfile을 쓰되 `task test-race`를 돈다.

### deploy/compose.dev.yml (서비스 이름은 반드시 `db`)

Taskfile의 `psql` 태스크가 `exec db`를 쓰므로 서비스 이름을 `db`로 고정한다 (`postgres` 등으로 짓지 않는다).

```yaml
# 파일: deploy/compose.dev.yml  (헤더 주석 전체는 6장 형식으로)
name: wafermes-dev
services:
  db:                                    # ← 이름 고정: Taskfile psql·db-up이 의존
    image: postgres:16
    environment:
      POSTGRES_USER: wafermes
      POSTGRES_PASSWORD: wafermes
      POSTGRES_DB: wafermes
    ports: ["55432:5432"]
    volumes: ["wafermes-pg:/var/lib/postgresql/data"]
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U wafermes -d wafermes"]
      interval: 2s
      timeout: 3s
      retries: 30
volumes:
  wafermes-pg:
```

### .env.example

```
# 파일: .env.example  (헤더 주석 전체는 6장 형식으로)
WAFERMES_DB_URL=postgres://wafermes:wafermes@localhost:55432/wafermes?sslmode=disable
WAFERMES_ADDR=:8080
WAFERMES_LOG_LEVEL=info
WAFERMES_COOKIE_SECURE=false
```

값은 `internal/config`의 기본값과 같게 둔다. `.env`가 없어도(CI) 기본값으로 동작한다.

### scripts/check_headers.py

- 대상: `git ls-files` 중 `.go .sql .py .ts .tsx .yaml .yml .ps1 .md`, `Dockerfile`, `compose*.yml` (Taskfile.yml 포함). 경로는 `/`로 비교 (윈도우 `\\` 정규화).
- 제외: `internal/platform/db/gen/`, `web/node_modules/`, `web/dist/`, `go.sum`, `*.json`(도구 형식), `web/src/vite-env.d.ts`, 바이너리.
- 앞 60줄 주석 안에서 검사: `파일:` 값 = 실제 경로, `목적:` `기능:` `연관:` 존재·비어 있지 않음, `연관:`에 `지시문서:` 줄 — **예외는 저장소 루트의 `CLAUDE.md`·`README.md`와 `docs/` 아래 문서**(문서 자신이 지시문서이거나 기준 문서이므로. 검사기에 규칙 고정, `.github/` 아래 파일은 예외 아님). 예외 파일도 `파일:` `목적:` `기능:` `연관:` 네 키는 필수, 연관 경로 존재(`(예정 W`가 있는 줄은 건너뜀).
- 우리 형식 JSON(`sim/**/*.json`, `seed/**/*.json`)은 최상위 `_meta`에 같은 키.
- 표준 라이브러리만, 실패 시 파일별 이유 출력 + 종료 코드 1.

### CI

- **CI는 ubuntu-latest(리눅스)**: 로컬 윈도우 + CI 리눅스로 두 OS에서 검증된다. 윈도우 러너는 Linux 컨테이너(testcontainers)를 못 돌리므로 쓰지 않는다.
- job `go`: setup-go(`go-version-file: go.mod` — 로컬 Go 버전과 자동 일치) → golangci-lint → `go test -race` (task test-race) → `task test-concurrency ROUNDS=50`(W04-01부터)
- job `web`: setup-node(**`node-version: '22'` 고정** — 로컬 Node 메이저와 맞춤. `lts/*`는 로컬보다 앞서 나갈 수 있어 쓰지 않는다) → `npm ci` → `npm run typecheck`(`tsc -b`) → `npm test`
- CI에는 `.env`가 없다 — Taskfile이 dotenv를 쓰지 않으므로 추가 단계 없이 동작해야 한다.
- job `headers`: `python scripts/check_headers.py`, `python -m pytest scripts -q`

## 헤더 주석에 적을 연관 정보

00-공통규칙 6장 형식으로 **이 작업에서 만들거나 고치는 모든 파일** 맨 위에 `파일:` `목적:` `기능:` `연관:`을 단다. `연관:`에는 최소:

- `- 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md`
- `- 요구사항: 없음 (기반 코드)`
- 같은 슬라이스의 다른 계층 파일 (예: 마이그레이션 ↔ sqlc 쿼리 ↔ 서비스 ↔ 핸들러 ↔ 화면 api.ts ↔ 화면 컴포넌트 ↔ 시험)
- 발행·구독하는 이벤트와 그 반대편 파일 (예: 서비스의 `bus.Publish(lot.changed)` ↔ `web/src/lib/eventInvalidation.ts`)
- 쓰는 캐시와 그 무효화 위치
- 선행 작업에서 만든 파일 중 이 파일이 쓰는 것:
  - (없음)
- 후속 작업(W01-02)에서 생길 파일은 `(예정 Wxx-xx)`로 표시, 이번 작업으로 관계가 생긴 기존 파일 헤더도 갱신

## 만들지 않을 것

- DB 스키마·마이그레이션 (W01-02)
- HTTP 서버 (W01-02)
- ORM·쿼리 빌더 설치

## 수용 기준

- [ ] 도구 점검 스크립트 모든 줄 OK (PR에 출력 첨부), 이미 있던 언어는 재설치하지 않음
- [ ] `task lint test test-web check-headers` 녹색
- [ ] `.github/pull_request_template.md`가 헤더 검사 통과 (`지시문서:` 줄 있음, `파일:` 값에 다른 글자 없음)
- [ ] `docker compose -f deploy/compose.dev.yml ps`에서 서비스 이름이 `db`, `docker compose -f deploy/compose.dev.yml exec db pg_isready -U wafermes` 성공, `task psql -- -c "select 1"` 성공
- [ ] `.env`를 지운 상태에서도 `task test` 통과 (CI와 같은 조건)
- [ ] `npm run typecheck`가 `tsc -b`이고, 일부러 타입 오류를 넣으면 실패함
- [ ] `go run ./cmd/wafermes help` 출력
- [ ] 레포 master에 README·.gitignore 첫 커밋 존재, master 보호 규칙 켜짐, 이 작업은 PR로 병합
- [ ] CI 세 job 녹색
- [ ] 헤더 없는 임시 파일·없는 연관 경로 → 검사기 실패 (pytest로 확인)
- [ ] `go.mod`에 ORM·쿼리 빌더 없음

## 확인 명령

```powershell
task db-up
task lint test test-web check-headers
python -m pytest scripts -q
```

## 주의할 점

- `C:\Dev\sideproject\Engineering\WaferMES`에서 작업한다 — 비어 있으면 클론, 파일이 있으면 원격 연결 (OneDrive 동기화 폴더·한글·공백 경로 금지).
- 줄바꿈은 `.gitattributes`로 LF 고정 — 윈도우에서 만든 파일이 CI(리눅스)에서 깨지지 않게.
- 공개 저장소다. 첫 커밋 전 `git status`로 `.env`·토큰이 없는지 확인한다.
- Vite가 만든 기본 파일(App.css 등)도 헤더 주석 대상이다. 쓰지 않는 파일은 지운다.

## AI에게 줄 지시문 (복사해서 사용)

```
docs/ai-tasks/00-공통규칙.md, docs/ai-tasks/01-아키텍처.md, docs/ai-tasks/w01/W01-01-repo-bootstrap.md 를 끝까지 읽어.

1. git switch master && git pull --ff-only && git switch -c chore/w01-01-repo-bootstrap
2. '수용 기준'을 시험 코드로 먼저 작성하고 실패를 확인해.
3. '계층별 구성' 6칸(DB·백엔드·캐싱·통신·프론트·시험)을 이 브랜치 하나에서 모두 완성해. 백엔드만 하고 화면을 미루지 마.
4. ORM·쿼리 빌더는 쓰지 말고 SQL은 db/queries/*.sql 에 직접 써서 sqlc로 생성해.
5. 와이어프레임대로 화면을 만들고, ERD·파일 구조 표에 없는 테이블·파일을 추가해야 하면 먼저 물어봐.
6. 모든 새·수정 파일에 헤더 주석(파일·목적·기능·연관)과 함수 문서 주석을 달고, 관계가 생긴 기존 파일 헤더도 갱신해.
7. 끝나면 task check-headers 와 아래 확인 명령 결과, 화면 확인 방법, PR 제목 "[W01-01] 저장소 부트스트랩·헤더 주석 검사"의 PR 본문 초안을 보여줘.
```

## 완료 체크

- [ ] 수용 기준 전부 통과
- [ ] 계층 6칸 완성, 와이어프레임대로 화면에서 직접 확인 (PR에 캡처)
- [ ] ORM·쿼리 빌더 없음, 판정 경로가 캐시를 읽지 않음
- [ ] 모든 새·수정 파일 헤더 주석·함수 문서 주석, `task check-headers` 통과, 연관 기존 파일 헤더 갱신
- [ ] 00-공통규칙 5장 완료 정의 충족, Squash merge, 브랜치 삭제
- [ ] 병합 뒤 `docs/ai-tasks/진척.md` 상태를 `병합`으로 갱신
