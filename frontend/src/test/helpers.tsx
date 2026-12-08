import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render } from '@testing-library/react'
import type { ReactNode } from 'react'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { vi } from 'vitest'
import { apiClient, type Post, type Profile } from '../api/client'

type StubReply = { status?: number; body?: unknown }
type HttpMethod = 'GET' | 'POST' | 'PUT' | 'DELETE'
type RequestOptions = { params?: { query?: { cursor?: string } }; body?: unknown }
type ReplyDefinition = StubReply | ((options?: RequestOptions) => StubReply)

export const samplePost: Post = {
  id: 1,
  body: 'こんにちは',
  createdAt: '2026-11-02T10:00:00Z',
  authorHandle: 'alice',
  authorDisplayName: 'アリス',
  likeCount: 2,
  likedByMe: false,
}

export const sampleProfile: Profile = {
  handle: 'bob',
  displayName: 'ボブ',
  bio: '自己紹介です',
  createdAt: '2026-11-01T00:00:00Z',
  postCount: 3,
  followingCount: 4,
  followerCount: 5,
  isFollowing: false,
}

export const loggedInReply: StubReply = { body: { handle: 'alice', displayName: 'アリス' } }
export const guestReply: StubReply = { status: 401, body: { code: 'unauthorized', message: '未ログイン' } }

/**
 * 目的: apiClient を差し替え、ネットワークに出ずに応答を返す。
 * @param replies Record<string, ReplyDefinition> キーは "GET /auth/me" の形式。引数で応答を変える場合は関数。未定義の呼び出しは 404
 * @returns Mock 呼び出し記録（引数は "METHOD path", options）
 */
export function stubApi(replies: Record<string, ReplyDefinition>) {
  // 応答の判定に使う状態コード
  const SUCCESS_STATUS = 200
  const NOT_FOUND_STATUS = 404
  const FIRST_ERROR_STATUS = 400

  // 呼び出しを記録しつつ、定義した応答を openapi-fetch の形式で返す
  const requestLog = vi.fn((requestKey: string, options?: RequestOptions): StubReply => {
    // 定義が無ければ 404、関数なら引数から応答を作る
    const reply = replies[requestKey] ?? { status: NOT_FOUND_STATUS, body: { message: '見つかりません' } }
    return typeof reply === 'function' ? reply(options) : reply
  })

  // 全 HTTP メソッドを差し替える
  const methods: HttpMethod[] = ['GET', 'POST', 'PUT', 'DELETE']
  for (const method of methods) {
    vi.spyOn(apiClient, method).mockImplementation((async (path: string, options?: RequestOptions) => {
      // 記録しつつ成功と失敗の形式に分ける
      const { status = SUCCESS_STATUS, body } = requestLog(`${method} ${path}`, options)
      const response = new Response(null, { status })
      return status < FIRST_ERROR_STATUS ? { data: body, response } : { error: body, response }
    }) as never)
  }
  return requestLog
}

/**
 * 目的: 画面遷移を検証できるよう、現在のパスを表示する。
 * @returns JSX.Element
 */
function CurrentPath() {
  // 現在位置の出力
  return <output data-testid="path">{useLocation().pathname}</output>
}

/**
 * 目的: 必要な Provider を付けて描画する。
 * @param ui ReactNode 描画対象
 * @param location { path?: string; pattern?: string } 開くパスと、ルートの定義
 * @returns RenderResult
 */
export function renderWithProviders(ui: ReactNode, { path = '/', pattern = '*' } = {}) {
  // 再試行を無効にして失敗をすぐ画面に反映させる
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })

  // pattern 以外への遷移は空の画面にして、パスだけを検証する
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path={pattern} element={ui} />
          {pattern !== '*' && <Route path="*" element={null} />}
        </Routes>
        <CurrentPath />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}
