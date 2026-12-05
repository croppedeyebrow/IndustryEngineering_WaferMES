// 파일: internal/platform/httpx/decode.go
// 목적: 요청 본문 JSON 읽기를 한 곳에 모아, 모르는 필드와 과한 크기를 일관되게 거절한다.
// 기능:
//   - DecodeJSON: 본문을 T 로 읽는다. 형식 오류는 400 VALIDATION_FAILED
// 연관:
//   - internal/platform/httpx/doc.go — 패키지 문서 주석
//   - internal/platform/apperr/apperr.go — Validation 오류
//   - internal/platform/httpx/httpx_test.go — 모르는 필드 거절 시험
//   - (예정 W01-03) internal/app/auth_handlers.go — 로그인 본문을 읽는 첫 사용처
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/croppedeyebrow/IndustryEngineering_WaferMES/internal/platform/apperr"
)

// maxBodyBytes 는 요청 본문 한도다. 업무 요청은 모두 작으므로 1MiB 로 충분하다.
const maxBodyBytes = 1 << 20

// DecodeJSON 은 요청 본문을 T 로 읽는다.
// 호출: 쓰기 핸들러. 모르는 필드·빈 본문·본문 뒤 추가 데이터는 모두 거절한다 —
// 오타가 조용히 무시되어 작업자가 보낸 값과 서버가 읽은 값이 달라지는 일을 막기 위해서다.
// 오류: 400 VALIDATION_FAILED (apperr.Error).
func DecodeJSON[T any](r *http.Request) (T, error) {
	var value T

	decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&value); err != nil {
		switch {
		case errors.Is(err, io.EOF):
			return value, apperr.Validation("요청 본문이 비어 있습니다").Wrap(err)
		default:
			return value, apperr.Validation("요청 본문 형식이 잘못됐습니다").Wrap(err)
		}
	}

	if decoder.More() {
		return value, apperr.Validation("요청 본문에 JSON 이 둘 이상 있습니다")
	}
	return value, nil
}
