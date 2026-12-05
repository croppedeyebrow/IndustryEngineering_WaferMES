<!--
파일: web/README.md
목적: 주석을 달 수 없는 도구 형식 파일(package.json, tsconfig*.json, .oxlintrc.json)이 무엇을 하는지 여기서 설명한다 (00-공통규칙 6장).
기능: 폴더 구조 설명, 도구 형식 파일 설명, npm 스크립트 설명
연관:
  - web/package.json — 의존성과 스크립트 (dev, build, test, typecheck, lint)
  - web/tsconfig.json — 프로젝트 참조만 가진 루트 설정
  - web/tsconfig.app.json — src/ 용 TypeScript 설정 (strict)
  - web/tsconfig.node.json — vite.config.ts 용 TypeScript 설정 (strict)
  - web/vite.config.ts — 개발 프록시·Vitest 설정
  - docs/ai-tasks/00-공통규칙.md — 6장 주석 규칙 (JSON 예외 조항)
  - Taskfile.yml — task test-web 이 typecheck·test 를 호출
  - web/src/lib/api.ts — strict 전제로 쓴 코드 (W01-02)
  - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
  - 요구사항: 없음 (기반 코드)
-->

# web — 프론트엔드 (Vite + React + TypeScript)

## 폴더

| 경로 | 쓰임 |
|---|---|
| `src/app/` | 앱 전역 설정 (라우터, react-query Provider) |
| `src/features/` | 화면 단위 기능 (LOT 목록, 공정 흐름 등) |
| `src/components/` | 여러 화면이 쓰는 공용 컴포넌트 |
| `src/lib/` | API 호출·이벤트 무효화 같은 공용 코드 |

## 도구 형식 파일 (주석을 쓸 수 없어 여기에 설명한다)

| 파일 | 설명 |
|---|---|
| `package.json` | 의존성(react, react-router-dom, @tanstack/react-query)과 아래 npm 스크립트 |
| `package-lock.json` | 의존성 버전 고정. CI는 `npm ci` 로 이 파일만 믿는다 |
| `tsconfig.json` | 자체 파일은 없고 app·node 두 설정을 참조만 한다 |
| `tsconfig.app.json` | `src/` 용. jsx, DOM 라이브러리, `strict`(널 검사 포함), 미사용 변수 검사 |
| `tsconfig.node.json` | `vite.config.ts` 용. node 타입, `strict` |
| `.oxlintrc.json` | Vite 기본 템플릿의 oxlint 규칙 (React Hooks 규칙 등). `npm run lint` |

### strict 를 켠 이유

두 tsconfig 모두 `"strict": true` 다. 끄면 `undefined`·`null` 이 타입에서 사라져서,
"응답을 아직 못 받은 쿼리", "하트비트를 못 받은 서버 시각" 처럼 이 프로젝트에 실제로 있는 상태를
타입 검사가 잡지 못한다 — `tsc -b` 가 녹색인데 화면이 흰 화면으로 죽는다.
새 코드를 쓸 때 옵셔널 체이닝(`?.`)과 기본값(`??`)을 강제당하는 쪽을 택했다.

## npm 스크립트

| 명령 | 하는 일 |
|---|---|
| `npm run dev` | 개발 서버 (http://localhost:5173, `/api` → `:8080` 프록시) |
| `npm run build` | 타입 검사 후 운영 빌드 (`dist/`) |
| `npm test` | Vitest 1회 실행 (`vitest run`) |
| `npm run typecheck` | 타입 검사만. 프로젝트 참조 구조라 `tsc -b` 를 쓴다 (`tsc --noEmit` 은 루트 설정에 파일이 없어 아무것도 검사하지 않는다) |
| `npm run lint` | oxlint |
