import { useEffect, useRef } from 'react'
import { btnDanger, btnSecondary } from './styles'

interface Props {
  open: boolean
  title: string
  message: string
  confirmLabel: string // nama aksi, mis. "Hapus mahasiswa"
  pending?: boolean
  error?: string | null // pesan dari server (mis. 409), ditampilkan di dalam dialog
  onConfirm: () => void
  onCancel: () => void
}

// Dialog konfirmasi untuk aksi yang tidak bisa dibatalkan.
// Memakai elemen <dialog> bawaan browser: fokus terkunci di dalam dialog,
// dan tombol Esc menutupnya.
export default function ConfirmDialog({
  open,
  title,
  message,
  confirmLabel,
  pending = false,
  error,
  onConfirm,
  onCancel,
}: Props) {
  const ref = useRef<HTMLDialogElement>(null)

  useEffect(() => {
    const dialog = ref.current
    if (!dialog) return
    if (open && !dialog.open) dialog.showModal()
    if (!open && dialog.open) dialog.close()
  }, [open])

  return (
    <dialog
      ref={ref}
      onCancel={(e) => {
        e.preventDefault()
        if (!pending) onCancel()
      }}
      aria-labelledby="confirm-title"
      className="m-auto w-[min(28rem,calc(100vw-2rem))] rounded-ui border border-line bg-white p-0 text-ink backdrop:bg-ink/40"
    >
      <div className="p-5">
        <h2 id="confirm-title" className="text-lg font-semibold">
          {title}
        </h2>
        <p className="mt-2 text-sm text-ink-soft">{message}</p>
        {error && (
          <p role="alert" className="mt-3 rounded-ui bg-danger-soft px-3 py-2 text-sm text-danger">
            {error}
          </p>
        )}
        <div className="mt-5 flex justify-end gap-2">
          <button type="button" className={btnSecondary} onClick={onCancel} disabled={pending}>
            Batal
          </button>
          <button type="button" className={btnDanger} onClick={onConfirm} disabled={pending}>
            {pending ? 'Menghapus…' : confirmLabel}
          </button>
        </div>
      </div>
    </dialog>
  )
}
