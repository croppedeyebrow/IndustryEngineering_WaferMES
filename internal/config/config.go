// 파일: internal/config/config.go
// 목적: 환경변수와 선택적 .env 에서 서버 설정을 읽어, 기본값만으로도 뜨게 한다.
// 기능:
//   - Config: DB 주소·수신 주소·로그 수준·쿠키 보안·버전
//   - Default* 상수: .env.example 과 같은 기본값
//   - Load: 현재 작업 디렉터리 기준으로 읽는다
//   - LoadFrom: 주어진 디렉터리의 .env 를 보고 읽는다 (시험용)
// 연관:
//   - internal/config/doc.go — 패키지 문서 주석
//   - internal/config/config_test.go — 기본값·.env·환경변수 우선순위 시험
//   - .env.example — 같은 기본값 (바꿀 때 둘 다 고친다)
//   - cmd/wafermes/serve.go — Load 를 부르는 쪽
//   - internal/platform/db/db.go — DBURL 로 연결 풀을 만든다
//   - internal/app/app.go — Addr·Version 을 쓴다
//   - deploy/compose.dev.yml — 기본 DBURL 이 가리키는 개발 DB (포트 55432)
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// 기본값은 .env.example 과 같아야 한다. 하나를 바꾸면 둘 다 바꾼다.
const (
	// DefaultDBURL 은 개발 DB(deploy/compose.dev.yml, 포트 55432) 주소다.
	DefaultDBURL = "postgres://wafermes:wafermes@localhost:55432/wafermes?sslmode=disable"
	// DefaultAddr 은 HTTP 수신 주소다.
	DefaultAddr = ":8080"
	// DefaultLogLevel 은 로그 수준이다 (debug·info·warn·error).
	DefaultLogLevel = "info"
	// DefaultVersion 은 빌드 정보가 없을 때의 버전 표시다.
	DefaultVersion = "dev"
)

// Config 는 서버가 뜨는 데 필요한 설정 전부다.
// 비밀은 담지 않는다 — 비밀번호 해시·세션 토큰은 DB 에 있다.
type Config struct {
	DBURL        string
	Addr         string
	LogLevel     string
	CookieSecure bool
	Version      string
}

// Load 는 현재 작업 디렉터리의 .env 를 보고 설정을 읽는다.
// 호출: cmd/wafermes/serve.go. 오류: 불린 값이 해석되지 않는 경우.
func Load() (Config, error) {
	dir, err := os.Getwd()
	if err != nil {
		return Config{}, fmt.Errorf("작업 디렉터리를 알 수 없다: %w", err)
	}
	return LoadFrom(dir)
}

// LoadFrom 은 dir 의 .env 를 보고 설정을 읽는다.
// 우선순위는 환경변수 → .env → 기본값이다. .env 가 없으면 조용히 넘어간다 (CI 조건).
// 오류: WAFERMES_COOKIE_SECURE 가 불린으로 읽히지 않는 경우.
func LoadFrom(dir string) (Config, error) {
	fromFile, err := readDotEnv(filepath.Join(dir, ".env"))
	if err != nil {
		return Config{}, err
	}

	lookup := func(key, fallback string) string {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
		if value, ok := fromFile[key]; ok && value != "" {
			return value
		}
		return fallback
	}

	cfg := Config{
		DBURL:    lookup("WAFERMES_DB_URL", DefaultDBURL),
		Addr:     lookup("WAFERMES_ADDR", DefaultAddr),
		LogLevel: lookup("WAFERMES_LOG_LEVEL", DefaultLogLevel),
		Version:  DefaultVersion,
	}

	secure := lookup("WAFERMES_COOKIE_SECURE", "false")
	cfg.CookieSecure, err = strconv.ParseBool(secure)
	if err != nil {
		return Config{}, fmt.Errorf("WAFERMES_COOKIE_SECURE 는 true 나 false 여야 한다 (받은 값: %q)", secure)
	}

	return cfg, nil
}

// readDotEnv 는 KEY=VALUE 줄을 읽는다. 파일이 없으면 빈 지도를 돌려준다.
// 주석(#)과 빈 줄은 건너뛰고, 값을 감싼 따옴표는 벗긴다. 외부 라이브러리를 쓰지 않는다.
func readDotEnv(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf(".env 를 읽을 수 없다: %w", err)
	}
	defer func() { _ = file.Close() }()

	values := map[string]string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if key != "" {
			values[key] = value
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf(".env 를 읽는 중 오류: %w", err)
	}
	return values, nil
}
