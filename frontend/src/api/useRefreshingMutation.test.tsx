import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query'
import { act, renderHook, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { useRefreshingMutation } from './useRefreshingMutation'

/**
 * 目的: 取得処理と更新処理を同じキャッシュ上で動かす。
 * @param fetchData () => Promise<string> 再取得の回数を数える取得処理
 * @param sendRequest () => Promise<string> 更新処理
 * @returns RenderHookResult
 */
function renderQueryAndMutation(fetchData: () => Promise<string>, sendRequest: () => Promise<string>) {
  // テストごとにキャッシュを分ける
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  )

  // 取得と更新を同時に実行する
  return renderHook(
    () => ({
      query: useQuery({ queryKey: ['sample'], queryFn: fetchData }),
      mutation: useRefreshingMutation(sendRequest),
    }),
    { wrapper },
  )
}

describe('useRefreshingMutation', () => {
  it('更新に成功すると再取得する', async () => {
    // 初回の取得が終わるまで待つ
    const fetchData = vi.fn(async () => 'data')
    const { result } = renderQueryAndMutation(fetchData, async () => 'ok')
    await waitFor(() => expect(result.current.query.isSuccess).toBe(true))

    // 更新に成功し、取得が2回になることを確認
    await act(() => result.current.mutation.mutateAsync())
    expect(fetchData).toHaveBeenCalledTimes(2)
  })

  it('更新に失敗すると再取得しない', async () => {
    // 失敗する更新を用意
    const fetchData = vi.fn(async () => 'data')
    const { result } = renderQueryAndMutation(fetchData, async () => {
      throw new Error('失敗')
    })

    // 初回の取得が終わるまで待つ
    await waitFor(() => expect(result.current.query.isSuccess).toBe(true))

    // 更新に失敗し、取得が1回のままであることを確認
    await act(() => expect(result.current.mutation.mutateAsync()).rejects.toThrow('失敗'))
    expect(fetchData).toHaveBeenCalledTimes(1)
  })
})
