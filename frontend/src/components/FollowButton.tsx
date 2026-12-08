import type { Profile } from '../api/client'
import { useToggleFollow } from '../api/userHooks'

/**
 * 目的: フォロー状態を表示し、切り替える。
 * @param profile Profile 対象ユーザーのプロフィール
 * @returns JSX.Element
 */
export default function FollowButton({ profile }: { profile: Profile }) {
  // 切り替え処理の準備
  const toggleFollow = useToggleFollow()

  // フォロー状態に応じた見た目
  const appearance = profile.isFollowing
    ? { label: 'フォロー中', className: 'border border-gray-300 hover:border-red-300 hover:text-red-600' }
    : { label: 'フォローする', className: 'bg-gray-900 text-white hover:bg-gray-700' }

  // 送信中は二重操作を防ぐ
  return (
    <button
      type="button"
      disabled={toggleFollow.isPending}
      onClick={() => toggleFollow.mutate({ handle: profile.handle, isFollowing: profile.isFollowing })}
      className={`ml-auto rounded-full px-4 py-1 ${appearance.className}`}
    >
      {appearance.label}
    </button>
  )
}
