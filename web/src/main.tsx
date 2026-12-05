/**
 * 파일: web/src/main.tsx
 * 목적: 브라우저에서 React 앱을 #root 에 붙이는 진입점.
 * 기능: StrictMode 로 App 렌더링
 * 연관:
 *   - web/index.html — #root 를 가진 문서
 *   - web/src/App.tsx — 붙이는 최상위 컴포넌트
 *   - web/src/index.css — 기본 스타일
 *   - web/src/app/providers.tsx — QueryClientProvider·이벤트 스트림 공급자 (App 안에서 붙는다)
 *   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
 *   - 요구사항: 없음 (기반 코드)
 */

import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App.tsx'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
