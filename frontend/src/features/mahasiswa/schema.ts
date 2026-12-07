import { z } from 'zod'
import { STATUS_MAHASISWA } from '../../types/mahasiswa'

export const mahasiswaSchema = z.object({
  nim: z.string().trim().min(1, 'wajib diisi'),
  nama: z.string().trim().min(1, 'wajib diisi'),
  email: z.string().trim().min(1, 'wajib diisi').pipe(z.email('format email tidak valid')),
  // Input kosong menjadi NaN (valueAsNumber), jadi pesan "wajib" ikut tertangani di sini.
  angkatan: z.number({ error: 'wajib diisi dengan angka' }).int('harus bilangan bulat'),
  status: z.enum(STATUS_MAHASISWA, { error: 'pilih salah satu status' }),
})

// Tipe form diturunkan dari skema, jadi skema dan tipe tidak bisa berbeda.
export type MahasiswaFormValues = z.infer<typeof mahasiswaSchema>

export const mahasiswaFormFields = ['nim', 'nama', 'email', 'angkatan', 'status'] as const
