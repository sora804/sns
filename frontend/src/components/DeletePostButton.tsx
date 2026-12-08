import { useDeletePost } from '../api/postHooks'

/**
 * 目的: 確認のうえ投稿を削除するボタンを表示する。
 * @param postId number 削除する投稿のID
 * @returns JSX.Element
 */
export default function DeletePostButton({ postId }: { postId: number }) {
  // 削除処理の準備
  const deletePost = useDeletePost()

  /**
   * 目的: ユーザーが承認した場合だけ削除する。
   * @returns void
   */
  function confirmAndDeletePost() {
    // 誤操作を防ぐ確認
    if (!window.confirm('この投稿を削除しますか？')) return

    // 削除の実行
    deletePost.mutate(postId)
  }

  // 送信中は二重削除を防ぐ
  return (
    <button type="button" disabled={deletePost.isPending} onClick={confirmAndDeletePost} className="text-gray-400 hover:text-red-600">
      削除
    </button>
  )
}
