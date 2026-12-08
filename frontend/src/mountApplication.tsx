import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import App from './App'

/**
 * 目的: アプリを指定の要素に描画する。
 * @param container HTMLElement | null 描画先の要素
 * @returns Root 作成した React のルート
 * @throws Error 描画先が無い場合
 */
export function mountApplication(container: HTMLElement | null): Root {
  // 描画先の確認
  if (!container) throw new Error('描画先の要素が見つかりません')

  // データ取得の既定設定（失敗時の自動再試行と、画面復帰時の再取得はしない）
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false, refetchOnWindowFocus: false } },
  })

  // テストで後片付けできるよう、ルートを返す
  const root = createRoot(container)
  root.render(
    <StrictMode>
      <QueryClientProvider client={queryClient}>
        <BrowserRouter>
          <App />
        </BrowserRouter>
      </QueryClientProvider>
    </StrictMode>,
  )
  return root
}
