/**
 * 目的: 認証フォームの送信ボタンを表示する。
 * @param label string ボタンの文言
 * @param isPending boolean 送信中なら true
 * @returns JSX.Element
 */
export default function SubmitButton({ label, isPending }: { label: string; isPending: boolean }) {
  // 送信中は二重送信を防ぐ
  return (
    <button type="submit" disabled={isPending} className="w-full rounded-full bg-sky-500 py-2 font-semibold text-white hover:bg-sky-600 disabled:opacity-50">
      {label}
    </button>
  )
}
