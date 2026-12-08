import { useParams } from 'react-router-dom'
import { useFetchPost } from '../api/postHooks'
import PostCard from '../components/PostCard'
import { LoadingMessage } from '../components/StatusMessages'
import NotFoundPage from './NotFoundPage'

/**
 * 目的: URL の投稿IDを検証してから投稿詳細を表示する。
 * @returns JSX.Element
 */
export default function PostPage() {
  // URL から投稿 ID を取得
  const postId = Number(useParams().id)

  // 正の整数でないIDは API に問い合わせない
  if (!Number.isInteger(postId) || postId <= 0) return <NotFoundPage />

  // 検証を通ったIDだけを取得処理に渡す
  return <PostDetail postId={postId} />
}

/**
 * 目的: 投稿を取得して表示する。
 * @param postId number 検証済みの投稿ID
 * @returns JSX.Element
 */
function PostDetail({ postId }: { postId: number }) {
  // 投稿の取得
  const post = useFetchPost(postId)

  // 読み込み中と取得失敗
  if (post.isPending) return <LoadingMessage />
  if (post.isError) return <NotFoundPage />

  // 一覧と同じ見た目と操作を使う
  return <PostCard post={post.data} />
}
