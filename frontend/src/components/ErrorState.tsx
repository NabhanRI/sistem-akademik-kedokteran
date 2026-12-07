import { btnSecondary } from './styles'

interface Props {
  message: string
  onRetry?: () => void
}

// Tampil kalau pengambilan data gagal (isError).
export default function ErrorState({ message, onRetry }: Props) {
  return (
    <div
      role="alert"
      className="rounded-ui border border-danger/30 bg-danger-soft px-4 py-5"
    >
      <p className="font-semibold text-danger">Data tidak bisa dimuat</p>
      <p className="mt-1 text-sm text-ink">{message}</p>
      {onRetry && (
        <button type="button" onClick={onRetry} className={`${btnSecondary} mt-3`}>
          Coba lagi
        </button>
      )}
    </div>
  )
}
