// 파일: internal/platform/auth/password_test.go
// 목적: 비밀번호 해시가 argon2id 규격대로 만들어지고, 틀린 비밀번호를 받아들이지 않는지 확인한다.
// 기능:
//   - TestHash_ProducesArgon2idPHCString: PHC 문자열 형식과 지정한 파라미터
//   - TestHash_SaltDiffersEachTime: 같은 비밀번호도 해시가 다르다
//   - TestVerify_AcceptsCorrectRejectsWrong: 맞는 비밀번호만 통과
//   - TestVerify_RejectsMalformedHash: 깨진 해시는 오류
// 연관:
//   - internal/platform/auth/password.go — 검사 대상 (Hash, Verify)
//   - internal/platform/auth/session.go — 로그인에서 Verify 를 쓰는 쪽
//   - cmd/wafermes/user.go — Hash 로 개발용 사용자를 만드는 쪽
//   - db/migrations/0002_auth.up.sql — users.password_hash 가 담는 값
//   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
//   - 요구사항: FR-SEC-02

package auth_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/auth"
)

// TestHash_ProducesArgon2idPHCString 은 지시문서가 정한 파라미터로 PHC 문자열이 나오는지 본다.
// 지시문서 '상세 명세': argon2id m=19456 t=2 p=1, 솔트 16B, 키 32B.
func TestHash_ProducesArgon2idPHCString(t *testing.T) {
	encoded, err := auth.Hash("devpass")
	require.NoError(t, err)

	parts := strings.Split(encoded, "$")
	require.Len(t, parts, 6, "PHC 문자열은 $argon2id$v=19$params$salt$hash 꼴이다")
	require.Equal(t, "argon2id", parts[1])
	require.Equal(t, "v=19", parts[2])
	require.Equal(t, "m=19456,t=2,p=1", parts[3])
	require.NotEmpty(t, parts[4], "솔트")
	require.NotEmpty(t, parts[5], "키")
}

// TestHash_SaltDiffersEachTime 은 솔트가 매번 달라 같은 비밀번호도 다른 해시가 되는지 본다.
func TestHash_SaltDiffersEachTime(t *testing.T) {
	first, err := auth.Hash("devpass")
	require.NoError(t, err)
	second, err := auth.Hash("devpass")
	require.NoError(t, err)

	require.NotEqual(t, first, second, "솔트가 같으면 같은 비밀번호가 같은 해시가 된다")
}

// TestVerify_AcceptsCorrectRejectsWrong 은 맞는 비밀번호만 통과하는지 본다.
func TestVerify_AcceptsCorrectRejectsWrong(t *testing.T) {
	encoded, err := auth.Hash("devpass")
	require.NoError(t, err)

	ok, err := auth.Verify(encoded, "devpass")
	require.NoError(t, err)
	require.True(t, ok)

	ok, err = auth.Verify(encoded, "devpas")
	require.NoError(t, err)
	require.False(t, ok, "틀린 비밀번호")

	ok, err = auth.Verify(encoded, "")
	require.NoError(t, err)
	require.False(t, ok, "빈 비밀번호")
}

// TestVerify_RejectsMalformedHash 는 저장된 해시가 깨졌을 때 조용히 통과하지 않는지 본다.
func TestVerify_RejectsMalformedHash(t *testing.T) {
	for _, broken := range []string{
		"",
		"그냥문자열",
		"$argon2id$v=19$m=19456,t=2,p=1$짧음",
		"$bcrypt$v=19$m=19456,t=2,p=1$c2FsdA$aGFzaA",
	} {
		ok, err := auth.Verify(broken, "devpass")
		require.Error(t, err, "깨진 해시 %q", broken)
		require.False(t, ok)
	}
}
