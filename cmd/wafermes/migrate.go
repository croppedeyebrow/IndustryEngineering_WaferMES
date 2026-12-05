// 파일: cmd/wafermes/migrate.go
// 목적: `wafermes migrate up|down|version` 으로 embed 된 스키마를 적용·되돌리기·확인한다.
// 기능:
//   - migrateCmd: 하위 명령 분기 (up·down·version)
// 연관:
//   - cmd/wafermes/main.go — migrate 하위 명령이 이 함수를 부른다
//   - cmd/wafermes/serve.go — 같은 설정(WAFERMES_DB_URL)을 쓴다
//   - db/migrations.go — Up·Down·Version 구현
//   - db/migrations/0001_platform.up.sql — 적용되는 스키마
//   - internal/config/config.go — DB 주소
//   - Taskfile.yml — 확인 명령에서 이 하위 명령을 쓴다
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package main

import (
	"fmt"

	dbmigrations "github.com/croppedeyebrow/IndustryEngineering_WaferMES/db"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/config"
)

// migrateUsage 는 migrate 하위 명령 사용법이다.
const migrateUsage = `사용법: wafermes migrate <up|down|version>

  up       아직 적용되지 않은 마이그레이션을 모두 적용한다
  down     적용된 마이그레이션을 모두 되돌린다 (개발용 — 데이터가 사라진다)
  version  현재 적용된 번호와 dirty 여부를 보여준다`

// migrateCmd 는 migrate 하위 명령을 실행한다.
// 호출: cmd/wafermes/main.go 의 run. 대상 DB 는 WAFERMES_DB_URL 이다.
// 오류: 모르는 하위 명령, 설정 오류, 마이그레이션 실패.
func migrateCmd(args []string) error {
	if len(args) == 0 {
		fmt.Println(migrateUsage)
		return nil
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	switch args[0] {
	case "up":
		if err := dbmigrations.Up(cfg.DBURL); err != nil {
			return fmt.Errorf("migrate up: %w", err)
		}
		fmt.Println("migrate up 완료")
		return nil

	case "down":
		if err := dbmigrations.Down(cfg.DBURL); err != nil {
			return fmt.Errorf("migrate down: %w", err)
		}
		fmt.Println("migrate down 완료")
		return nil

	case "version":
		version, dirty, err := dbmigrations.Version(cfg.DBURL)
		if err != nil {
			return fmt.Errorf("migrate version: %w", err)
		}
		fmt.Printf("version=%d dirty=%t\n", version, dirty)
		return nil

	default:
		fmt.Println(migrateUsage)
		return fmt.Errorf("모르는 migrate 하위 명령: %q", args[0])
	}
}
