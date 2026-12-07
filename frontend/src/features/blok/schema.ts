import { z } from 'zod'
import { JENIS_KOMPONEN } from '../../types/blok'

// Total bobot sengaja tidak dicek di sini: aturan F-02 dijaga backend (422).
export const blokSchema = z.object({
  kode: z.string().trim().min(1, 'wajib diisi'),
  nama: z.string().trim().min(1, 'wajib diisi'),
  sks: z.number({ error: 'wajib diisi dengan angka' }).int('harus bilangan bulat'),
  semester: z.number({ error: 'wajib diisi dengan angka' }).int('harus bilangan bulat'),
  komponen: z.array(
    z.object({
      jenis: z.enum(JENIS_KOMPONEN, { error: 'pilih jenis' }),
      bobot: z.number({ error: 'isi angka' }).int('bulat'),
      wajib: z.boolean(),
      nilai_minimum: z.number({ error: 'isi angka' }).int('bulat'),
    }),
  ),
  prasyarat_ids: z.array(z.number()),
  dosen_ids: z.array(z.number()),
})

export type BlokFormValues = z.infer<typeof blokSchema>

export const blokFormFields = [
  'kode',
  'nama',
  'sks',
  'semester',
  'komponen',
  'prasyarat_ids',
  'dosen_ids',
] as const
