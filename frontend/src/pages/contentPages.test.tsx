import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { guestReply, loggedInReply, renderWithProviders, samplePost, sampleProfile, stubApi } from '../test/helpers'
import HomePage from './HomePage'
import PostPage from './PostPage'
import ProfilePage from './ProfilePage'

const emptyPageReply = { body: { items: [], nextCursor: null } }

describe('HomePage', () => {
  it('「もっと見る」でカーソルの次のページを追加する', async () => {
    // カーソルで応答が変わる2ページ分を用意
    const olderPost = { ...samplePost, id: 2, body: '前の投稿' }
    stubApi({
      'GET /auth/me': loggedInReply,
      'GET /timeline/home': (options) =>
        options?.params?.query?.cursor === 'next'
          ? { body: { items: [olderPost], nextCursor: null } }
          : { body: { items: [samplePost], nextCursor: 'next' } },
    })

    // 次のページを読み込む
    renderWithProviders(<HomePage />)
    await userEvent.click(await screen.findByRole('button', { name: 'もっと見る' }))

    // 両ページの表示とボタンの消失を確認
    expect(await screen.findByText('前の投稿')).toBeInTheDocument()
    expect(screen.getByText('こんにちは')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'もっと見る' })).toBeNull()
  })

  it('投稿が無ければ案内を表示する', async () => {
    // 空のタイムラインを描画して案内を確認
    stubApi({ 'GET /auth/me': loggedInReply, 'GET /timeline/home': emptyPageReply })
    renderWithProviders(<HomePage />)
    expect(await screen.findByText(/まだ投稿がありません/)).toBeInTheDocument()
  })

  it('タイムラインの取得に失敗するとエラーを表示する', async () => {
    // 取得が失敗する状態で描画してエラーを確認
    stubApi({ 'GET /auth/me': loggedInReply, 'GET /timeline/home': { status: 500, body: { message: '取得失敗' } } })
    renderWithProviders(<HomePage />)
    expect(await screen.findByRole('alert')).toHaveTextContent('取得失敗')
  })

  it('未ログインならログイン画面へ送る', async () => {
    // 未ログインで描画して移動先を確認
    stubApi({ 'GET /auth/me': guestReply })
    renderWithProviders(<HomePage />, { path: '/', pattern: '/' })
    await waitFor(() => expect(screen.getByTestId('path')).toHaveTextContent('/login'))
  })
})

describe('HomePage の取得順', () => {
  it('ユーザー確認の完了を待たずにタイムラインを取得し始める', () => {
    // 描画直後、読み込み中でも取得が始まっていることを確認
    const requestLog = stubApi({ 'GET /auth/me': loggedInReply, 'GET /timeline/home': emptyPageReply })
    renderWithProviders(<HomePage />)
    expect(screen.getByText('読み込み中…')).toBeInTheDocument()
    expect(requestLog).toHaveBeenCalledWith('GET /timeline/home', expect.anything())
  })
})

describe('ProfilePage', () => {
  const route = { path: '/users/bob', pattern: '/users/:handle' }

  it.each([
    { isFollowing: false, label: 'フォローする', request: 'PUT /users/{handle}/follow' },
    { isFollowing: true, label: 'フォロー中', request: 'DELETE /users/{handle}/follow' },
  ])('「$label」を押すと $request を送る', async ({ isFollowing, label, request }) => {
    // フォロー状態を指定して描画
    const requestLog = stubApi({
      'GET /auth/me': loggedInReply,
      'GET /users/{handle}': { body: { ...sampleProfile, isFollowing } },
      'GET /users/{handle}/posts': emptyPageReply,
      [request]: { status: 204 },
    })
    renderWithProviders(<ProfilePage />, route)

    // 押して送信内容を確認
    await userEvent.click(await screen.findByRole('button', { name: label }))
    await waitFor(() => expect(requestLog).toHaveBeenCalledWith(request, expect.anything()))
  })

  it('未ログインではフォローボタンを出さない', async () => {
    // 未ログインで描画
    stubApi({
      'GET /auth/me': guestReply,
      'GET /users/{handle}': { body: sampleProfile },
      'GET /users/{handle}/posts': emptyPageReply,
    })
    renderWithProviders(<ProfilePage />, route)

    // プロフィールは表示し、ボタンは出さないことを確認
    expect(await screen.findByRole('heading', { name: 'ボブ' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'フォローする' })).toBeNull()
  })

  it('存在しないユーザーは「見つかりません」を表示する', async () => {
    // 応答を定義しないユーザー（404）を描画して確認
    stubApi({ 'GET /auth/me': guestReply })
    renderWithProviders(<ProfilePage />, route)
    expect(await screen.findByText('ページが見つかりません')).toBeInTheDocument()
  })
})

describe('PostPage', () => {
  const pattern = '/posts/:id'

  it('投稿を表示する', async () => {
    // 投稿を描画して本文を確認
    stubApi({ 'GET /auth/me': guestReply, 'GET /posts/{id}': { body: samplePost } })
    renderWithProviders(<PostPage />, { path: '/posts/1', pattern })
    expect(await screen.findByText('こんにちは')).toBeInTheDocument()
  })

  it('存在しない投稿は「見つかりません」を表示する', async () => {
    // 応答を定義しない投稿（404）を描画して確認
    stubApi({ 'GET /auth/me': guestReply })
    renderWithProviders(<PostPage />, { path: '/posts/999', pattern })
    expect(await screen.findByText('ページが見つかりません')).toBeInTheDocument()
  })

  it.each(['abc', '0', '-1', '1.5'])('不正なID %s は API に問い合わせない', (invalidId) => {
    // 不正な ID で描画し、問い合わせが無いことを確認
    const requestLog = stubApi({})
    renderWithProviders(<PostPage />, { path: `/posts/${invalidId}`, pattern })
    expect(screen.getByText('ページが見つかりません')).toBeInTheDocument()
    expect(requestLog).not.toHaveBeenCalled()
  })
})
