/**
 * 目的: 読み込み中であることを表示する。
 * @returns JSX.Element
 */
export function LoadingMessage() {
  // 空白の画面を故障と誤解されないようにする
  return <p className="p-4 text-gray-500">読み込み中…</p>
}

/**
 * 目的: エラーを支援技術にも伝わる形で表示する。
 * @param error Error | null 表示するエラー
 * @param className string 余白や文字サイズの指定
 * @returns JSX.Element | null エラーが無ければ null
 */
export function ErrorMessage({ error, className = 'text-sm' }: { error: Error | null; className?: string }) {
  // エラーが無ければ何も出さない
  if (!error) return null

  // role="alert" で読み上げソフトに通知する
  return (
    <p role="alert" className={`${className} text-red-600`}>
      {error.message}
    </p>
  )
}
