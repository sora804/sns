import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'

interface AuthCardProps {
  title: string
  switchGuide: { text: string; linkLabel: string; linkPath: string }
  children: ReactNode
}

/**
 * 目的: ログインと登録で共通の枠と、もう一方の画面への導線を表示する。
 * @param props AuthCardProps 見出し、導線、フォーム
 * @returns JSX.Element
 */
export default function AuthCard({ title, switchGuide, children }: AuthCardProps) {
  // 見出し・フォーム・導線の表示
  return (
    <div className="rounded-lg border border-gray-200 bg-white p-6">
      <h1 className="mb-4 text-xl font-bold">{title}</h1>
      {children}
      <p className="mt-4 text-sm">
        {switchGuide.text}{' '}
        <Link to={switchGuide.linkPath} className="text-sky-600 hover:underline">
          {switchGuide.linkLabel}
        </Link>
      </p>
    </div>
  )
}
