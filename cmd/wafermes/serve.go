// 파일: cmd/wafermes/serve.go
// 목적: `wafermes serve` 가 설정을 읽고 DB·SSE 허브·HTTP 서버를 띄우고, 종료 신호에 정리하게 한다.
// 기능:
//   - serve: 설정 읽기 → 로거 → 연결 풀 → SSE 허브 → HTTP 서버 → 신호 대기 → 정리
//   - newLogger: WAFERMES_LOG_LEVEL 에 맞는 slog JSON 로거
// 연관:
//   - cmd/wafermes/main.go — serve 하위 명령이 이 함수를 부른다
//   - cmd/wafermes/migrate.go — 같은 설정을 쓰는 다른 하위 명령
//   - internal/config/config.go — 설정 읽기
//   - internal/platform/db/db.go — 연결 풀
//   - internal/platform/clock/clock.go — 실제 시계
//   - internal/platform/sse/hub.go — 하트비트 15초
//   - internal/app/app.go — HTTP 핸들러 조립
//   - .env.example — 환경변수 목록
//   - Taskfile.yml — task run·task dev 이 이 명령을 쓴다
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/app"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/config"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/clock"
	platformdb "github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/db"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/sse"
)

const (
	// heartbeatInterval 은 SSE 하트비트 주기다 (01-아키텍처 4장: 15초).
	heartbeatInterval = 15 * time.Second
	// readHeaderTimeout 은 요청 헤더를 기다리는 한도다. 본문·쓰기 한도는 두지 않는다 — SSE 가 끊기면 안 된다.
	readHeaderTimeout = 10 * time.Second
	// shutdownTimeout 은 종료 신호 뒤 열린 연결을 기다리는 한도다.
	// SSE 는 스스로 끝나지 않으므로 이 시간이 지나면 강제로 닫는다.
	shutdownTimeout = 5 * time.Second
)

// serve 는 HTTP 서버를 띄우고 종료 신호를 받을 때까지 돈다.
// 호출: cmd/wafermes/main.go 의 run. Ctrl+C·SIGTERM 에 정상 종료한다.
// DB 가 아직 안 떠 있어도 서버는 뜬다 — 상태 API 가 db:"down" 을 보고해야 화면이 원인을 보여줄 수 있다.
func serve() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := newLogger(cfg.LogLevel)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := platformdb.Open(ctx, cfg.DBURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if pingErr := platformdb.Ping(ctx, pool); pingErr != nil {
		logger.Warn("DB 에 연결할 수 없다. 서버는 뜨지만 상태 표시줄이 빨강으로 보인다",
			"error", pingErr, "db_url_host", hostOf(cfg.DBURL))
	}

	hub := sse.NewHub(clock.Real{}, heartbeatInterval)
	go hub.Run(ctx)

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           app.New(cfg, pool, clock.Real{}, hub, logger).Handler(),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("서버 시작", "addr", cfg.Addr, "version", cfg.Version)
		serveErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("서버를 띄울 수 없다: %w", err)
	case <-ctx.Done():
		logger.Info("종료 신호를 받았다. 연결을 정리한다")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		// SSE 연결은 스스로 끝나지 않으므로 여기서 걸리는 것이 정상이다.
		logger.Info("남은 연결을 강제로 닫는다", "reason", err)
		return server.Close()
	}
	return nil
}

// newLogger 는 설정된 수준의 JSON 로거를 만든다. 모르는 수준이면 info 로 둔다.
func newLogger(level string) *slog.Logger {
	var parsed slog.Level
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		parsed = slog.LevelDebug
	case "warn", "warning":
		parsed = slog.LevelWarn
	case "error":
		parsed = slog.LevelError
	default:
		parsed = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: parsed}))
}

// hostOf 는 연결 문자열에서 host 부분만 꺼낸다 (로그에 비밀번호를 남기지 않기 위해서다).
func hostOf(dbURL string) string {
	if at := strings.LastIndex(dbURL, "@"); at >= 0 {
		return dbURL[at+1:]
	}
	return dbURL
}
