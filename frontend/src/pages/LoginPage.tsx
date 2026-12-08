import { useState, type FormEvent } from 'react'
import { Navigate, useNavigate } from 'react-router-dom'
import { useFetchCurrentUser, useLogInUser } from '../api/authHooks'
import AuthCard from '../components/AuthCard'
import FormField from '../components/FormField'
import { ErrorMessage } from '../components/StatusMessages'
import SubmitButton from '../components/SubmitButton'

/**
 * 目的: ログイン画面を表示する。
 * @returns JSX.Element
 */
export default function LoginPage() {
  // ログイン状態の取得
  const { data: currentUser } = useFetchCurrentUser()

  // ログイン済みならホームへ
  if (currentUser) return <Navigate to="/" replace />

  // 未ログインならフォームを表示
  return (
    <AuthCard title="ログイン" switchGuide={{ text: 'アカウントがない場合は', linkLabel: '新規登録', linkPath: '/register' }}>
      <LoginForm />
    </AuthCard>
  )
}

/**
 * 目的: 認証情報を入力して送信するフォームを表示する。
 * @returns JSX.Element
 */
function LoginForm() {
  // 画面遷移、ログイン処理、入力値の準備
  const navigate = useNavigate()
  const logIn = useLogInUser()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')

  /**
   * 目的: ログインし、成功したらホームへ移動する。
   * @param event FormEvent フォームの送信イベント
   * @returns void
   */
  function submitLogin(event: FormEvent) {
    // ページ遷移を止めて送信する
    event.preventDefault()
    logIn.mutate({ email, password }, { onSuccess: () => navigate('/') })
  }

  // 入力欄の表示
  return (
    <form onSubmit={submitLogin} className="space-y-4">
      <FormField label="メールアドレス" type="email" value={email} onChange={(event) => setEmail(event.target.value)} required autoComplete="email" />
      <FormField label="パスワード" type="password" value={password} onChange={(event) => setPassword(event.target.value)} required autoComplete="current-password" />
      <ErrorMessage error={logIn.error} />
      <SubmitButton label="ログイン" isPending={logIn.isPending} />
    </form>
  )
}
