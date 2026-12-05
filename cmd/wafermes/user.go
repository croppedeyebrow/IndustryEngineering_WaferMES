// 파일: cmd/wafermes/user.go
// 목적: 개발·시연용 사용자와 서비스 토큰을 명령줄에서 넣는다 (사용자 관리 화면은 MVP 범위가 아니다).
// 기능:
//   - userCmd: 하위 명령 분기 (add·token)
//   - userAdd: 사용자 등록·갱신 (비밀번호는 argon2id 해시로만 저장)
//   - serviceTokenAdd: 서비스 토큰 등록 (평문 토큰을 한 번만 출력)
// 연관:
//   - cmd/wafermes/main.go — user 하위 명령이 이 함수를 부른다
//   - cmd/wafermes/migrate.go — 같은 설정(WAFERMES_DB_URL)을 쓴다
//   - internal/platform/auth/password.go — Hash
//   - internal/platform/auth/session.go — NewSessionToken (서비스 토큰 생성)
//   - internal/platform/auth/actor.go — IsValidRole·AllRoles
//   - internal/platform/db/db.go — 연결 풀
//   - internal/platform/db/gen/auth.sql.go — UpsertUser·UpsertServiceToken
//   - db/queries/auth.sql — 쿼리 원본
//   - db/migrations/0002_auth.up.sql — users·service_token 표
//   - docs/ai-tasks/w01/W01-03-login.md — 확인 명령에서 이 하위 명령을 쓴다
//   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
//   - 요구사항: FR-SEC-02

package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/config"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/auth"
	platformdb "github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/db"
	dbgen "github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/db/gen"
)

// userUsage 는 user 하위 명령 사용법이다.
const userUsage = `사용법: wafermes user <하위 명령>

  add <아이디> <표시이름> <비밀번호> <역할[,역할…]>
        사용자를 넣거나 덮어쓴다. 비밀번호는 argon2id 해시로만 저장된다.
        예: wafermes user add op01 작업자1 devpass OPERATOR

  token <토큰이름> <역할[,역할…]>
        서비스 토큰을 만들어 평문을 한 번 출력한다 (/internal/v1/ 전용).
        예: wafermes user token sim01 EQUIPMENT_SERVICE

역할: OPERATOR PRODUCTION_MANAGER QUALITY_APPROVER MASTERDATA_ADMIN AUDITOR EQUIPMENT_SERVICE OPS`

// userCmd 는 user 하위 명령을 실행한다.
// 호출: cmd/wafermes/main.go 의 run. 대상 DB 는 WAFERMES_DB_URL 이다.
// 오류: 인자 부족, 모르는 역할 이름, 설정·DB 오류.
func userCmd(args []string) error {
	if len(args) == 0 {
		fmt.Println(userUsage)
		return nil
	}

	switch args[0] {
	case "add":
		return userAdd(args[1:])
	case "token":
		return serviceTokenAdd(args[1:])
	default:
		fmt.Println(userUsage)
		return fmt.Errorf("모르는 user 하위 명령: %q", args[0])
	}
}

// userAdd 는 사용자를 넣거나 덮어쓴다.
// 비밀번호를 명령줄 인자로 받는 이유는 개발·시연용 한 줄 명령이기 때문이다 —
// 셸 기록에 남으므로 운영 비밀번호를 여기에 넣지 않는다.
func userAdd(args []string) error {
	if len(args) != 4 {
		fmt.Println(userUsage)
		return fmt.Errorf("user add 는 인자 4개가 필요하다 (받은 수: %d)", len(args))
	}
	userID, displayName, password, roleList := args[0], args[1], args[2], args[3]

	roles, err := parseRoles(roleList)
	if err != nil {
		return err
	}

	hash, err := auth.Hash(password)
	if err != nil {
		return fmt.Errorf("비밀번호를 해시할 수 없다: %w", err)
	}

	ctx := context.Background()
	pool, err := openPool(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := dbgen.New(pool).UpsertUser(ctx, dbgen.UpsertUserParams{
		ID:           userID,
		DisplayName:  displayName,
		PasswordHash: hash,
		Roles:        roles,
	}); err != nil {
		return fmt.Errorf("사용자 %s 를 넣을 수 없다: %w", userID, platformdb.MapError(err))
	}

	fmt.Printf("사용자 %s (%s) 등록 완료 — 역할 %s\n", userID, displayName, strings.Join(roles, ", "))
	return nil
}

// serviceTokenAdd 는 서비스 토큰을 만들고 평문을 한 번 출력한다.
// 평문은 DB 에 저장되지 않으므로 이 출력을 놓치면 다시 만들어야 한다.
func serviceTokenAdd(args []string) error {
	if len(args) != 2 {
		fmt.Println(userUsage)
		return fmt.Errorf("user token 은 인자 2개가 필요하다 (받은 수: %d)", len(args))
	}
	tokenID, roleList := args[0], args[1]

	roles, err := parseRoles(roleList)
	if err != nil {
		return err
	}

	token, hash, err := auth.NewSessionToken()
	if err != nil {
		return err
	}

	ctx := context.Background()
	pool, err := openPool(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := dbgen.New(pool).UpsertServiceToken(ctx, dbgen.UpsertServiceTokenParams{
		ID:        tokenID,
		TokenHash: hash,
		Roles:     roles,
	}); err != nil {
		return fmt.Errorf("서비스 토큰 %s 를 넣을 수 없다: %w", tokenID, platformdb.MapError(err))
	}

	fmt.Printf("서비스 토큰 %s 등록 완료 — 역할 %s\n", tokenID, strings.Join(roles, ", "))
	fmt.Printf("토큰(이 줄은 다시 볼 수 없다): %s\n", token)
	return nil
}

// parseRoles 는 쉼표로 이어진 역할 목록을 확인해 돌려준다.
// 오타를 여기서 막지 않으면 DB 검사 제약이 막지만, 오류 문구가 사람이 읽기 어렵다.
func parseRoles(roleList string) ([]string, error) {
	fields := strings.Split(roleList, ",")
	roles := make([]string, 0, len(fields))

	for _, field := range fields {
		role := strings.ToUpper(strings.TrimSpace(field))
		if role == "" {
			continue
		}
		if !auth.IsValidRole(role) {
			return nil, fmt.Errorf("모르는 역할: %q (쓸 수 있는 역할: %s)", role, strings.Join(auth.AllRoles, " "))
		}
		roles = append(roles, role)
	}

	if len(roles) == 0 {
		return nil, fmt.Errorf("역할을 하나 이상 적어야 한다")
	}
	return roles, nil
}

// openPool 은 설정에서 DB 연결 풀을 연다 (user 하위 명령 공용).
func openPool(ctx context.Context) (*pgxpool.Pool, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	pool, err := platformdb.Open(ctx, cfg.DBURL)
	if err != nil {
		return nil, err
	}
	if err := platformdb.Ping(ctx, pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("DB 에 연결할 수 없다: %w", err)
	}
	return pool, nil
}
