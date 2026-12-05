/**
 * 파일: web/src/app/providers.tsx
 * 목적: 쿼리 캐시와 이벤트 스트림 연결을 앱 전체에 한 번만 두고, 화면이 그 상태를 읽게 한다.
 * 기능:
 *   - EventsState, EventsContext, useEvents: 실시간 연결 상태·서버 시각
 *   - EventsProvider: connectEvents 를 열고 상태를 갱신한다
 *   - Providers: QueryClientProvider + EventsProvider
 * 연관:
 *   - web/src/lib/sse.ts — connectEvents·ConnectionStatus
 *   - web/src/features/auth/useMe.ts — 로그인 뒤에만 스트림을 연다
 *   - internal/platform/auth/middleware.go — /api/v1/events 가 로그인을 요구하는 쪽
 *   - web/src/lib/queryKeys.ts — 쿼리 키
 *   - web/src/app/AppShell.tsx — 이 공급자 안에서 그려지는 레이아웃
 *   - web/src/components/StatusBar.tsx — useEvents 사용처
 *   - web/src/components/StatusBar.test.tsx — EventsContext 로 상태를 주입해 시험
 *   - web/src/App.tsx — Providers 로 앱을 감싼다
 *   - internal/platform/sse/hub.go — system.heartbeat 의 server_time 출처
 *   - (예정 W02-02) web/src/lib/eventInvalidation.ts — 이벤트를 쿼리 무효화로 바꾸는 쪽
 *   - docs/ai-tasks/01-아키텍처.md — 3장 브라우저 캐시 정책
 *   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
 *   - 요구사항: FR-SEC-02
 */

import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createContext, useContext, useEffect, useMemo, useState } from 'react'
import type { ReactNode } from 'react'

import { useMe } from '../features/auth/useMe'
import { connectEvents } from '../lib/sse'
import type { ConnectionStatus, ServerEvent } from '../lib/sse'

/** EventsState 는 화면이 읽는 실시간 연결 상태다. */
export type EventsState = {
  /** 실시간 연결 상태. */
  status: ConnectionStatus
  /** 마지막 하트비트의 서버 시각 (ISO 8601). 아직 못 받았으면 null. */
  serverTime: string | null
}

const INITIAL_EVENTS_STATE: EventsState = { status: 'disconnected', serverTime: null }

/**
 * EventsContext 는 실시간 연결 상태를 아래로 내려준다.
 * 시험에서는 이 컨텍스트에 값을 직접 넣어 상태별 화면을 확인한다.
 */
export const EventsContext = createContext<EventsState>(INITIAL_EVENTS_STATE)

/** useEvents 는 실시간 연결 상태를 읽는다. 공급자 밖에서도 '끊김'으로 안전하게 동작한다. */
export function useEvents(): EventsState {
  return useContext(EventsContext)
}

/**
 * EventsProvider 는 이벤트 스트림을 열고 그 상태를 컨텍스트로 올린다.
 * 호출: Providers. 앱이 사라질 때 연결을 정리하므로 재연결 타이머가 남지 않는다.
 *
 * 로그인하기 전에는 열지 않는다 — /api/v1/events 도 로그인을 요구하므로,
 * 로그인 화면에서 열면 401 을 받고 재연결을 끝없이 되풀이한다.
 * 로그인·로그아웃으로 사용자가 바뀌면 연결을 다시 맺는다.
 */
export function EventsProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<EventsState>(INITIAL_EVENTS_STATE)
  const { me } = useMe()
  const userId = me?.user_id

  useEffect(() => {
    if (!userId) {
      setState(INITIAL_EVENTS_STATE)
      return
    }

    const onEvent = (event: ServerEvent) => {
      if (event.type !== 'system.heartbeat') return
      const data = event.data as { server_time?: string } | null
      if (data?.server_time) {
        setState((previous) => ({ ...previous, serverTime: data.server_time ?? null }))
      }
    }

    const onStatus = (status: ConnectionStatus) => {
      setState((previous) => ({ ...previous, status }))
    }

    return connectEvents(onEvent, onStatus)
  }, [userId])

  const value = useMemo(() => state, [state])
  return <EventsContext.Provider value={value}>{children}</EventsContext.Provider>
}

/**
 * newQueryClient 는 이 프로젝트의 기본 쿼리 설정을 만든다.
 * 업무 데이터는 staleTime 0 이 기본이고(이벤트로 무효화한다), 쿼리별로 필요한 값은 각 화면이 정한다.
 */
export function newQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 0,
        retry: 1,
        refetchOnWindowFocus: false,
      },
    },
  })
}

/**
 * Providers 는 앱 전체를 감싼다 (쿼리 캐시 → 이벤트 스트림).
 * 호출: web/src/App.tsx.
 */
export function Providers({ children }: { children: ReactNode }) {
  const [client] = useState(newQueryClient)

  return (
    <QueryClientProvider client={client}>
      <EventsProvider>{children}</EventsProvider>
    </QueryClientProvider>
  )
}
