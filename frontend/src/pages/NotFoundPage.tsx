import { Link } from 'react-router-dom'

/**
 * 目的: ページが無いことを伝え、ホームへの導線を表示する。
 * @returns JSX.Element
 */
export default function NotFoundPage() {
  // 行き止まりにならないようホームへのリンクを置く
  return (
    <div className="p-8 text-center">
      <p className="mb-4 text-lg">ページが見つかりません</p>
      <Link to="/" className="text-sky-600 hover:underline">
        ホームへ戻る
      </Link>
    </div>
  )
}
