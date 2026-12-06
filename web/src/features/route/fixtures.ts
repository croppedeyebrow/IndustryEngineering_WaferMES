/**
 * 파일: web/src/features/route/fixtures.ts
 * 목적: 시험과 화면 점검이 서버 없이도 같은 라우팅을 쓰도록, 시드와 같은 자료를 한 곳에 둔다.
 * 기능: DEMO_ROUTE — seed/master.yaml 과 같은 내용의 RouteView
 * 연관:
 *   - web/src/features/route/api.ts — RouteView 타입의 출처
 *   - web/src/features/route/RoutePage.test.tsx — 이 자료를 응답으로 흉내 내는 시험
 *   - web/src/components/RouteFlow.test.tsx — 이 자료로 흐름도를 그리는 시험
 *   - seed/master.yaml — 같은 내용의 실제 시드 (한쪽을 고치면 다른 쪽도 고친다)
 *   - internal/masterdata/handlers.go — 이 형식을 만드는 서버
 *   - 지시문서: docs/ai-tasks/w02/W02-01-route-view.md
 *   - 요구사항: FR-MD-01
 */

import type { RouteView } from './api'

/**
 * DEMO_ROUTE 는 시드(seed/master.yaml)와 같은 라우팅이다.
 * 시험이 서버 응답을 흉내 낼 때와, 흐름도만 따로 볼 때 쓴다.
 * 시드를 고치면 이 자료도 함께 고친다 — 어긋나면 시험은 통과하는데 화면이 틀어진다.
 */
export const DEMO_ROUTE: RouteView = {
  route_rev_id: 1,
  product_code: 'WAFER-DEMO',
  code: 'R-WAFER-DEMO',
  rev: 1,
  status: 'APPROVED',
  rework_limit: 2,
  steps: [
    {
      step_code: 'S10',
      seq: 10,
      name: '세정',
      process_code: 'CLN',
      recipe: 'clean-r1',
      evidence: 'SIMULATOR',
      rework_only: false,
      needs_material: false,
      specs: [],
      sample_slots: [],
      sample_all: false,
      qualified_equipment: ['CLN-01'],
    },
    {
      step_code: 'S20',
      seq: 20,
      name: '열산화',
      process_code: 'OXD',
      recipe: 'oxide-demo-r1',
      evidence: 'SIMULATOR',
      rework_only: false,
      needs_material: false,
      specs: [],
      sample_slots: [],
      sample_all: false,
      qualified_equipment: ['FUR-01'],
    },
    {
      step_code: 'S30',
      seq: 30,
      name: '두께 계측',
      process_code: 'THK',
      recipe: 'thk-r1',
      evidence: 'OPERATOR',
      rework_only: false,
      needs_material: false,
      specs: [{ item: 'THK_NM', lsl: 95, usl: 105, unit: 'nm' }],
      sample_slots: [1, 7, 13, 19, 25],
      sample_all: false,
      qualified_equipment: ['MET-01'],
    },
    {
      step_code: 'S40',
      seq: 40,
      name: '포토',
      process_code: 'PHO',
      recipe: 'photo-r1',
      evidence: 'SIMULATOR',
      rework_only: false,
      needs_material: true,
      specs: [],
      sample_slots: [],
      sample_all: false,
      qualified_equipment: ['LIT-01', 'LIT-02'],
    },
    {
      step_code: 'R45',
      seq: 45,
      name: '감광막 제거',
      process_code: 'STRIP',
      recipe: 'strip-r1',
      evidence: 'SIMULATOR',
      rework_only: true,
      needs_material: false,
      specs: [],
      sample_slots: [],
      sample_all: false,
      qualified_equipment: ['ASH-01'],
    },
    {
      step_code: 'S50',
      seq: 50,
      name: '포토 계측',
      process_code: 'PCD',
      recipe: 'cd-r1',
      evidence: 'OPERATOR',
      rework_only: false,
      needs_material: false,
      specs: [{ item: 'CD_NM', lsl: 240, usl: 260, unit: 'nm' }],
      sample_slots: [1, 7, 13, 19, 25],
      sample_all: false,
      qualified_equipment: ['MET-02'],
    },
    {
      step_code: 'S60',
      seq: 60,
      name: '식각',
      process_code: 'ETC',
      recipe: 'etch-r1',
      evidence: 'SIMULATOR',
      rework_only: false,
      needs_material: false,
      specs: [],
      sample_slots: [],
      sample_all: false,
      qualified_equipment: ['ETC-01'],
    },
    {
      step_code: 'S70',
      seq: 70,
      name: '검사',
      process_code: 'INS',
      recipe: 'insp-r1',
      evidence: 'OPERATOR',
      rework_only: false,
      needs_material: false,
      specs: [{ item: 'DEFECT_COUNT', lsl: 0, usl: 3, unit: 'ea' }],
      sample_slots: [],
      sample_all: true,
      qualified_equipment: ['INS-01'],
    },
  ],
  transitions: [
    { from: 'S10', judgement: 'PASS', condition: 'ALWAYS', kind: 'NORMAL', to: 'S20', hold_reason: '' },
    { from: 'S20', judgement: 'PASS', condition: 'ALWAYS', kind: 'NORMAL', to: 'S30', hold_reason: '' },
    { from: 'S30', judgement: 'PASS', condition: 'ALWAYS', kind: 'NORMAL', to: 'S40', hold_reason: '' },
    { from: 'S30', judgement: 'FAIL', condition: 'ALWAYS', kind: 'HOLD', to: '', hold_reason: 'THK_OOS' },
    { from: 'S40', judgement: 'PASS', condition: 'ALWAYS', kind: 'NORMAL', to: 'S50', hold_reason: '' },
    { from: 'R45', judgement: 'PASS', condition: 'ALWAYS', kind: 'NORMAL', to: 'S40', hold_reason: '' },
    { from: 'S50', judgement: 'PASS', condition: 'ALWAYS', kind: 'NORMAL', to: 'S60', hold_reason: '' },
    {
      from: 'S50',
      judgement: 'FAIL',
      condition: 'REWORK_LT_LIMIT',
      kind: 'REWORK',
      to: 'R45',
      hold_reason: '',
    },
    {
      from: 'S50',
      judgement: 'FAIL',
      condition: 'REWORK_AT_LIMIT',
      kind: 'HOLD',
      to: '',
      hold_reason: 'REWORK_LIMIT',
    },
    { from: 'S60', judgement: 'PASS', condition: 'ALWAYS', kind: 'NORMAL', to: 'S70', hold_reason: '' },
    { from: 'S70', judgement: 'PASS', condition: 'ALWAYS', kind: 'END', to: '', hold_reason: '' },
    { from: 'S70', judgement: 'FAIL', condition: 'ALWAYS', kind: 'HOLD', to: '', hold_reason: 'DEFECT' },
  ],
  q_time: [{ from: 'S10', to: 'S20', limit_minutes: 240, warn_ratio: 0.8, reclean_limit: 1 }],
}
