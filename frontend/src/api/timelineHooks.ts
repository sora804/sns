import { useInfiniteQuery } from '@tanstack/react-query'
import { apiClient, unwrapResponse, type PostPage } from './client'

/**
 * 目的: カーソル方式の投稿一覧を追加読み込みできる形で取得する（ホームとプロフィールの共通処理）。
 * @param queryKey string[] キャッシュのキー
 * @param fetchPage (cursor?: string) => Promise<PostPage> 1ページ分を取得する関数
 * @returns UseInfiniteQueryResult<InfiniteData<PostPage>>
 */
function useFetchPostPages(queryKey: string[], fetchPage: (cursor?: string) => Promise<PostPage>) {
  // nextCursor が無ければ最後のページ
  return useInfiniteQuery({
    queryKey,
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => fetchPage(pageParam),
    getNextPageParam: (lastPage) => lastPage.nextCursor ?? undefined,
  })
}

/**
 * 目的: ホームタイムラインを取得する。
 * @returns UseInfiniteQueryResult<InfiniteData<PostPage>>
 */
export function useFetchHomeTimeline() {
  // ホーム用のエンドポイントを指定する
  return useFetchPostPages(['timeline', 'home'], async (cursor) =>
    unwrapResponse(await apiClient.GET('/timeline/home', { params: { query: { cursor } } })),
  )
}

/**
 * 目的: 指定ユーザーの投稿一覧を取得する。
 * @param handle string ユーザーID
 * @returns UseInfiniteQueryResult<InfiniteData<PostPage>>
 */
export function useFetchUserPosts(handle: string) {
  // ユーザー別のエンドポイントを指定する
  return useFetchPostPages(['users', handle, 'posts'], async (cursor) =>
    unwrapResponse(
      await apiClient.GET('/users/{handle}/posts', { params: { path: { handle }, query: { cursor } } }),
    ),
  )
}
