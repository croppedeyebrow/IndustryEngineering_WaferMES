/**
 * 파일: web/vite.config.ts
 * 목적: 개발 서버가 /api 요청을 백엔드(:8080)로 넘기고, Vitest 가 jsdom 에서 돌게 설정한다.
 * 기능: react 플러그인, 개발 프록시 /api → http://localhost:8080, test.environment jsdom
 * 연관:
 *   - web/package.json — dev·test·typecheck 스크립트가 이 설정을 쓴다
 *   - web/src/App.test.tsx — 이 test 설정으로 도는 시험
 *   - web/index.html — Vite 진입 문서
 *   - cmd/wafermes/serve.go — 프록시가 가리키는 백엔드
 *   - .env.example — WAFERMES_ADDR 가 백엔드 포트를 정한다
 *   - web/src/lib/api.ts — /api 로 요청하는 쪽
 *   - web/src/lib/sse.ts — /api/v1/events 스트림을 읽는 쪽 (프록시가 그대로 넘긴다)
 *   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
 *   - 요구사항: 없음 (기반 코드)
 */

import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [react()],
  server: { proxy: { '/api': 'http://localhost:8080' } },
  test: { environment: 'jsdom' },
})
