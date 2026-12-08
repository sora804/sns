import { useFetchCurrentUser } from '../api/authHooks'
import type { Post } from '../api/client'
import { useToggleLike } from '../api/postHooks'

/**
 * 目的: いいねの状態と件数を表示し、切り替える。
 * @param post Post 対象の投稿
 * @returns JSX.Element
 */
export default function LikeButton({ post }: { post: Post }) {
  // ログイン状態と切り替え処理の準備
  const { data: currentUser } = useFetchCurrentUser()
  const toggleLike = useToggleLike()

  // いいね状態に応じた見た目
  const appearance = post.likedByMe
    ? { symbol: '♥', label: 'いいねを取り消す', className: 'text-pink-600' }
    : { symbol: '♡', label: 'いいねする', className: 'text-gray-500 hover:text-pink-600 disabled:hover:text-gray-500' }

  // 未ログインでは押せない
  return (
    <button
      type="button"
      disabled={!currentUser || toggleLike.isPending}
      onClick={() => toggleLike.mutate({ postId: post.id, isLiked: post.likedByMe })}
      aria-pressed={post.likedByMe}
      aria-label={appearance.label}
      title={currentUser ? undefined : 'ログインするといいねできます'}
      className={appearance.className}
    >
      {appearance.symbol} {post.likeCount}
    </button>
  )
}
