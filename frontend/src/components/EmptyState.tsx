import type { ReactNode } from 'react'

interface Props {
  title: string
  description?: string
  action?: ReactNode
}

// Tampil kalau permintaan berhasil tetapi tidak ada data.
export default function EmptyState({ title, description, action }: Props) {
  return (
    <div className="rounded-ui border border-dashed border-line px-4 py-10 text-center">
      <p className="font-display text-lg font-semibold">{title}</p>
      {description && <p className="mt-1 text-sm text-ink-soft">{description}</p>}
      {action && <div className="mt-4 flex justify-center">{action}</div>}
    </div>
  )
}
