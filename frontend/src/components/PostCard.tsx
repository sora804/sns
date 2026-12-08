import { Link } from 'react-router-dom'
import { useFetchCurrentUser } from '../api/authHooks'
import type { Post } from '../api/client'
import DeletePostButton from './DeletePostButton'
import LikeButton from './LikeButton'

/**
 * 目的: 投稿1件を表示する。
 * @param post Post 表示する投稿
 * @returns JSX.Element
 */
export default function PostCard({ post }: { post: Post }) {
  // ログイン中のユーザーを取得
  const { data: currentUser } = useFetchCurrentUser()

  // 削除できるのは自分の投稿だけ
  const isOwnPost = currentUser?.handle === post.authorHandle

  // 投稿者・本文・操作の表示
  return (
    <article className="rounded-lg border border-gray-200 bg-white p-4">
      <PostHeader post={post} />

      {/* React が自動でエスケープするため、本文に HTML が含まれていても実行されない */}
      <p className="mt-2 whitespace-pre-wrap break-words">{post.body}</p>

      {/* いいねと削除の操作 */}
      <footer className="mt-3 flex items-center gap-4 text-sm">
        <LikeButton post={post} />
        {isOwnPost && <DeletePostButton postId={post.id} />}
      </footer>
    </article>
  )
}

/**
 * 目的: 投稿者と投稿日時を表示する。
 * @param post Post 表示する投稿
 * @returns JSX.Element
 */
function PostHeader({ post }: { post: Post }) {
  // 日時は投稿詳細へのリンクを兼ねる
  return (
    <header className="flex items-baseline gap-2 text-sm">
      <Link to={`/users/${post.authorHandle}`} className="font-semibold hover:underline">
        {post.authorDisplayName}
      </Link>
      <span className="text-gray-500">@{post.authorHandle}</span>
      <Link to={`/posts/${post.id}`} className="ml-auto text-gray-400 hover:underline">
        {new Date(post.createdAt).toLocaleString('ja-JP')}
      </Link>
    </header>
  )
}
