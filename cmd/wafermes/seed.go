// 파일: cmd/wafermes/seed.go
// 목적: 시연·개발용 기준정보와 사용자를 한 명령으로 넣고, 무엇을 만들었는지 사람에게 알린다.
// 기능:
//   - seedCmd: seed 하위 명령 (seed/master.yaml 을 DB 에 넣는다)
//   - seedPasswordEnv: 비밀번호를 지정하는 환경변수 이름
// 연관:
//   - cmd/wafermes/main.go — seed 하위 명령이 이 함수를 부른다
//   - cmd/wafermes/user.go — openPool 을 함께 쓴다 (같은 WAFERMES_DB_URL)
//   - cmd/wafermes/migrate.go — 시드 전에 migrate up 이 끝나 있어야 한다
//   - internal/seed/apply.go — Apply (한 트랜잭션, 검사 실패 시 전체 롤백)
//   - seed/embed.go — 실행 파일에 박힌 master.yaml
//   - seed/master.yaml — 넣는 자료
//   - internal/platform/clock/clock.go — 승인 시각 (Real 시계)
//   - .env.example — WAFERMES_SEED_PASSWORD
//   - docs/ai-tasks/w02/W02-01-route-view.md — 개발자 흐름의 seed 두 번 실행
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-01 / TC-MD-001, TC-MD-002

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/clock"
	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/seed"
	seeddata "github.com/croppedeyebrow/IndustryEngineering_WaferMES/seed"
)

// seedPasswordEnv 는 시드가 만드는 사용자의 비밀번호를 지정하는 환경변수다.
// 비우면 무작위로 만들어 한 번 출력한다 — 모든 환경에 같은 기본 비밀번호를 박아 두면
// 그것이 사실상 공개 비밀번호가 되기 때문이다.
const seedPasswordEnv = "WAFERMES_SEED_PASSWORD"

// seedCmd 는 시드를 넣고 결과를 사람이 읽는 형태로 찍는다.
// 호출: cmd/wafermes/main.go 의 run. 대상 DB 는 WAFERMES_DB_URL 이다.
// 두 번 돌려도 행이 늘지 않으며, 두 번째 실행은 "새로 만든 것 없음"만 알려준다.
// 오류: 설정·DB 오류, 시드 YAML 오류, 라우팅 검사 실패(이때는 한 줄도 들어가지 않는다).
func seedCmd(args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("seed 는 인자를 받지 않는다 (받은 값: %q)", args[0])
	}

	ctx := context.Background()
	pool, err := openPool(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()

	result, err := seed.Apply(ctx, pool, clock.Real{}, seeddata.Master, seed.Options{
		Password: os.Getenv(seedPasswordEnv),
	})
	if err != nil {
		return fmt.Errorf("시드를 넣을 수 없다: %w", err)
	}

	if len(result.Created) == 0 {
		fmt.Println("시드: 새로 만든 것이 없다 (이미 들어가 있다).")
	} else {
		fmt.Printf("시드: %d 건을 만들었다.\n", len(result.Created))
		for _, created := range result.Created {
			fmt.Printf("  + %s\n", created)
		}
	}

	for _, warning := range result.Warnings {
		fmt.Printf("  ! %s\n", warning)
	}

	// 비밀번호·토큰은 DB 에 해시로만 남으므로 이 출력이 유일한 기회다.
	if result.Password != "" {
		fmt.Printf("\n사용자 비밀번호(이 줄은 다시 볼 수 없다): %s\n", result.Password)
		fmt.Printf("  다른 값을 쓰려면 %s 를 설정하고 빈 DB 에 다시 시드한다.\n", seedPasswordEnv)
	}
	for id, token := range result.ServiceTokens {
		fmt.Printf("서비스 토큰 %s (이 줄은 다시 볼 수 없다): %s\n", id, token)
	}

	return nil
}
