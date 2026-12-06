// 파일: internal/platform/auth/password.go
// 목적: 비밀번호를 argon2id 로 해시하고 검증한다. 평문·가역 암호는 어디에도 저장하지 않는다.
// 기능:
//   - Hash: 비밀번호 → PHC 문자열
//   - Verify: PHC 문자열과 비밀번호 대조 (상수 시간)
//   - argon2id 파라미터 상수 (m=19456, t=2, p=1)
// 연관:
//   - internal/platform/auth/doc.go — 패키지 문서 주석
//   - internal/platform/auth/session.go — 로그인에서 Verify 를 부른다
//   - internal/platform/auth/password_test.go — 형식·검증 시험
//   - internal/seed/apply.go — 시드가 만드는 사용자의 비밀번호 해시
//   - cmd/wafermes/user.go — Hash 로 개발용 사용자를 만든다
//   - internal/platform/testkit/login.go — 시험용 사용자 비밀번호 해시
//   - db/migrations/0002_auth.up.sql — users.password_hash 가 담는 값
//   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
//   - 요구사항: FR-SEC-02

package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// argon2id 파라미터. 지시문서 '상세 명세'에 고정되어 있다 —
// 여기를 바꾸면 이미 저장된 해시는 그대로 읽히지만(파라미터를 해시 문자열에서 읽으므로)
// 새 해시만 새 값을 쓴다.
const (
	// argonMemory 는 메모리 비용(KiB)이다.
	argonMemory = 19456
	// argonTime 은 반복 횟수다.
	argonTime = 2
	// argonParallelism 은 병렬도다.
	argonParallelism = 1
	// argonSaltLength 는 솔트 바이트 수다.
	argonSaltLength = 16
	// argonKeyLength 는 파생 키 바이트 수다.
	argonKeyLength = 32
	// argonVersion 은 PHC 문자열에 적는 argon2 버전이다.
	argonVersion = argon2.Version
)

// ErrMalformedHash 는 저장된 해시 문자열을 읽을 수 없을 때다.
// 조용히 false 를 돌려주지 않는다 — 데이터가 깨진 것과 비밀번호가 틀린 것은 다른 사건이다.
var ErrMalformedHash = errors.New("저장된 비밀번호 해시 형식이 올바르지 않다")

// Hash 는 비밀번호를 argon2id PHC 문자열로 만든다.
// 호출: cmd/wafermes 의 user 명령, 시험 도우미. 솔트는 호출마다 새로 뽑으므로 같은 비밀번호도 매번 다른 해시가 된다.
// 결과 형식: $argon2id$v=19$m=19456,t=2,p=1$<솔트>$<키> (base64 raw url 아님 — 표준 raw).
func Hash(password string) (string, error) {
	salt := make([]byte, argonSaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("솔트를 만들 수 없다: %w", err)
	}

	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonParallelism, argonKeyLength)

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argonVersion, argonMemory, argonTime, argonParallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// Verify 는 저장된 해시와 입력 비밀번호가 같은지 본다.
// 호출: Authenticator.Login. 비교는 상수 시간으로 한다 — 시간 차이로 해시를 한 바이트씩 맞혀 가는 것을 막는다.
// 오류: 해시 문자열을 읽을 수 없으면 ErrMalformedHash. 비밀번호가 틀린 것은 오류가 아니라 false 다.
func Verify(encodedHash, password string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, ErrMalformedHash
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return false, ErrMalformedHash
	}
	if version != argonVersion {
		return false, fmt.Errorf("%w: argon2 버전 %d 는 지원하지 않는다", ErrMalformedHash, version)
	}

	var memory uint32
	var time uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &parallelism); err != nil {
		return false, ErrMalformedHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, ErrMalformedHash
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) == 0 {
		return false, ErrMalformedHash
	}

	got := argon2.IDKey([]byte(password), salt, time, memory, parallelism, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
