// 파일: seed/embed.go
// 목적: 시드 YAML 을 실행 파일에 담아, 배포본만으로 `wafermes seed` 가 돌게 한다.
// 기능: Master — seed/master.yaml 의 내용
// 연관:
//   - seed/master.yaml — 담기는 파일
//   - internal/seed/apply.go — 이 바이트열을 받아 DB 에 넣는 쪽
//   - internal/seed/apply_test.go — 이 바이트열로 시드를 시험
//   - internal/masterdata/load_test.go — 시험 자료로 쓰는 쪽
//   - cmd/wafermes/seed.go — wafermes seed 명령
//   - db/migrations.go — 같은 방식으로 마이그레이션을 담는 쪽
//   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
//   - 요구사항: FR-MD-01

// Package seeddata 는 시드 YAML 을 embed 로 안고 있다.
// 자료와 코드를 나눠 두는 이유는, 시드 내용을 고칠 때 Go 코드를 건드리지 않게 하려는 것이다
// (db/migrations.go 가 SQL 을 담는 방식과 같다).
package seeddata

import _ "embed"

// Master 는 seed/master.yaml 의 내용이다.
// 호출: cmd/wafermes 의 seed 명령, 그리고 시험. 파일을 찾지 못해 시드가 실패하는 일이 없다.
//
//go:embed master.yaml
var Master []byte
