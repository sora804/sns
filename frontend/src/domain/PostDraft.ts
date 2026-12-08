/** 作成中の投稿本文と、その文字数ルール。 */
export class PostDraft {
  static readonly MAX_LENGTH = 140
  readonly body: string

  /**
   * 目的: 入力中の本文を保持する。
   * @param body string 本文
   */
  constructor(body: string) {
    // 本文の保持
    this.body = body
  }

  /**
   * 目的: 入力できる残り文字数を数える。サーバーと同じくサロゲートペアは1文字。
   * @returns number 残り文字数（超過時は負）
   */
  countRemainingCharacters(): number {
    // コードポイント単位で数える
    return PostDraft.MAX_LENGTH - [...this.body].length
  }

  /**
   * 目的: 投稿できる本文か判定する。
   * @returns boolean 空白のみでなく、上限以内なら true
   */
  isSubmittable(): boolean {
    // 空でないことと上限以内であることの確認
    return this.body.trim() !== '' && this.countRemainingCharacters() >= 0
  }
}
