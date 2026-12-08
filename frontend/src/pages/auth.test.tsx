import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { guestReply, loggedInReply, renderWithProviders, stubApi } from '../test/helpers'
import LoginPage from './LoginPage'
import RegisterPage from './RegisterPage'

/**
 * 目的: ログインフォームに入力して送信する。
 * @returns Promise<void>
 */
async function submitLoginForm() {
  // 入力と送信
  await userEvent.type(screen.getByLabelText('メールアドレス'), 'alice@example.com')
  await userEvent.type(screen.getByLabelText('パスワード'), 'password123')
  await userEvent.click(screen.getByRole('button', { name: 'ログイン' }))
}

/**
 * 目的: 登録フォームに入力して送信する。
 * @returns Promise<void>
 */
async function submitRegisterForm() {
  // 入力と送信（補足文がラベルに含まれるため前方一致で探す）
  await userEvent.type(screen.getByLabelText(/^ユーザーID/), 'alice')
  await userEvent.type(screen.getByLabelText('表示名'), 'アリス')
  await userEvent.type(screen.getByLabelText('メールアドレス'), 'alice@example.com')
  await userEvent.type(screen.getByLabelText(/^パスワード/), 'password123')
  await userEvent.click(screen.getByRole('button', { name: '登録する' }))
}

describe('LoginPage', () => {
  it('ログインに成功するとホームへ移動する', async () => {
    stubApi({ 'GET /auth/me': guestReply, 'POST /auth/login': { body: {} } })
    renderWithProviders(<LoginPage />, { path: '/login', pattern: '/login' })
    await submitLoginForm()
    await waitFor(() => expect(screen.getByTestId('path').textContent).toBe('/'))
  })

  it('ログインに失敗するとエラーを表示する', async () => {
    stubApi({ 'GET /auth/me': guestReply, 'POST /auth/login': { status: 401, body: { message: '認証に失敗しました' } } })
    renderWithProviders(<LoginPage />, { path: '/login', pattern: '/login' })
    await submitLoginForm()
    expect(await screen.findByRole('alert')).toHaveTextContent('認証に失敗しました')
  })

  it('ログイン済みならホームへ送る', async () => {
    stubApi({ 'GET /auth/me': loggedInReply })
    renderWithProviders(<LoginPage />, { path: '/login', pattern: '/login' })
    await waitFor(() => expect(screen.getByTestId('path').textContent).toBe('/'))
  })
})

describe('RegisterPage', () => {
  it('登録後に続けてログインし、ホームへ移動する', async () => {
    const requestLog = stubApi({
      'GET /auth/me': guestReply,
      'POST /auth/register': { status: 201, body: {} },
      'POST /auth/login': { body: {} },
    })
    renderWithProviders(<RegisterPage />, { path: '/register', pattern: '/register' })
    await submitRegisterForm()
    await waitFor(() => expect(screen.getByTestId('path').textContent).toBe('/'))
    expect(requestLog).toHaveBeenCalledWith('POST /auth/login', {
      body: { email: 'alice@example.com', password: 'password123' },
    })
  })

  it('登録に失敗するとログインせずエラーを表示する', async () => {
    const requestLog = stubApi({
      'GET /auth/me': guestReply,
      'POST /auth/register': { status: 409, body: { message: '使用済みです' } },
    })
    renderWithProviders(<RegisterPage />, { path: '/register', pattern: '/register' })
    await submitRegisterForm()
    expect(await screen.findByRole('alert')).toHaveTextContent('使用済みです')
    expect(requestLog).not.toHaveBeenCalledWith('POST /auth/login', expect.anything())
  })
})
