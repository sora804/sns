import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { apiClient, unwrapResponse } from './client'
import type { components } from './schema'
import { useRefreshingMutation } from './useRefreshingMutation'

export type Credentials = { email: string; password: string }
export type Registration = Credentials & Pick<components['schemas']['User'], 'handle' | 'displayName'>

/**
 * 目的: ログイン中のユーザーを取得する。
 * @returns UseQueryResult<User | null> 未ログインなら data は null
 */
export function useFetchCurrentUser() {
  // 未ログインの判定値とキャッシュ期間
  const UNAUTHORIZED_STATUS = 401
  const CACHE_DURATION_MILLISECONDS = 60_000

  // 401 は「未ログイン」という正常な状態として扱う
  return useQuery({
    queryKey: ['me'],
    queryFn: async () => {
      // 未ログインは null、それ以外は応答を展開
      const result = await apiClient.GET('/auth/me')
      if (result.response.status === UNAUTHORIZED_STATUS) return null
      return unwrapResponse(result)
    },
    staleTime: CACHE_DURATION_MILLISECONDS,
  })
}

/**
 * 目的: ログインする。
 * @returns UseMutationResult mutate には Credentials（email, password）を渡す
 */
export function useLogInUser() {
  // ログイン状態で表示内容が変わるため、成功後は再取得する
  return useRefreshingMutation(async (credentials: Credentials) =>
    unwrapResponse(await apiClient.POST('/auth/login', { body: credentials })),
  )
}

/**
 * 目的: ユーザーを新規登録する。
 * @returns UseMutationResult mutate には Registration を渡す
 */
export function useRegisterUser() {
  // 登録だけではログイン状態が変わらないため、再取得しない
  return useMutation({
    mutationFn: async (registration: Registration) =>
      unwrapResponse(await apiClient.POST('/auth/register', { body: registration })),
  })
}

/**
 * 目的: ログアウトする。
 * @returns UseMutationResult mutate に引数は不要
 */
export function useLogOutUser() {
  // キャッシュ操作の準備
  const queryClient = useQueryClient()

  // 前のユーザーのデータが残らないよう、キャッシュを破棄する
  return useMutation({
    mutationFn: async () => unwrapResponse(await apiClient.POST('/auth/logout')),
    onSuccess: () => queryClient.clear(),
  })
}
