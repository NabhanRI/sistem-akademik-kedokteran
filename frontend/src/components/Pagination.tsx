import { btnSecondary } from './styles'

interface Props {
  page: number
  pageSize: number
  total: number
  onChange: (page: number) => void
}

export default function Pagination({ page, pageSize, total, onChange }: Props) {
  if (total === 0) return null

  const totalPages = Math.max(1, Math.ceil(total / pageSize))
  const from = (page - 1) * pageSize + 1
  const to = Math.min(page * pageSize, total)

  return (
    <nav aria-label="Halaman" className="flex flex-wrap items-center justify-between gap-3 pt-4">
      <p className="text-sm text-ink-soft">
        Menampilkan {from}–{to} dari {total}
      </p>
      <div className="flex items-center gap-2">
        <button
          type="button"
          className={btnSecondary}
          disabled={page <= 1}
          onClick={() => onChange(page - 1)}
        >
          Sebelumnya
        </button>
        <span className="px-1 text-sm">
          Halaman {page} dari {totalPages}
        </span>
        <button
          type="button"
          className={btnSecondary}
          disabled={page >= totalPages}
          onClick={() => onChange(page + 1)}
        >
          Berikutnya
        </button>
      </div>
    </nav>
  )
}
