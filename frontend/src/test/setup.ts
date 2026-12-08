import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/react'
import { afterEach, vi } from 'vitest'

afterEach(() => {
  // テスト間で描画とモックを持ち越さない
  cleanup()
  vi.restoreAllMocks()
})
