// 파일: internal/config/config_test.go
// 목적: 설정이 기본값 → .env → 환경변수 순으로 채워지고, .env 가 없어도(CI) 동작하는지 확인한다.
// 기능:
//   - TestLoad_UsesDefaultsWithoutDotEnv: .env 없이 기본값
//   - TestLoad_DotEnvFillsMissingOnly: .env 는 환경변수가 없는 항목만 채운다
//   - TestLoad_EnvWins: 환경변수가 .env 를 이긴다
//   - TestLoad_RejectsBadBool: 잘못된 불린 값은 오류
// 연관:
//   - internal/config/config.go — 검사 대상 (Config, Load, LoadFrom)
//   - .env.example — 같은 기본값을 사람이 보는 문서
//   - cmd/wafermes/serve.go — Load 를 부르는 쪽
//   - .github/workflows/ci.yml — .env 가 없는 환경 (이 시험이 그 조건을 고정한다)
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/config"
)

// clearEnv 는 이 시험 동안 WAFERMES_* 환경변수를 비운다.
func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"WAFERMES_DB_URL", "WAFERMES_ADDR", "WAFERMES_LOG_LEVEL", "WAFERMES_COOKIE_SECURE",
	} {
		t.Setenv(key, "")
		require.NoError(t, os.Unsetenv(key))
	}
}

// TestLoad_UsesDefaultsWithoutDotEnv 는 .env 가 없을 때 기본값으로 뜨는지 본다 (CI 조건).
func TestLoad_UsesDefaultsWithoutDotEnv(t *testing.T) {
	clearEnv(t)

	cfg, err := config.LoadFrom(t.TempDir())
	require.NoError(t, err)
	require.Equal(t, config.DefaultDBURL, cfg.DBURL)
	require.Equal(t, ":8080", cfg.Addr)
	require.Equal(t, "info", cfg.LogLevel)
	require.False(t, cfg.CookieSecure)
}

// TestLoad_DotEnvFillsMissingOnly 는 .env 가 비어 있는 항목만 채우는지 본다.
func TestLoad_DotEnvFillsMissingOnly(t *testing.T) {
	clearEnv(t)
	dir := t.TempDir()
	writeDotEnv(t, dir, `
# 주석은 무시한다
WAFERMES_ADDR=:9999
WAFERMES_LOG_LEVEL=debug

WAFERMES_COOKIE_SECURE=true
`)

	cfg, err := config.LoadFrom(dir)
	require.NoError(t, err)
	require.Equal(t, ":9999", cfg.Addr)
	require.Equal(t, "debug", cfg.LogLevel)
	require.True(t, cfg.CookieSecure)
	require.Equal(t, config.DefaultDBURL, cfg.DBURL, ".env 에 없으면 기본값")
}

// TestLoad_EnvWins 는 이미 있는 환경변수를 .env 가 덮지 않는지 본다.
func TestLoad_EnvWins(t *testing.T) {
	clearEnv(t)
	dir := t.TempDir()
	writeDotEnv(t, dir, "WAFERMES_ADDR=:1111\n")
	t.Setenv("WAFERMES_ADDR", ":2222")

	cfg, err := config.LoadFrom(dir)
	require.NoError(t, err)
	require.Equal(t, ":2222", cfg.Addr, "환경변수가 .env 를 이긴다")
}

// TestLoad_RejectsBadBool 은 불린 설정이 잘못된 값이면 멈추는지 본다.
func TestLoad_RejectsBadBool(t *testing.T) {
	clearEnv(t)
	t.Setenv("WAFERMES_COOKIE_SECURE", "아마도")

	_, err := config.LoadFrom(t.TempDir())
	require.Error(t, err)
}

func writeDotEnv(t *testing.T, dir, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte(content), 0o600))
}
