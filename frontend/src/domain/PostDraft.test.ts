import { describe, expect, it } from 'vitest'
import { PostDraft } from './PostDraft'

describe('PostDraft', () => {
  it('サロゲートペアを1文字として数える', () => {
    expect(new PostDraft('あ😀').countRemainingCharacters()).toBe(138)
  })

  it('140文字ちょうどなら投稿できる', () => {
    expect(new PostDraft('あ'.repeat(140)).isSubmittable()).toBe(true)
  })

  it('140文字を超えると投稿できない', () => {
    // 141文字では残りが負になり投稿できないことを確認
    const draft = new PostDraft('あ'.repeat(141))
    expect(draft.countRemainingCharacters()).toBe(-1)
    expect(draft.isSubmittable()).toBe(false)
  })

  it('空白のみは投稿できない', () => {
    expect(new PostDraft('  \n ').isSubmittable()).toBe(false)
  })
})
