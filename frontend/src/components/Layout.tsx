import { Link, Outlet } from 'react-router-dom'
import HeaderNavigation from './HeaderNavigation'

/**
 * 目的: 全ページ共通の枠（ヘッダーと本文領域）を表示する。
 * @returns JSX.Element
 */
export default function Layout() {
  // ヘッダーと、ルートに対応するページの表示
  return (
    <div className="mx-auto min-h-screen max-w-xl px-4 pb-12">
      <header className="flex items-center gap-3 py-4">
        <Link to="/" className="text-xl font-bold text-sky-600">
          SNS
        </Link>
        <HeaderNavigation />
      </header>
      <main>
        <Outlet />
      </main>
    </div>
  )
}
