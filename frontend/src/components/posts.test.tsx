import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { guestReply, loggedInReply, renderWithProviders, samplePost, stubApi } from '../test/helpers'
import PostCard from './PostCard'
import PostForm from './PostForm'

describe('PostForm', () => {
  it('投稿に成功すると入力欄が空になる', async () => {
    // 投稿が成功する状態で描画
    const requestLog = stubApi({ 'POST /posts': { status: 201, body: samplePost } })
    renderWithProviders(<PostForm />)

    // 入力して投稿
    await userEvent.type(screen.getByLabelText('投稿本文'), 'はじめまして')
    await userEvent.click(screen.getByRole('button', { name: '投稿する' }))

    // 入力欄が空になり、本文が送られたことを確認
    await waitFor(() => expect(screen.getByLabelText('投稿本文')).toHaveValue(''))
    expect(requestLog).toHaveBeenCalledWith('POST /posts', { body: { body: 'はじめまして' } })
  })

  it('投稿に失敗するとエラーを表示し、本文を残す', async () => {
    // 投稿が失敗する状態で描画
    stubApi({ 'POST /posts': { status: 500, body: { message: '投稿できませんでした' } } })
    renderWithProviders(<PostForm />)

    // 入力して投稿
    await userEvent.type(screen.getByLabelText('投稿本文'), '本文')
    await userEvent.click(screen.getByRole('button', { name: '投稿する' }))

    // エラー表示と本文の保持を確認
    expect(await screen.findByRole('alert')).toHaveTextContent('投稿できませんでした')
    expect(screen.getByLabelText('投稿本文')).toHaveValue('本文')
  })

  it('空のときは投稿できない', () => {
    // 未入力では押せず、残りが140文字であることを確認
    renderWithProviders(<PostForm />)
    expect(screen.getByRole('button', { name: '投稿する' })).toBeDisabled()
    expect(screen.getByTestId('remaining')).toHaveTextContent('140')
  })
})

describe('PostCard', () => {
  it('本文のHTMLは実行されず、文字として表示される', () => {
    // HTML を含む本文で描画
    stubApi({ 'GET /auth/me': guestReply })
    const { container } = renderWithProviders(<PostCard post={{ ...samplePost, body: '<script>alert(1)</script>' }} />)

    // 文字として表示され、要素は作られないことを確認
    expect(screen.getByText('<script>alert(1)</script>')).toBeInTheDocument()
    expect(container.querySelector('script')).toBeNull()
  })

  it('他人の投稿には削除ボタンを出さない', async () => {
    // 他人の投稿を描画
    stubApi({ 'GET /auth/me': loggedInReply })
    renderWithProviders(<PostCard post={{ ...samplePost, authorHandle: 'bob' }} />)

    // ログイン確認後も削除ボタンが無いことを確認
    await waitFor(() => expect(screen.getByRole('button', { name: 'いいねする' })).toBeEnabled())
    expect(screen.queryByRole('button', { name: '削除' })).toBeNull()
  })

  it('未ログインではいいねできない', () => {
    // 未ログインで描画してボタンが無効であることを確認
    stubApi({ 'GET /auth/me': guestReply })
    renderWithProviders(<PostCard post={samplePost} />)
    expect(screen.getByRole('button', { name: 'いいねする' })).toBeDisabled()
  })

  it.each([
    { likedByMe: false, label: 'いいねする', request: 'PUT /posts/{id}/like' },
    { likedByMe: true, label: 'いいねを取り消す', request: 'DELETE /posts/{id}/like' },
  ])('「$label」を押すと $request を送る', async ({ likedByMe, label, request }) => {
    // ログイン状態で描画
    const requestLog = stubApi({ 'GET /auth/me': loggedInReply, [request]: { status: 204 } })
    renderWithProviders(<PostCard post={{ ...samplePost, likedByMe }} />)

    // 押して送信内容を確認
    await waitFor(() => expect(screen.getByRole('button', { name: label })).toBeEnabled())
    await userEvent.click(screen.getByRole('button', { name: label }))
    await waitFor(() => expect(requestLog).toHaveBeenCalledWith(request, expect.anything()))
  })

  it.each([
    { isConfirmed: true, expectedCount: 1 },
    { isConfirmed: false, expectedCount: 0 },
  ])('削除の確認が $isConfirmed なら削除リクエストは $expectedCount 回', async ({ isConfirmed, expectedCount }) => {
    // 確認ダイアログの結果を差し替えて描画
    const requestLog = stubApi({ 'GET /auth/me': loggedInReply, 'DELETE /posts/{id}': { status: 204 } })
    vi.spyOn(window, 'confirm').mockReturnValue(isConfirmed)
    renderWithProviders(<PostCard post={samplePost} />)

    // 削除を押して送信回数を確認
    await userEvent.click(await screen.findByRole('button', { name: '削除' }))
    const deleteCalls = requestLog.mock.calls.filter(([key]) => key === 'DELETE /posts/{id}')
    expect(deleteCalls).toHaveLength(expectedCount)
  })
})
