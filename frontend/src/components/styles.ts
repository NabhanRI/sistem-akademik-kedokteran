// Kelas Tailwind yang dipakai bersama, supaya tombol dan input seragam
// dan perubahan tampilan cukup dilakukan di satu tempat.

const buttonBase =
  'inline-flex items-center justify-center gap-2 rounded-ui px-3.5 py-2 text-sm font-semibold transition-colors disabled:cursor-not-allowed disabled:opacity-50'

export const btnPrimary = `${buttonBase} bg-hema text-white hover:bg-hema-dark`
export const btnSecondary = `${buttonBase} border border-line bg-white text-ink hover:bg-hema-soft`
export const btnDanger = `${buttonBase} bg-danger text-white hover:opacity-90`
// Tombol kecil untuk aksi di baris tabel
const buttonSmall =
  'inline-flex items-center rounded-ui border px-2.5 py-1 text-xs font-semibold transition-colors'
export const btnSmall = `${buttonSmall} border-hema/30 bg-white text-hema hover:bg-hema-soft`
export const btnSmallDanger = `${buttonSmall} border-danger/30 bg-white text-danger hover:bg-danger-soft`

export const inputClass =
  'w-full rounded-ui border border-line bg-white px-3 py-2 text-sm placeholder:text-ink-soft/60 disabled:bg-slide aria-[invalid=true]:border-danger'
