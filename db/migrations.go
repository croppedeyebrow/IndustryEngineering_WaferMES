// 파일: db/migrations.go
// 목적: 마이그레이션 SQL 을 실행 파일에 넣고(embed) 어디서나 같은 스키마를 적용하게 한다.
// 기능:
//   - FS: db/migrations/*.sql embed 파일 시스템
//   - Up, Down, Version: golang-migrate 로 적용·되돌리기·현재 버전
// 연관:
//   - db/doc.go — 패키지 문서 주석
//   - db/migrations/0001_platform.up.sql — 적용되는 스키마
//   - db/migrations/0001_platform.down.sql — 되돌리기
//   - cmd/wafermes/migrate.go — `wafermes migrate up|down|version` 이 호출
//   - internal/platform/testkit/db.go — 시험용 템플릿 DB 에 적용
//   - db/migrations_test.go — up → down → up 시험
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package db

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	pgxmigrate "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	// pgx 의 database/sql 드라이버를 등록한다 (golang-migrate 가 *sql.DB 를 받는다).
	_ "github.com/jackc/pgx/v5/stdlib"
)

// FS 는 db/migrations 아래 SQL 전부를 담은 embed 파일 시스템이다.
// 실행 파일 하나로 배포하기 위해 파일을 따로 들고 다니지 않는다.
//
//go:embed migrations/*.sql
var FS embed.FS

// Up 은 아직 적용되지 않은 마이그레이션을 모두 적용한다.
// 호출: cmd/wafermes/migrate.go, internal/platform/testkit. 적용할 것이 없으면 nil 을 돌려준다.
func Up(dbURL string) error {
	return withMigrate(dbURL, func(m *migrate.Migrate) error { return m.Up() })
}

// Down 은 적용된 마이그레이션을 모두 되돌린다.
// 호출: cmd/wafermes/migrate.go, 그리고 up → down → up 시험. 되돌릴 것이 없으면 nil 이다.
func Down(dbURL string) error {
	return withMigrate(dbURL, func(m *migrate.Migrate) error { return m.Down() })
}

// Version 은 현재 적용된 마이그레이션 번호와 dirty 여부를 돌려준다.
// 아직 아무것도 적용되지 않았으면 (0, false, nil) 이다.
func Version(dbURL string) (version uint, dirty bool, err error) {
	err = withMigrate(dbURL, func(m *migrate.Migrate) error {
		v, d, vErr := m.Version()
		if errors.Is(vErr, migrate.ErrNilVersion) {
			version, dirty = 0, false
			return nil
		}
		version, dirty = v, d
		return vErr
	})
	return version, dirty, err
}

// withMigrate 는 마이그레이션 핸들을 열어 fn 에 넘기고, 끝나면 닫는다.
// migrate.ErrNoChange 는 "할 일이 없었다"는 뜻이므로 오류로 보지 않는다.
func withMigrate(dbURL string, fn func(*migrate.Migrate) error) error {
	source, err := iofs.New(FS, "migrations")
	if err != nil {
		return fmt.Errorf("마이그레이션 파일을 읽을 수 없다: %w", err)
	}

	sqlDB, err := sql.Open("pgx/v5", dbURL)
	if err != nil {
		return fmt.Errorf("DB 연결을 열 수 없다: %w", err)
	}

	driver, err := pgxmigrate.WithInstance(sqlDB, &pgxmigrate.Config{})
	if err != nil {
		_ = sqlDB.Close()
		return fmt.Errorf("마이그레이션 드라이버를 만들 수 없다: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", source, "pgx5", driver)
	if err != nil {
		_ = sqlDB.Close()
		return fmt.Errorf("마이그레이션을 준비할 수 없다: %w", err)
	}

	runErr := fn(m)
	if errors.Is(runErr, migrate.ErrNoChange) {
		runErr = nil
	}

	sourceErr, dbErr := m.Close()
	return errors.Join(runErr, sourceErr, dbErr)
}
