import { useNavigate } from 'react-router-dom'
import { useLogInUser, useRegisterUser, type Registration } from './authHooks'

/**
 * 目的: 登録に続けてログインし、ホームへ移動する一連の流れを提供する。
 * @returns { registerThenLogIn, error, isPending } registerThenLogIn には Registration を渡す
 */
export function useRegisterAndLogIn() {
  // 画面遷移と2つの更新処理の準備
  const navigate = useNavigate()
  const register = useRegisterUser()
  const logIn = useLogInUser()

  /**
   * 目的: 登録を実行し、成功した場合だけログインする。
   * @param registration Registration 登録内容
   * @returns void
   */
  function registerThenLogIn(registration: Registration) {
    // ログインには登録内容の一部だけを使う
    const credentials = { email: registration.email, password: registration.password }

    // 登録 → ログイン → ホーム
    register.mutate(registration, {
      onSuccess: () => logIn.mutate(credentials, { onSuccess: () => navigate('/') }),
    })
  }

  // 2つの処理の状態をまとめて返す
  return { registerThenLogIn, error: register.error ?? logIn.error, isPending: register.isPending || logIn.isPending }
}
