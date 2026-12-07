// Cermin dto.BlokResponse, BlokDetailResponse, dan BlokRequest di backend.

export const JENIS_KOMPONEN = ['MCQ', 'PBL', 'SKILLS_LAB', 'OSCE'] as const
export type JenisKomponen = (typeof JENIS_KOMPONEN)[number]

// Total bobot semua komponen dalam satu blok harus tepat ini (F-02).
export const TOTAL_BOBOT = 100

// Default A-04. Backend mengisi sendiri kalau tidak dikirim,
// frontend memakai nilai yang sama supaya yang tampil di form sesuai.
export const NILAI_MINIMUM_DEFAULT = 60
export const NILAI_MINIMUM_OSCE = 70

// Item di daftar /blok (tanpa relasi).
export interface Blok {
  id: number
  kode: string
  nama: string
  sks: number
  semester: number
  created_at: string
  updated_at: string
}

export interface Komponen {
  id: number
  jenis: JenisKomponen
  bobot: number
  wajib: boolean
  nilai_minimum: number
}

export interface BlokRingkas {
  id: number
  kode: string
  nama: string
}

export interface DosenRingkas {
  id: number
  nidn: string
  nama: string
}

// Detail /blok/:id, juga respons POST dan PUT.
export interface BlokDetail extends Blok {
  komponen: Komponen[]
  prasyarat: BlokRingkas[]
  dosen: DosenRingkas[]
}

export interface KomponenInput {
  jenis: JenisKomponen
  bobot: number
  wajib: boolean
  nilai_minimum: number
}

export interface BlokInput {
  kode: string
  nama: string
  sks: number
  semester: number
  komponen: KomponenInput[]
  prasyarat_ids: number[]
  dosen_ids: number[]
}

export interface BlokFilter {
  semester: string
}
