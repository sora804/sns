import { useState, type FormEvent } from 'react'
import { useCreatePost } from '../api/postHooks'
import { PostDraft } from '../domain/PostDraft'
import { ErrorMessage } from './StatusMessages'

/**
 * 目的: 投稿の入力と送信を行うフォームを表示する。
 * @returns JSX.Element
 */
export default function PostForm() {
  // 入力欄の高さ、本文の状態、投稿処理の準備
  const TEXTAREA_ROW_COUNT = 3
  const [body, setBody] = useState('')
  const createPost = useCreatePost()

  // 入力内容の評価
  const draft = new PostDraft(body)
  const remainingCount = draft.countRemainingCharacters()

  /**
   * 目的: 本文を投稿し、成功したら入力欄を空にする。
   * @param event FormEvent フォームの送信イベント
   * @returns void
   */
  function submitPost(event: FormEvent) {
    // ページ遷移を止めて送信する
    event.preventDefault()
    createPost.mutate(draft.body, { onSuccess: () => setBody('') })
  }

  // 入力欄・残り文字数・送信ボタンの表示
  return (
    <form onSubmit={submitPost} className="rounded-lg border border-gray-200 bg-white p-4">
      <textarea
        value={body}
        onChange={(event) => setBody(event.target.value)}
        placeholder="いまどうしてる？"
        rows={TEXTAREA_ROW_COUNT}
        aria-label="投稿本文"
        className="w-full resize-none rounded border border-gray-300 p-2 focus:border-sky-500 focus:outline-none"
      />
      <div className="mt-2 flex items-center justify-between">
        <span
          data-testid="remaining"
          className={remainingCount < 0 ? 'text-sm font-semibold text-red-600' : 'text-sm text-gray-500'}
        >
          {remainingCount}
        </span>
        <button
          type="submit"
          disabled={!draft.isSubmittable() || createPost.isPending}
          className="rounded-full bg-sky-500 px-5 py-1.5 font-semibold text-white hover:bg-sky-600 disabled:opacity-40"
        >
          投稿する
        </button>
      </div>
      <ErrorMessage error={createPost.error} className="mt-2 text-sm" />
    </form>
  )
}
