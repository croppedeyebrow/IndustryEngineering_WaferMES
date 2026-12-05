// 파일: internal/platform/db/db.go
// 목적: 애플리케이션 전체가 공유하는 PostgreSQL 연결 풀을 한 곳에서 만든다.
// 기능:
//   - Open: 연결 문자열로 pgxpool 생성 (연결 확인은 하지 않는다)
//   - Ping: 왕복 한 번으로 살아 있는지 확인
// 연관:
//   - internal/platform/db/doc.go — 패키지 문서 주석
//   - internal/platform/db/tx.go — 이 풀로 트랜잭션을 연다
//   - internal/platform/db/errors.go — Ping 오류 매핑
//   - cmd/wafermes/serve.go — 서버 시작 때 Open 을 부른다
//   - internal/app/system_handlers.go — 상태 API 가 Ping 으로 db 상태를 본다
//   - db/queries/platform.sql — Ping 질의 원본 (손으로 쓴 SQL)
//   - internal/platform/db/gen/platform.sql.go — sqlc 생성물 (task gen)
//   - internal/config/config.go — WAFERMES_DB_URL 을 넘겨준다
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	dbgen "github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/db/gen"
)

// 폐쇄망 단일 바이너리 배포를 전제로 한 보수적인 풀 크기.
// 동시 요청이 늘면 설정으로 빼기 전에 잠금 경합을 먼저 본다.
const (
	maxConns          = 10
	minConns          = 2
	maxConnLifetime   = time.Hour
	maxConnIdleTime   = 10 * time.Minute
	healthCheckPeriod = 30 * time.Second
)

// Open 은 연결 문자열로 연결 풀을 만든다.
// 호출: cmd/wafermes/serve.go, internal/platform/testkit.
// 여기서는 실제 연결을 시도하지 않는다 — DB 가 아직 안 떠 있어도 서버는 떠서
// 상태 API 가 db:"down" 을 보고할 수 있어야 하기 때문이다. 확인이 필요하면 Ping 을 쓴다.
// 오류: 연결 문자열 형식이 잘못된 경우.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("DB 연결 문자열이 잘못됐다: %w", err)
	}

	cfg.MaxConns = maxConns
	cfg.MinConns = minConns
	cfg.MaxConnLifetime = maxConnLifetime
	cfg.MaxConnIdleTime = maxConnIdleTime
	cfg.HealthCheckPeriod = healthCheckPeriod

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("DB 연결 풀을 만들 수 없다: %w", err)
	}
	return pool, nil
}

// Ping 은 왕복 한 번으로 DB 가 질의에 답하는지 본다.
// 호출: 상태 API, 서버 시작 시 1회 확인.
// 연결만 보는 pool.Ping 대신 sqlc 로 생성한 Ping 질의를 쓴다 — 연결은 살아 있는데
// 질의가 안 되는 상태(예: 권한·디스크)를 상태 표시줄이 '정상'으로 보여주지 않게 하기 위해서다.
// 오류는 MapError 를 거쳐 돌려준다.
func Ping(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := dbgen.New(pool).Ping(ctx)
	return MapError(err)
}
