interface Option {
  id: number
  label: string
}

interface Props {
  legend: string
  options: Option[]
  value: number[]
  onChange: (value: number[]) => void
  error?: string
  emptyText?: string
}

// Kumpulan checkbox yang nilainya daftar id.
// Centang id 2 dan 5 → value [2, 5]
export default function CheckboxGroup({ legend, options, value, onChange, error, emptyText }: Props) {
  function toggle(id: number) {
    onChange(value.includes(id) ? value.filter((v) => v !== id) : [...value, id])
  }

  return (
    <fieldset>
      <legend className="mb-1 text-sm font-semibold">{legend}</legend>
      {options.length === 0 ? (
        <p className="text-sm text-ink-soft">{emptyText ?? 'Tidak ada pilihan.'}</p>
      ) : (
        <div className="grid gap-x-4 gap-y-1 sm:grid-cols-2">
          {options.map((o) => (
            <label key={o.id} className="flex cursor-pointer items-center gap-2 py-1 text-sm">
              <input
                type="checkbox"
                className="size-4 accent-hema"
                checked={value.includes(o.id)}
                onChange={() => toggle(o.id)}
              />
              {o.label}
            </label>
          ))}
        </div>
      )}
      {error && (
        <p role="alert" className="mt-1 text-sm text-danger">
          {error}
        </p>
      )}
    </fieldset>
  )
}
