import { useMutation, useQueryClient } from '@tanstack/react-query'

/**
 * 目的: 成功後に取得済みデータを再取得する更新処理を作る（表示中のデータのずれを防ぐ）。
 * @param sendRequest (variables: Variables) => Promise<Data> 更新リクエストを送る関数
 * @returns UseMutationResult 更新の実行と状態
 */
export function useRefreshingMutation<Variables, Data>(sendRequest: (variables: Variables) => Promise<Data>) {
  // キャッシュ操作の準備
  const queryClient = useQueryClient()

  // 成功したら全クエリを無効化して再取得させる
  return useMutation({
    mutationFn: sendRequest,
    onSuccess: () => queryClient.invalidateQueries(),
  })
}
