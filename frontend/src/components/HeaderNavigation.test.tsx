import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { guestReply, loggedInReply, renderWithProviders, stubApi } from '../test/helpers'
import HeaderNavigation from './HeaderNavigation'

describe('HeaderNavigation', () => {
  it('未ログインならログインと新規登録を表示する', () => {
    // 未ログインで描画
    stubApi({ 'GET /auth/me': guestReply })
    renderWithProviders(<HeaderNavigation />)

    // 2つのリンクを確認
    expect(screen.getByRole('link', { name: 'ログイン' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: '新規登録' })).toBeInTheDocument()
  })

  it.each([
    { name: '成功', reply: { status: 204 } },
    { name: '失敗', reply: { status: 500 } },
  ])('ログアウトが$nameしてもログイン画面へ移動する', async ({ reply }) => {
    // ログイン状態で描画
    stubApi({ 'GET /auth/me': loggedInReply, 'POST /auth/logout': reply })
    renderWithProviders(<HeaderNavigation />)

    // ログアウトして移動先を確認
    await userEvent.click(await screen.findByRole('button', { name: 'ログアウト' }))
    await waitFor(() => expect(screen.getByTestId('path')).toHaveTextContent('/login'))
  })
})
