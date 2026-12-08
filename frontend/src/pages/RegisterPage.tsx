import { useState, type ChangeEvent, type FormEvent } from 'react'
import { Navigate } from 'react-router-dom'
import { useFetchCurrentUser } from '../api/authHooks'
import { useRegisterAndLogIn } from '../api/useRegisterAndLogIn'
import AuthCard from '../components/AuthCard'
import FormField from '../components/FormField'
import { ErrorMessage } from '../components/StatusMessages'
import SubmitButton from '../components/SubmitButton'

/**
 * 目的: 新規登録画面を表示する。
 * @returns JSX.Element
 */
export default function RegisterPage() {
  // ログイン状態の取得
  const { data: currentUser } = useFetchCurrentUser()

  // ログイン済みならホームへ
  if (currentUser) return <Navigate to="/" replace />

  // 未ログインならフォームを表示
  return (
    <AuthCard title="新規登録" switchGuide={{ text: 'すでにアカウントがある場合は', linkLabel: 'ログイン', linkPath: '/login' }}>
      <RegisterForm />
    </AuthCard>
  )
}

/**
 * 目的: 登録内容を入力して送信するフォームを表示する。
 * @returns JSX.Element
 */
function RegisterForm() {
  // 入力制限（サーバー側の検証と同じ値）
  const HANDLE_MIN_LENGTH = 3
  const HANDLE_MAX_LENGTH = 15
  const HANDLE_PATTERN = `[A-Za-z0-9_]{${HANDLE_MIN_LENGTH},${HANDLE_MAX_LENGTH}}`
  const DISPLAY_NAME_MAX_LENGTH = 50
  const PASSWORD_MIN_LENGTH = 8
  const PASSWORD_MAX_LENGTH = 128

  // 登録処理と入力値の準備
  const registerAndLogIn = useRegisterAndLogIn()
  const [form, setForm] = useState({ handle: '', displayName: '', email: '', password: '' })

  /**
   * 目的: 指定項目の入力を反映するハンドラを作る。
   * @param fieldName keyof typeof form 更新する項目名
   * @returns (event: ChangeEvent<HTMLInputElement>) => void
   */
  function createChangeHandler(fieldName: keyof typeof form) {
    // 対象の項目だけを差し替える
    return (event: ChangeEvent<HTMLInputElement>) => setForm({ ...form, [fieldName]: event.target.value })
  }

  /**
   * 目的: 入力内容で登録を開始する。
   * @param event FormEvent フォームの送信イベント
   * @returns void
   */
  function submitRegistration(event: FormEvent) {
    // ページ遷移を止めて送信する
    event.preventDefault()
    registerAndLogIn.registerThenLogIn(form)
  }

  // 入力欄の表示
  return (
    <form onSubmit={submitRegistration} className="space-y-4">
      <FormField label="ユーザーID" hint={`${HANDLE_MIN_LENGTH}〜${HANDLE_MAX_LENGTH}文字の英数字とアンダースコア`} value={form.handle} onChange={createChangeHandler('handle')} required pattern={HANDLE_PATTERN} autoComplete="username" />
      <FormField label="表示名" value={form.displayName} onChange={createChangeHandler('displayName')} required maxLength={DISPLAY_NAME_MAX_LENGTH} />
      <FormField label="メールアドレス" type="email" value={form.email} onChange={createChangeHandler('email')} required autoComplete="email" />
      <FormField label="パスワード" hint={`${PASSWORD_MIN_LENGTH}文字以上`} type="password" value={form.password} onChange={createChangeHandler('password')} required minLength={PASSWORD_MIN_LENGTH} maxLength={PASSWORD_MAX_LENGTH} autoComplete="new-password" />
      <ErrorMessage error={registerAndLogIn.error} />
      <SubmitButton label="登録する" isPending={registerAndLogIn.isPending} />
    </form>
  )
}
