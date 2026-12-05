/**
 * 파일: web/src/app/Nav.tsx
 * 목적: 역할에 맞는 메뉴만 보여 주고, 지금 누가 로그인했는지와 로그아웃 수단을 둔다.
 * 기능:
 *   - ROLE_LABELS: 역할 이름 → 화면 문구
 *   - MENU_BY_ROLE, DEFAULT_MENU: 역할별 메뉴 표 (지시문서)
 *   - menuFor: 역할 목록에서 메뉴 목록 계산 (내부)
 *   - Nav — 메뉴, 사용자 표시, 로그아웃 단추
 * 연관:
 *   - web/src/features/auth/useMe.ts — 로그인한 사용자·역할
 *   - web/src/features/auth/api.ts — logout 호출
 *   - web/src/app/Nav.test.tsx — 역할별 메뉴 시험
 *   - web/src/app/AppShell.tsx — Nav 를 두는 레이아웃
 *   - web/src/app/routes.tsx — 메뉴가 가리킬 라우트 (지금은 /login·/ 만 있다)
 *   - web/src/lib/queryKeys.ts — 로그아웃 뒤 비우는 캐시
 *   - web/src/index.css — 메뉴·배지 스타일
 *   - internal/platform/auth/actor.go — 같은 역할 이름의 출처
 *   - docs/ai-tasks/w01/W01-03-login.md — 역할별 메뉴 표
 *   - 지시문서: docs/ai-tasks/w01/W01-03-login.md
 *   - 요구사항: FR-SEC-02
 */

import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'

import { logout } from '../features/auth/api'
import { useMe } from '../features/auth/useMe'

/** ROLE_LABELS 는 역할 이름을 화면 문구로 바꾼다 (내부 이름을 작업자에게 보이지 않게). */
const ROLE_LABELS: Record<string, string> = {
  OPERATOR: '작업자',
  PRODUCTION_MANAGER: '생산 관리자',
  QUALITY_APPROVER: '품질 승인자',
  MASTERDATA_ADMIN: '기준정보 관리자',
  AUDITOR: '감사',
  EQUIPMENT_SERVICE: '장비 서비스',
  OPS: '운영',
}

/**
 * MENU_BY_ROLE 은 지시문서의 역할별 메뉴 표다. 순서까지 표와 같다 —
 * 가장 자주 쓰는 화면이 앞에 와야 현장에서 덜 헤맨다.
 */
const MENU_BY_ROLE: Record<string, string[]> = {
  OPERATOR: ['작업 콘솔', 'LOT 목록', 'WIP'],
  PRODUCTION_MANAGER: ['LOT 목록', 'WIP', '작업 콘솔', '기준정보'],
  QUALITY_APPROVER: ['보류함', 'LOT 목록', 'WIP'],
}

/** DEFAULT_MENU 는 표에 없는 역할(감사·장비 서비스·운영·기준정보 관리자)이 보는 메뉴다. */
const DEFAULT_MENU = ['LOT 목록', 'WIP']

/**
 * menuFor 는 역할 목록에서 보여줄 메뉴를 고른다.
 * 역할이 여럿이면 표에 있는 첫 역할의 메뉴를 쓰고, 나머지 역할의 메뉴를 뒤에 더한다 —
 * 겸직한 사람이 자기 일을 못 보는 쪽이 메뉴가 긴 쪽보다 나쁘다.
 */
function menuFor(roles: string[]): string[] {
  const menu: string[] = []

  for (const role of roles) {
    for (const item of MENU_BY_ROLE[role] ?? DEFAULT_MENU) {
      if (!menu.includes(item)) menu.push(item)
    }
  }

  return menu.length > 0 ? menu : DEFAULT_MENU
}

/**
 * Nav 는 역할별 메뉴와 로그인한 사용자, 로그아웃 단추를 그린다.
 * 호출: web/src/app/AppShell.tsx. 로그인하지 않았으면 아무것도 그리지 않는다.
 *
 * 메뉴는 아직 모두 '준비 중'이다 — 화면이 없는 곳으로 가는 링크를 미리 만들면
 * 눌렀을 때 빈 화면이 나오므로, 들어오기 전까지는 누를 수 없게 둔다.
 * 각 화면이 들어오는 작업에서 그 항목을 Link 로 바꾼다.
 */
export function Nav() {
  const { me } = useMe()
  const queryClient = useQueryClient()
  const navigate = useNavigate()

  const mutation = useMutation({
    mutationFn: logout,
    onSettled: () => {
      // 실패해도 캐시를 비우고 로그인 화면으로 보낸다 — 로그아웃을 눌렀는데 그대로 남는 것이 더 위험하다.
      queryClient.clear()
      navigate('/login', { replace: true })
    },
  })

  if (!me) return null

  const roleLabel = me.roles.map((role) => ROLE_LABELS[role] ?? role).join(', ')

  return (
    <nav className="nav" aria-label="주 메뉴">
      <ul className="nav-menu">
        {menuFor(me.roles).map((item) => (
          <li className="nav-item" data-testid="nav-item" key={item}>
            <span className="nav-item-label">{item}</span>
            <span className="nav-badge">준비 중</span>
          </li>
        ))}
      </ul>

      <div className="nav-user">
        <span className="nav-user-name">{me.display_name}</span>
        <span className="nav-user-role">{roleLabel}</span>
        <button
          className="nav-logout"
          type="button"
          disabled={mutation.isPending}
          onClick={() => mutation.mutate()}
        >
          로그아웃
        </button>
      </div>
    </nav>
  )
}
