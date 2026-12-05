// 파일: internal/platform/testkit/db.go
// 목적: 시험마다 깨끗한 PostgreSQL 데이터베이스를 빠르게 주어, 시험이 서로 간섭하지 않게 한다.
// 기능:
//   - NewDB: 마이그레이션이 적용된 새 데이터베이스의 연결 풀 (템플릿 복제)
//   - NewEmptyDB: 아무것도 없는 새 데이터베이스의 주소 (마이그레이션 자체를 시험할 때)
//   - Shutdown: 띄운 컨테이너 종료 (testkit.Main 이 부른다)
// 연관:
//   - internal/platform/testkit/doc.go — 패키지 문서 주석
//   - internal/platform/testkit/main.go — TestMain 에서 Shutdown 을 부르는 헬퍼
//   - internal/platform/testkit/invariants.go — 시험 끝에 함께 부르는 검사
//   - db/migrations.go — 템플릿 데이터베이스에 적용하는 마이그레이션
//   - db/migrations_test.go — NewEmptyDB 를 쓰는 up → down → up 시험
//   - internal/platform/db/tx_test.go — NewDB 를 쓰는 트랜잭션 시험
//   - internal/app/system_handlers_test.go — NewDB 를 쓰는 상태 API 시험
//   - deploy/compose.dev.yml — 같은 PostgreSQL 16 이미지 (개발 DB)
//   - docs/ai-tasks/00-공통규칙.md — 4장 시험 규칙 (시험마다 새 데이터베이스)
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package testkit

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	dbmigrations "github.com/croppedeyebrow/IndustryEngineering_WaferMES/db"
)

// EnvRyukDisabled 는 testcontainers 의 정리 컨테이너(Ryuk)를 끄는 환경변수다.
// Ryuk 은 리눅스 컨테이너라서 Docker 소켓을 마운트받아야 하는데, 윈도우의 named pipe
// (npipe:////./pipe/docker_engine)는 리눅스 컨테이너에 마운트할 수 없어 Ryuk 이 바로 죽고
// 컨테이너 생성 자체가 실패한다. 그래서 소켓 파일이 없는 OS 에서는 Ryuk 을 끄고,
// 대신 Shutdown 으로 직접 정리한다 (TestMain 에서 Main 을 쓰면 자동으로 불린다).
const EnvRyukDisabled = "TESTCONTAINERS_RYUK_DISABLED"

// dockerSocketPath 는 Ryuk 이 필요로 하는 유닉스 소켓 경로다. 리눅스 CI 에는 있고 윈도우에는 없다.
const dockerSocketPath = "/var/run/docker.sock"

// EnvTestDBURL 이 설정되어 있으면 컨테이너를 띄우지 않고 그 서버를 쓴다.
// 로컬에서 `task db-up` 으로 띄운 DB 를 재사용해 시험을 빠르게 돌릴 때 쓴다.
const EnvTestDBURL = "WAFERMES_TEST_DB_URL"

const (
	postgresImage = "postgres:16"
	templateDB    = "wafermes_template"
	adminDB       = "postgres"
)

var (
	serverOnce      sync.Once
	serverURL       string
	serverErr       error
	serverContainer *postgres.PostgresContainer

	templateOnce sync.Once
	templateErr  error

	dbCounter atomic.Int64
)

// disableRyukWithoutUnixSocket 은 유닉스 소켓이 없는 OS(윈도우)에서 Ryuk 을 끈다.
// 이미 사람이 설정해 둔 값은 건드리지 않는다. Docker 호스트 탐색에는 손대지 않는다 —
// 소켓 경로를 override 하면 testcontainers 가 호스트를 unix 소켓으로 오판해
// "rootless Docker is not supported on Windows" 로 떨어진다.
func disableRyukWithoutUnixSocket() error {
	if envOrEmpty(EnvRyukDisabled) != "" {
		return nil
	}
	if _, err := os.Stat(dockerSocketPath); err == nil {
		return nil // 리눅스 — Ryuk 이 정상 동작한다 (Shutdown 과 함께 이중 안전망)
	}
	if err := os.Setenv(EnvRyukDisabled, "true"); err != nil {
		return fmt.Errorf("%s 를 설정할 수 없다: %w", EnvRyukDisabled, err)
	}
	return nil
}

// Shutdown 은 이 패키지가 띄운 PostgreSQL 컨테이너를 종료한다.
// 호출: testkit.Main (TestMain 경유). Ryuk 을 끈 환경에서 컨테이너가 남지 않게 하는 유일한 장치다.
// 컨테이너를 띄우지 않았거나 WAFERMES_TEST_DB_URL 로 외부 서버를 썼으면 아무것도 하지 않는다.
func Shutdown() {
	if serverContainer == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	_ = serverContainer.Terminate(ctx)
	serverContainer = nil
}

