import { useQuery } from '@tanstack/react-query'
import { apiClient, unwrapResponse } from './client'
import { useRefreshingMutation } from './useRefreshingMutation'

/**
 * 目的: 投稿を1件取得する。
 * @param postId number 投稿ID
 * @returns UseQueryResult<Post>
 */
export function useFetchPost(postId: number) {
  // 投稿IDごとにキャッシュする
  return useQuery({
    queryKey: ['posts', postId],
    queryFn: async () => unwrapResponse(await apiClient.GET('/posts/{id}', { params: { path: { id: postId } } })),
  })
}

/**
 * 目的: 投稿を作成する。
 * @returns UseMutationResult mutate には本文（string）を渡す
 */
export function useCreatePost() {
  // 本文を送信する
  return useRefreshingMutation(async (body: string) =>
    unwrapResponse(await apiClient.POST('/posts', { body: { body } })),
  )
}

/**
 * 目的: 投稿を削除する。
 * @returns UseMutationResult mutate には投稿ID（number）を渡す
 */
export function useDeletePost() {
  // 指定IDの投稿を削除する
  return useRefreshingMutation(async (postId: number) =>
    unwrapResponse(await apiClient.DELETE('/posts/{id}', { params: { path: { id: postId } } })),
  )
}

/**
 * 目的: いいねの付与と取り消しを切り替える。
 * @returns UseMutationResult mutate には { postId: number, isLiked: boolean（現在の状態） } を渡す
 */
export function useToggleLike() {
  // 現在の状態に応じて付け外しする更新処理
  return useRefreshingMutation(async ({ postId, isLiked }: { postId: number; isLiked: boolean }) => {
    // 対象の投稿を指定
    const requestOptions = { params: { path: { id: postId } } }

    // いいね済みなら取り消す
    if (isLiked) return unwrapResponse(await apiClient.DELETE('/posts/{id}/like', requestOptions))

    // 未いいねなら付ける
    return unwrapResponse(await apiClient.PUT('/posts/{id}/like', requestOptions))
  })
}
