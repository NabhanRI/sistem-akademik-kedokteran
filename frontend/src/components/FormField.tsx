import type { ReactNode } from 'react'

interface Props {
  label: string
  htmlFor: string
  error?: string
  hint?: string
  children: ReactNode
}

// Label + input + pesan error per field (dari Zod atau dari backend).
// Input diberi aria-invalid dan aria-describedby oleh pemanggil lewat id `${htmlFor}-error`.
export default function FormField({ label, htmlFor, error, hint, children }: Props) {
  return (
    <div>
      <label htmlFor={htmlFor} className="mb-1 block text-sm font-semibold">
        {label}
      </label>
      {children}
      {hint && !error && <p className="mt-1 text-xs text-ink-soft">{hint}</p>}
      {error && (
        <p id={`${htmlFor}-error`} role="alert" className="mt-1 text-sm text-danger">
          {error}
        </p>
      )}
    </div>
  )
}
