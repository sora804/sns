import { useParams } from 'react-router-dom'
import { useFetchUserPosts } from '../api/timelineHooks'
import { useFetchProfile } from '../api/userHooks'
import ProfileCard from '../components/ProfileCard'
import { LoadingMessage } from '../components/StatusMessages'
import Timeline from '../components/Timeline'
import NotFoundPage from './NotFoundPage'

/**
 * 目的: ユーザーのプロフィールと投稿一覧を表示する。
 * @returns JSX.Element
 */
export default function ProfilePage() {
  // URL のユーザーのプロフィールと投稿を取得
  const { handle = '' } = useParams()
  const profile = useFetchProfile(handle)
  const posts = useFetchUserPosts(handle)

  // 読み込み中と取得失敗
  if (profile.isPending) return <LoadingMessage />
  if (profile.isError) return <NotFoundPage />

  // 投稿一覧の読み込み状態は Timeline が扱う
  return (
    <div className="space-y-4">
      <ProfileCard profile={profile.data} />
      <Timeline query={posts} emptyMessage="まだ投稿がありません。" />
    </div>
  )
}
