import type { ReactNode } from 'react'

interface Props {
  // Judul kolom. Pakai string kosong untuk kolom aksi.
  columns: string[]
  caption: string
  children: ReactNode
}

// Tabel datar: garis tipis, tanpa kartu. Isi baris (<tr>) dikirim sebagai children.
export default function Table({ columns, caption, children }: Props) {
  return (
    <div className="overflow-x-auto">
      <table className="w-full border-collapse text-left text-sm">
        <caption className="sr-only">{caption}</caption>
        <thead>
          <tr className="border-b-2 border-hema/30">
            {columns.map((c, i) => (
              <th key={i} scope="col" className="px-3 py-2 font-semibold text-ink-soft">
                {c || <span className="sr-only">Aksi</span>}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="[&_td]:px-3 [&_td]:py-2.5 [&_tr]:border-b [&_tr]:border-line [&_tr:hover]:bg-row-hover">
          {children}
        </tbody>
      </table>
    </div>
  )
}
