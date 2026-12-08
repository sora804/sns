import { Link, useNavigate } from 'react-router-dom'
import { useFetchCurrentUser, useLogOutUser } from '../api/authHooks'

/**
 * 目的: ログイン状態に応じたナビゲーションを表示する。
 * @returns JSX.Element
 */
export default function HeaderNavigation() {
  // ログイン中のユーザーを取得
  const { data: currentUser } = useFetchCurrentUser()

  // ログイン状態による出し分け
  return (
    <nav className="ml-auto flex items-center gap-3 text-sm">
      {currentUser ? <MemberLinks handle={currentUser.handle} /> : <GuestLinks />}
    </nav>
  )
}

/**
 * 目的: ログイン中のユーザー向けのリンクを表示する。
 * @param handle string 自分のユーザーID
 * @returns JSX.Element
 */
function MemberLinks({ handle }: { handle: string }) {
  // プロフィールへのリンクとログアウト
  return (
    <>
      <Link to={`/users/${handle}`} className="hover:underline">
        @{handle}
      </Link>
      <LogOutButton />
    </>
  )
}

/**
 * 目的: ログアウトしてログイン画面へ移動するボタンを表示する。
 * @returns JSX.Element
 */
function LogOutButton() {
  // ログアウト処理と画面遷移の準備
  const logOut = useLogOutUser()
  const navigate = useNavigate()

  // 成否にかかわらずログイン画面へ移動する
  return (
    <button
      type="button"
      disabled={logOut.isPending}
      onClick={() => logOut.mutate(undefined, { onSettled: () => navigate('/login') })}
      className="text-gray-500 hover:text-gray-800"
    >
      ログアウト
    </button>
  )
}

/**
 * 目的: 未ログインのユーザー向けのリンクを表示する。
 * @returns JSX.Element
 */
function GuestLinks() {
  // ログインと新規登録への導線
  return (
    <>
      <Link to="/login" className="hover:underline">
        ログイン
      </Link>
      <Link to="/register" className="rounded-full bg-sky-500 px-3 py-1 text-white hover:bg-sky-600">
        新規登録
      </Link>
    </>
  )
}
