// Cermin dto.MahasiswaResponse dan dto.MahasiswaRequest di backend.

export const STATUS_MAHASISWA = ['aktif', 'cuti', 'lulus', 'dropout'] as const
export type StatusMahasiswa = (typeof STATUS_MAHASISWA)[number]

export interface Mahasiswa {
  id: number
  nim: string
  nama: string
  email: string
  angkatan: number
  status: StatusMahasiswa
  created_at: string
  updated_at: string
}

export interface MahasiswaInput {
  nim: string
  nama: string
  email: string
  angkatan: number
  status: StatusMahasiswa
}

export interface MahasiswaFilter {
  status: StatusMahasiswa | ''
  angkatan: string
}
