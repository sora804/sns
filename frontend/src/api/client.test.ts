import { describe, expect, it } from 'vitest'
import { ApiError, unwrapResponse } from './client'

describe('unwrapResponse', () => {
  it('成功応答は本文を返す', () => {
    expect(unwrapResponse({ data: 'ok', response: new Response(null, { status: 200 }) })).toBe('ok')
  })

  it('204 など本文が無い成功は undefined を返す', () => {
    expect(unwrapResponse({ response: new Response(null, { status: 204 }) })).toBeUndefined()
  })

  it('エラー応答は内容を持つ ApiError にする', () => {
    // エラー応答を用意
    const result = {
      error: { code: 'validation_error', message: '入力が正しくありません', field: 'body' },
      response: new Response(null, { status: 400 }),
    }

    // ApiError の型と内容を確認
    expect(() => unwrapResponse(result)).toThrow(ApiError)
    expect(() => unwrapResponse(result)).toThrow(
      expect.objectContaining({ status: 400, code: 'validation_error', field: 'body' }),
    )
  })

  it('本文の無いエラー応答は既定値を使う', () => {
    // 状態コードだけから既定値が入ることを確認
    expect(() => unwrapResponse({ response: new Response(null, { status: 500 }) })).toThrow(
      expect.objectContaining({ status: 500, code: 'error', message: 'エラーが発生しました' }),
    )
  })
})
