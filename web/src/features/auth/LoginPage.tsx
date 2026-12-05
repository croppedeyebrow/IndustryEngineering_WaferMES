/**
 * 파일: web/src/features/auth/LoginPage.tsx
 * 목적: 아이디·비밀번호를 받아 로그인하고, 원래 가려던 화면으로 돌려보낸다.
 * 기능: LoginPage — 로그인 폼, 실패 문구, 보내는 동안 단추 잠금
 * 연관:
 *   - web/src/features/auth/api.ts — login 호출
 *   - web/src/features/auth/useMe.ts — 로그인 뒤 채우는 캐시 키
 *   - web/src/features/auth/LoginPage.test.tsx — 이 화면의 시험
 *   - web/src/app/routes.tsx — /login 라우트
 *   - web/src/app/AuthGuard.tsx — 미로그인일 때 이 화면으로 보낸다
 *   - web/src/lib/api.ts — ApiError
 *   - web/src/lib/queryKeys.ts — ['auth','me'] 키
 *   - web/src/index.css — 로그인 화면 스타일
 *   - internal/app/auth_handlers.go — 이 화면이 부르는 API
 *   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
 *   - 요구사항: FR-SEC-02
 */

import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'

import { queryKeys } from '../../lib/queryKeys'
import { login } from './api'
import type { Me } from './api'

/**
 * LOGIN_FAILED_MESSAGE 는 로그인 실패에 쓰는 유일한 문구다.
 * 서버가 "사용자 없음"과 "비밀번호 틀림"을 구별하지 않으므로 화면도 구별하지 않는다 —
 * 구별해 보여 주면 아이디가 있는지 없는지를 알려 주게 된다.
 */
const LOGIN_FAILED_MESSAGE = '아이디 또는 비밀번호가 올바르지 않습니다.'

/**
 * LoginPage 는 로그인 화면이다.
 * 호출: web/src/app/routes.tsx 의 /login.
 * 성공하면 ['auth','me'] 캐시를 바로 채운다 — 그러면 다음 화면이 /me 를 또 부르지 않는다.
 * next 질의가 있으면 그곳으로, 없으면 첫 화면으로 보낸다.
 */
export function LoginPage() {
  const [userId, setUserId] = useState('')
  const [password, setPassword] = useState('')
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const next = searchParams.get('next') ?? '/'

  const mutation = useMutation({
    mutationFn: () => login(userId.trim(), password),
    onSuccess: (me: Me) => {
      queryClient.setQueryData(queryKeys.auth.me(), me)
      navigate(next, { replace: true })
    },
  })

  const canSubmit = userId.trim() !== '' && password !== '' && !mutation.isPending

  return (
    <section className="login">
      <h1 className="login-title">WaferMES 로그인</h1>

      <form
        className="login-form"
        onSubmit={(event) => {
          event.preventDefault()
          if (!canSubmit) return
          mutation.mutate()
        }}
      >
        <label className="login-field" htmlFor="login-user-id">
          아이디
          <input
            id="login-user-id"
            name="user_id"
            autoComplete="username"
            value={userId}
            onChange={(event) => setUserId(event.target.value)}
          />
        </label>

        <label className="login-field" htmlFor="login-password">
          비밀번호
          <input
            id="login-password"
            name="password"
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
          />
        </label>

        {mutation.isError && (
          <p className="login-error" role="alert">
            {LOGIN_FAILED_MESSAGE}
          </p>
        )}

        <button className="login-submit" type="submit" disabled={!canSubmit}>
          {mutation.isPending ? '로그인 중…' : '로그인'}
        </button>
      </form>
    </section>
  )
}
