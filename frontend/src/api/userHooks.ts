import { useQuery } from '@tanstack/react-query'
import { apiClient, unwrapResponse } from './client'
import { useRefreshingMutation } from './useRefreshingMutation'

/**
 * 目的: プロフィールを取得する。
 * @param handle string ユーザーID
 * @returns UseQueryResult<Profile>
 */
export function useFetchProfile(handle: string) {
  // ユーザーIDごとにキャッシュする
  return useQuery({
    queryKey: ['users', handle],
    queryFn: async () => unwrapResponse(await apiClient.GET('/users/{handle}', { params: { path: { handle } } })),
  })
}

/**
 * 目的: フォローと解除を切り替える。
 * @returns UseMutationResult mutate には { handle: string, isFollowing: boolean（現在の状態） } を渡す
 */
export function useToggleFollow() {
  // 現在の状態に応じて付け外しする更新処理
  return useRefreshingMutation(async ({ handle, isFollowing }: { handle: string; isFollowing: boolean }) => {
    // 対象のユーザーを指定
    const requestOptions = { params: { path: { handle } } }

    // フォロー中なら解除する
    if (isFollowing) return unwrapResponse(await apiClient.DELETE('/users/{handle}/follow', requestOptions))

    // 未フォローならフォローする
    return unwrapResponse(await apiClient.PUT('/users/{handle}/follow', requestOptions))
  })
}
