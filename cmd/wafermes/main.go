// 파일: cmd/wafermes/main.go
// 목적: WaferMES 백엔드의 하나뿐인 실행 진입점. 하위 명령을 받아 해당 기능으로 넘긴다.
// 기능:
//   - main: 종료 코드 처리
//   - run: 하위 명령 분기 (serve·migrate·seed·verify·help)
//   - usage: 하위 명령 사용법 문자열
// 연관:
//   - cmd/wafermes/doc.go — 패키지 문서 주석
//   - Taskfile.yml — task run 이 `go run ./cmd/wafermes serve` 로 호출, task build 가 빌드
//   - .env.example — serve 가 읽을 환경변수 목록
//   - cmd/wafermes/serve.go — serve 하위 명령 구현
//   - cmd/wafermes/migrate.go — migrate 하위 명령 구현
//   - cmd/wafermes/user.go — user 하위 명령 구현 (개발용 사용자·서비스 토큰)
//   - cmd/wafermes/seed.go — seed 하위 명령 구현
//   - internal/config/config.go — 환경변수 읽기·검증
//   - internal/app/app.go — serve 가 띄울 HTTP 핸들러
//   - db/migrations/0001_platform.up.sql — migrate 가 적용할 스키마
//   - db/migrations/0002_auth.up.sql — user 명령이 쓰는 표
//   - internal/seed/apply.go — seed 가 넣을 시연 데이터
//   - db/migrations/0003_masterdata.up.sql — seed 가 쓰는 기준정보 표
//   - (예정 W08-03) internal/verify/verify.go — verify 가 검사할 불변식
//   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
//   - 요구사항: 없음 (기반 코드)

package main

import (
	"errors"
	"fmt"
	"os"
)

// usage 는 `wafermes help` 와 잘못된 하위 명령에서 보여 줄 사용법이다.
// 하위 명령을 늘릴 때마다 이 문자열과 run 의 분기를 함께 고친다.
const usage = `wafermes — 웨이퍼 공정 MES 백엔드

사용법:
  wafermes <하위 명령>

하위 명령:
  serve     HTTP 서버를 띄운다
  migrate   DB 마이그레이션을 적용한다     (up|down|version)
  user      개발용 사용자·서비스 토큰을 넣는다 (add|token)
  seed      시연용 기준정보를 넣는다       (seed/master.yaml)
  verify    데이터 불변식을 검사한다       (W08-03에서 구현)
  help      이 도움말을 보여 준다

환경변수는 .env.example 를 참고한다.`

// errNotImplemented 는 아직 구현하지 않은 하위 명령을 가리킨다.
// 뒤 작업(W01-02 등)에서 해당 분기를 실제 호출로 바꾼다.
var errNotImplemented = errors.New("아직 구현되지 않았다")

// main 은 run 의 오류를 표준 오류로 찍고 종료 코드를 정한다.
func main() {
	if err := run(os.Args[1:]); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "wafermes: %v\n", err)
		os.Exit(1)
	}
}

// run 은 명령줄 인자를 받아 하위 명령으로 분기한다.
// 호출: main. 인자가 없거나 help 면 사용법을 표준 출력에 찍고 nil 을 돌려준다.
// 오류: 모르는 하위 명령, 그리고 아직 구현하지 않은 하위 명령(errNotImplemented).
func run(args []string) error {
	if len(args) == 0 {
		fmt.Println(usage)
		return nil
	}

	switch args[0] {
	case "help", "-h", "--help":
		fmt.Println(usage)
		return nil
	case "serve":
		return serve()
	case "migrate":
		return migrateCmd(args[1:])
	case "user":
		return userCmd(args[1:])
	case "seed":
		return seedCmd(args[1:])
	case "verify":
		return fmt.Errorf("verify: %w (W08-03)", errNotImplemented)
	default:
		_, _ = fmt.Fprintln(os.Stderr, usage)
		return fmt.Errorf("모르는 하위 명령: %q", args[0])
	}
}
