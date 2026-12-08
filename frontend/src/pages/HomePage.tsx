import { Navigate } from 'react-router-dom'
import { useFetchCurrentUser } from '../api/authHooks'
import { useFetchHomeTimeline } from '../api/timelineHooks'
import PostForm from '../components/PostForm'
import { LoadingMessage } from '../components/StatusMessages'
import Timeline from '../components/Timeline'

/**
 * 目的: ログイン中はホーム（投稿フォームとタイムライン）を表示し、未ログインはログイン画面へ送る。
 * @returns JSX.Element
 */
export default function HomePage() {
  // ログイン状態とタイムラインの取得
  const { data: currentUser, isPending } = useFetchCurrentUser()
  // 初回表示を速くするため、ユーザー確認の完了を待たずに取得を始める
  const timeline = useFetchHomeTimeline()

  // ログイン状態の確認
  if (isPending) return <LoadingMessage />
  if (!currentUser) return <Navigate to="/login" replace />

  // 投稿してすぐ結果を確認できるよう、フォームを一覧の上に置く
  return (
    <div className="space-y-4">
      <PostForm />
      <Timeline query={timeline} emptyMessage="まだ投稿がありません。最初の投稿をしてみましょう。他のユーザーをフォローするとここに表示されます。" />
    </div>
  )
}
