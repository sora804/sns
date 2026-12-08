import { act, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { mountApplication } from './mountApplication'
import { guestReply, stubApi } from './test/helpers'

describe('mountApplication', () => {
  it('指定の要素にアプリを描画する', async () => {
    stubApi({ 'GET /auth/me': guestReply })
    const container = document.body.appendChild(document.createElement('div'))
    const root = await act(async () => mountApplication(container))
    expect(await screen.findByRole('link', { name: 'SNS' })).toBeInTheDocument()
    act(() => root.unmount())
    container.remove()
  })

  it('描画先が無ければ例外を投げる', () => {
    expect(() => mountApplication(null)).toThrow('描画先の要素が見つかりません')
  })
})