// NewDB 는 마이그레이션이 적용된 새 데이터베이스를 만들고 그 연결 풀을 돌려준다.
// 호출: 통합 시험. 패키지당 컨테이너 하나를 공유하고, 시험마다 템플릿을 복제하므로
// 마이그레이션을 매번 다시 돌리지 않는다. 시험이 끝나면 풀을 닫고 데이터베이스를 지운다.
func NewDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	admin := adminConnectionString(t)
	ensureTemplate(t, admin)

	name := uniqueDBName("test")
	execOnAdmin(t, admin, fmt.Sprintf(`CREATE DATABASE %q TEMPLATE %q`, name, templateDB))
	t.Cleanup(func() { dropDatabase(admin, name) })

	pool, err := pgxpool.New(context.Background(), withDatabase(t, admin, name))
	if err != nil {
		t.Fatalf("시험 DB 연결 풀을 만들 수 없다: %v", err)
	}
	t.Cleanup(pool.Close)

	return pool
}

// NewEmptyDB 는 아무 스키마도 없는 새 데이터베이스를 만들고 그 주소를 돌려준다.
// 호출: 마이그레이션 자체를 시험하는 db/migrations_test.go.
func NewEmptyDB(t *testing.T) string {
	t.Helper()

	admin := adminConnectionString(t)
	name := uniqueDBName("empty")
	execOnAdmin(t, admin, fmt.Sprintf(`CREATE DATABASE %q`, name))
	t.Cleanup(func() { dropDatabase(admin, name) })

	return withDatabase(t, admin, name)
}

// adminConnectionString 은 데이터베이스를 만들고 지울 수 있는 연결 주소를 돌려준다.
// 컨테이너는 패키지에서 한 번만 띄운다. 컨테이너 정리는 testcontainers 의 reaper 가 맡는다.
func adminConnectionString(t *testing.T) string {
	t.Helper()

	serverOnce.Do(func() {
		if fromEnv := envOrEmpty(EnvTestDBURL); fromEnv != "" {
			serverURL = fromEnv
			return
		}

		if err := disableRyukWithoutUnixSocket(); err != nil {
			serverErr = err
			return
		}

		ctx := context.Background()
		container, err := postgres.Run(ctx, postgresImage,
			postgres.WithDatabase(adminDB),
			postgres.WithUsername("wafermes"),
			postgres.WithPassword("wafermes"),
			postgres.BasicWaitStrategies(),
		)
		if err != nil {
			serverErr = fmt.Errorf("PostgreSQL 컨테이너를 띄울 수 없다 (Docker 가 떠 있는지 확인): %w", err)
			return
		}
		serverContainer = container
		serverURL, serverErr = container.ConnectionString(ctx, "sslmode=disable")
	})

	if serverErr != nil {
		t.Fatalf("%v", serverErr)
	}
	return withDatabase(t, serverURL, adminDB)
}

// ensureTemplate 은 마이그레이션이 적용된 템플릿 데이터베이스를 한 번만 만든다.
func ensureTemplate(t *testing.T, admin string) {
	t.Helper()

	templateOnce.Do(func() {
		if _, err := execOnAdminErr(admin, fmt.Sprintf(`CREATE DATABASE %q`, templateDB)); err != nil {
			templateErr = fmt.Errorf("템플릿 데이터베이스를 만들 수 없다: %w", err)
			return
		}
		if err := dbmigrations.Up(withDatabaseURL(admin, templateDB)); err != nil {
			templateErr = fmt.Errorf("템플릿에 마이그레이션을 적용할 수 없다: %w", err)
		}
	})

	if templateErr != nil {
		t.Fatalf("%v", templateErr)
	}
}

// uniqueDBName 은 같은 서버에서 겹치지 않는 데이터베이스 이름을 만든다.
func uniqueDBName(prefix string) string {
	return fmt.Sprintf("wafermes_%s_%d_%d", prefix, time.Now().UnixNano()%1_000_000, dbCounter.Add(1))
}

// withDatabase 는 연결 주소의 데이터베이스 이름만 바꿔 돌려준다.
func withDatabase(t *testing.T, base, name string) string {
	t.Helper()

	changed, err := url.Parse(base)
	if err != nil {
		t.Fatalf("DB 주소를 해석할 수 없다: %v", err)
	}
	changed.Path = "/" + name
	return changed.String()
}

// withDatabaseURL 은 withDatabase 와 같지만 *testing.T 없이 쓴다 (sync.Once 안).
func withDatabaseURL(base, name string) string {
	changed, err := url.Parse(base)
	if err != nil {
		return base
	}
	changed.Path = "/" + name
	return changed.String()
}

// execOnAdmin 은 관리 데이터베이스에 문장 하나를 돌린다 (CREATE DATABASE 등).
func execOnAdmin(t *testing.T, admin, statement string) {
	t.Helper()
	if _, err := execOnAdminErr(admin, statement); err != nil {
		t.Fatalf("관리 명령 실패 (%s): %v", statement, err)
	}
}

// execOnAdminErr 은 execOnAdmin 과 같지만 오류를 돌려준다.
// CREATE DATABASE 는 트랜잭션 안에서 돌 수 없어 단일 연결로 바로 실행한다.
func execOnAdminErr(admin, statement string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, admin)
	if err != nil {
		return "", err
	}
	defer func() { _ = conn.Close(ctx) }()

	_, err = conn.Exec(ctx, statement)
	return statement, err
}

// dropDatabase 는 시험이 끝난 데이터베이스를 지운다. 실패해도 시험을 깨뜨리지 않는다.
func dropDatabase(admin, name string) {
	_, _ = execOnAdminErr(admin, fmt.Sprintf(`DROP DATABASE IF EXISTS %q WITH (FORCE)`, name))
}
