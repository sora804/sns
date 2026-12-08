import type { InputHTMLAttributes } from 'react'

type FormFieldProps = { label: string; hint?: string } & InputHTMLAttributes<HTMLInputElement>

/**
 * 目的: ラベルと補足を持つ入力欄を表示する。
 * @param props FormFieldProps ラベル、補足、input の属性
 * @returns JSX.Element
 */
export default function FormField({ label, hint, ...inputAttributes }: FormFieldProps) {
  // ラベル・入力欄・補足の表示
  return (
    <label className="block">
      <span className="text-sm font-medium">{label}</span>
      <input {...inputAttributes} className="mt-1 w-full rounded border border-gray-300 p-2 focus:border-sky-500 focus:outline-none" />
      {hint && <span className="text-xs text-gray-500">{hint}</span>}
    </label>
  )
}
