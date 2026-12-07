import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../api/client'
import type { ItemResponse, ListParams, ListResponse } from '../../types/api'
import type { Blok, BlokDetail, BlokFilter, BlokInput } from '../../types/blok'
import type { Dosen } from '../../types/dosen'

export const blokKey = ['blok'] as const

export function useBlokList(params: ListParams, filter: BlokFilter) {
  return useQuery({
    queryKey: [...blokKey, 'list', params, filter],
    queryFn: async () => {
      const res = await api.get<ListResponse<Blok>>('/blok', {
        params: {
          page: params.page,
          page_size: params.page_size,
          q: params.q || undefined,
          semester: filter.semester || undefined,
        },
      })
      return res.data
    },
    placeholderData: keepPreviousData,
  })
}

export function useBlok(id: number) {
  return useQuery({
    queryKey: [...blokKey, 'detail', id],
    queryFn: async () => {
      const res = await api.get<ItemResponse<BlokDetail>>(`/blok/${id}`)
      return res.data.data
    },
    enabled: Number.isInteger(id) && id > 0,
  })
}

// Semua blok untuk pilihan prasyarat (data seed hanya 9, cukup satu request).
export function useBlokOptions() {
  return useQuery({
    queryKey: [...blokKey, 'options'],
    queryFn: async () => {
      const res = await api.get<ListResponse<Blok>>('/blok', { params: { page_size: 100 } })
      return res.data.data
    },
  })
}

// Semua dosen untuk pilihan dosen pengampu.
export function useDosenOptions() {
  return useQuery({
    queryKey: ['dosen', 'options'],
    queryFn: async () => {
      const res = await api.get<ListResponse<Dosen>>('/dosen', { params: { page_size: 100 } })
      return res.data.data
    },
  })
}

export function useCreateBlok() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (input: BlokInput) => {
      const res = await api.post<ItemResponse<BlokDetail>>('/blok', input)
      return res.data.data
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: blokKey }),
  })
}

export function useUpdateBlok(id: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (input: BlokInput) => {
      const res = await api.put<ItemResponse<BlokDetail>>(`/blok/${id}`, input)
      return res.data.data
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: blokKey }),
  })
}

export function useDeleteBlok() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => api.delete(`/blok/${id}`),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: blokKey }),
  })
}
