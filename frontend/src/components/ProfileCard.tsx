import { useFetchCurrentUser } from '../api/authHooks'
import type { Profile } from '../api/client'
import FollowButton from './FollowButton'

/**
 * 目的: プロフィール情報を表示する。
 * @param profile Profile 表示するプロフィール
 * @returns JSX.Element
 */
export default function ProfileCard({ profile }: { profile: Profile }) {
  // ログイン中のユーザーを取得
  const { data: currentUser } = useFetchCurrentUser()

  // フォローできるのは、ログイン中に他人を見ている場合だけ
  const canFollow = Boolean(currentUser) && currentUser?.handle !== profile.handle

  // 名前・自己紹介・件数の表示
  return (
    <section className="rounded-lg border border-gray-200 bg-white p-4">
      <div className="flex items-start gap-3">
        <div className="min-w-0">
          <h1 className="truncate text-xl font-bold">{profile.displayName}</h1>
          <p className="text-gray-500">@{profile.handle}</p>
        </div>
        {canFollow && <FollowButton profile={profile} />}
      </div>
      {profile.bio && <p className="mt-2 whitespace-pre-wrap">{profile.bio}</p>}
      <dl className="mt-3 flex gap-4 text-sm text-gray-600">
        <ProfileCount label="投稿" count={profile.postCount} />
        <ProfileCount label="フォロー中" count={profile.followingCount} />
        <ProfileCount label="フォロワー" count={profile.followerCount} />
      </dl>
    </section>
  )
}

/**
 * 目的: 項目名と件数の組を表示する。
 * @param label string 項目名
 * @param count number 件数
 * @returns JSX.Element
 */
function ProfileCount({ label, count }: { label: string; count: number }) {
  // dt と dd で項目名と値の対応を表す
  return (
    <div>
      <dt className="inline">{label} </dt>
      <dd className="inline font-semibold">{count}</dd>
    </div>
  )
}
