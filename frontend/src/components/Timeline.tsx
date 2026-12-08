import type { InfiniteData, UseInfiniteQueryResult } from '@tanstack/react-query'
import type { PostPage } from '../api/client'
import PostCard from './PostCard'
import { ErrorMessage, LoadingMessage } from './StatusMessages'

type PostPagesQuery = UseInfiniteQueryResult<InfiniteData<PostPage>, Error>

/**
 * 目的: 投稿一覧を表示する（ホームとプロフィールで共通）。
 * @param query PostPagesQuery 投稿一覧の取得結果
 * @param emptyMessage string 投稿が0件のときの文言
 * @returns JSX.Element
 */
export default function Timeline({ query, emptyMessage }: { query: PostPagesQuery; emptyMessage: string }) {
  // 読み込み中とエラー
  if (query.isPending) return <LoadingMessage />
  if (query.isError) return <ErrorMessage error={query.error} className="p-4" />

  // 0件は空欄にせず、案内文を出す
  const posts = query.data.pages.flatMap((page) => page.items)
  if (posts.length === 0) return <p className="p-4 text-gray-500">{emptyMessage}</p>

  // 続きがある場合だけ追加読み込みを出す
  return (
    <div className="space-y-3">
      {posts.map((post) => (
        <PostCard key={post.id} post={post} />
      ))}
      {query.hasNextPage && <LoadMoreButton query={query} />}
    </div>
  )
}

/**
 * 目的: 次のページを読み込むボタンを表示する。
 * @param query PostPagesQuery 投稿一覧の取得結果
 * @returns JSX.Element
 */
function LoadMoreButton({ query }: { query: PostPagesQuery }) {
  // 読み込み中は二重送信を防ぐ
  return (
    <button
      type="button"
      onClick={() => query.fetchNextPage()}
      disabled={query.isFetchingNextPage}
      className="w-full rounded-lg border border-gray-300 bg-white py-2 text-sky-600 hover:bg-gray-50 disabled:opacity-50"
    >
      {query.isFetchingNextPage ? '読み込み中…' : 'もっと見る'}
    </button>
  )
}
