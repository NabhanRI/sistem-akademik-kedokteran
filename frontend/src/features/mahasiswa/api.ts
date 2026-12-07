import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../api/client'
import type { ItemResponse, ListParams, ListResponse } from '../../types/api'
import type { Mahasiswa, MahasiswaFilter, MahasiswaInput } from '../../types/mahasiswa'

export const mahasiswaKey = ['mahasiswa'] as const

export function useMahasiswaList(params: ListParams, filter: MahasiswaFilter) {
  return useQuery({
    queryKey: [...mahasiswaKey, 'list', params, filter],
    queryFn: async () => {
      const res = await api.get<ListResponse<Mahasiswa>>('/mahasiswa', {
        // Nilai kosong dibuang supaya tidak ikut ke query string.
        params: {
          page: params.page,
          page_size: params.page_size,
          q: params.q || undefined,
          status: filter.status || undefined,
          angkatan: filter.angkatan || undefined,
        },
      })
      return res.data
    },
    // Saat pindah halaman, tabel lama tetap tampil sampai data baru siap.
    placeholderData: keepPreviousData,
  })
}

export function useMahasiswa(id: number) {
  return useQuery({
    queryKey: [...mahasiswaKey, 'detail', id],
    queryFn: async () => {
      const res = await api.get<ItemResponse<Mahasiswa>>(`/mahasiswa/${id}`)
      return res.data.data
    },
    enabled: Number.isInteger(id) && id > 0,
  })
}

export function useCreateMahasiswa() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (input: MahasiswaInput) => {
      const res = await api.post<ItemResponse<Mahasiswa>>('/mahasiswa', input)
      return res.data.data
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: mahasiswaKey }),
  })
}

export function useUpdateMahasiswa(id: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (input: MahasiswaInput) => {
      const res = await api.put<ItemResponse<Mahasiswa>>(`/mahasiswa/${id}`, input)
      return res.data.data
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: mahasiswaKey }),
  })
}

export function useDeleteMahasiswa() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => api.delete(`/mahasiswa/${id}`),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: mahasiswaKey }),
  })
}
