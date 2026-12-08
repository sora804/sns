import createClient from 'openapi-fetch'
import type { components, paths } from './schema'

export type Post = components['schemas']['Post']
export type PostPage = components['schemas']['PostPage']
export type User = components['schemas']['User']
export type Profile = components['schemas']['Profile']
type ErrorBody = components['schemas']['Error']

// schema.d.ts は `npm run gen:api` で api/openapi.yml から自動生成する（手で編集しない）。
// X-Requested-With は、バックエンドの CSRF 対策で状態を変更するリクエストに必須のヘッダー。
export const apiClient = createClient<paths>({
  baseUrl: '/api/v1',
  headers: { 'X-Requested-With': 'sns-web' },
})

/** API が返したエラー応答を表す例外。 */
export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly field?: string

  /**
   * 目的: エラー応答の内容を保持する。
   * @param status number HTTP ステータス
   * @param body Partial<ErrorBody> エラー応答の本文（欠けた項目は既定値で補う）
   */
  constructor(status: number, body: Partial<ErrorBody>) {
    // 表示用メッセージの設定
    super(body.message ?? 'エラーが発生しました')

    // 呼び出し側が判定に使う情報の保持
    this.name = 'ApiError'
    this.status = status
    this.code = body.code ?? 'error'
    this.field = body.field
  }
}

interface ApiResult<T> {
  data?: T
  error?: unknown
  response: Response
}

/**
 * 目的: openapi-fetch の結果から本文を取り出す。
 * @param result ApiResult<T> openapi-fetch の呼び出し結果
 * @returns T 応答の本文（204 など本文なしは undefined）
 * @throws ApiError エラー応答の場合
 */
export function unwrapResponse<T>(result: ApiResult<T>): T {
  // 成功応答はそのまま本文を返す
  if (result.error === undefined && result.response.ok) return result.data as T

  // エラー応答は例外に変換する
  throw new ApiError(result.response.status, (result.error ?? {}) as Partial<ErrorBody>)
}
