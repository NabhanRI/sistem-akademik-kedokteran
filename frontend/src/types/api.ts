// Bentuk umum respons API. Cermin dari dto.Meta dan apperror di backend.

export interface Meta {
  page: number
  page_size: number
  total: number
}

// Respons list: { data: [...], meta: {...} }
export interface ListResponse<T> {
  data: T[]
  meta: Meta
}

// Respons satu data: { data: {...} }
export interface ItemResponse<T> {
  data: T
}

// Body error: { error: { code, message, fields } }
export interface ApiErrorBody {
  error: {
    code: string
    message: string
    fields?: Record<string, string>
  }
}

// Parameter umum untuk semua halaman daftar.
export interface ListParams {
  page: number
  page_size: number
  q: string
}
