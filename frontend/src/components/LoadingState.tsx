interface Props {
  label?: string
}

// Tampil selama data pertama kali diambil (isPending).
export default function LoadingState({ label = 'Memuat data' }: Props) {
  return (
    <div role="status" aria-live="polite" className="space-y-2 py-4">
      <span className="sr-only">{label}</span>
      {[0, 1, 2, 3, 4].map((i) => (
        <div
          key={i}
          aria-hidden="true"
          className="h-9 animate-pulse rounded-ui bg-hema-soft motion-reduce:animate-none"
        />
      ))}
    </div>
  )
}
