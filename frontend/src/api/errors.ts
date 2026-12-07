import { isAxiosError } from 'axios'
import type { FieldValues, Path, UseFormSetError } from 'react-hook-form'
import type { ApiErrorBody } from '../types/api'

export interface ParsedError {
  status: number | null // null = server tidak merespons
  code: string
  message: string
  fields: Record<string, string>
}

const NETWORK_MESSAGE = 'Tidak bisa terhubung ke server. Periksa koneksi, lalu coba lagi.'
const UNKNOWN_MESSAGE = 'Terjadi kesalahan. Coba lagi.'

// Error apa pun → bentuk seragam untuk UI.
// 409 → { status: 409, message: "data mahasiswa sudah ada", fields: { nim: "sudah dipakai" } }
export function parseApiError(err: unknown): ParsedError {
  if (isAxiosError<ApiErrorBody>(err)) {
    if (!err.response) {
      return { status: null, code: 'NETWORK_ERROR', message: NETWORK_MESSAGE, fields: {} }
    }
    const body = err.response.data?.error
    return {
      status: err.response.status,
      code: body?.code ?? 'UNKNOWN',
      message: body?.message ?? UNKNOWN_MESSAGE,
      fields: body?.fields ?? {},
    }
  }
  return { status: null, code: 'UNKNOWN', message: UNKNOWN_MESSAGE, fields: {} }
}

// Key backend → path React Hook Form.
// "komponen[1].bobot" → "komponen.1.bobot"
export function toFormPath(key: string): string {
  return key.replace(/\[(\d+)\]/g, '.$1')
}

// Tempel error backend ke field form. Mengembalikan yang tidak punya field.
// { nim: "sudah dipakai" } → pesan tampil di bawah input NIM
export function applyFieldErrors<T extends FieldValues>(
  setError: UseFormSetError<T>,
  fields: Record<string, string>,
  knownFields: readonly string[],
): string[] {
  const unplaced: string[] = []
  for (const [key, message] of Object.entries(fields)) {
    const path = toFormPath(key)
    const root = path.split('.')[0]
    if (knownFields.includes(root)) {
      setError(path as Path<T>, { type: 'server', message })
    } else {
      unplaced.push(`${key}: ${message}`)
    }
  }
  return unplaced
}
