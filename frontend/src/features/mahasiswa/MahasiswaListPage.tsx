import { useState } from 'react'
import { Link } from 'react-router-dom'
import { parseApiError } from '../../api/errors'
import ConfirmDialog from '../../components/ConfirmDialog'
import EmptyState from '../../components/EmptyState'
import ErrorState from '../../components/ErrorState'
import LoadingState from '../../components/LoadingState'
import Pagination from '../../components/Pagination'
import Table from '../../components/Table'
import {
  btnPrimary,
  btnSecondary,
  btnSmall,
  btnSmallDanger,
  inputClass,
} from '../../components/styles'
import { useDebouncedValue } from '../../hooks/useDebouncedValue'
import { STATUS_MAHASISWA } from '../../types/mahasiswa'
import type { Mahasiswa, MahasiswaFilter, StatusMahasiswa } from '../../types/mahasiswa'
import { useDeleteMahasiswa, useMahasiswaList } from './api'

const PAGE_SIZE = 10

const statusStyle: Record<StatusMahasiswa, string> = {
  aktif: 'bg-ok-soft text-ok',
  cuti: 'bg-eosin-soft text-ink',
  lulus: 'bg-hema-soft text-hema',
  dropout: 'bg-danger-soft text-danger',
}

function StatusBadge({ status }: { status: StatusMahasiswa }) {
  return (
    <span className={`rounded-ui px-2 py-0.5 text-xs font-semibold ${statusStyle[status]}`}>
      {status}
    </span>
  )
}

export default function MahasiswaListPage() {
  const [search, setSearch] = useState('')
  const [filter, setFilter] = useState<MahasiswaFilter>({ status: '', angkatan: '' })
  const [page, setPage] = useState(1)
  const [target, setTarget] = useState<Mahasiswa | null>(null)

  const debouncedSearch = useDebouncedValue(search)
  const debouncedAngkatan = useDebouncedValue(filter.angkatan)

  const { data, isPending, isError, error, refetch, isPlaceholderData } = useMahasiswaList(
    { page, page_size: PAGE_SIZE, q: debouncedSearch.trim() },
    { status: filter.status, angkatan: debouncedAngkatan },
  )
  const remove = useDeleteMahasiswa()

  const hasFilter = search.trim() !== '' || filter.status !== '' || filter.angkatan !== ''

  function resetFilters() {
    setSearch('')
    setFilter({ status: '', angkatan: '' })
    setPage(1)
  }

  function closeDialog() {
    setTarget(null)
    remove.reset()
  }

  function confirmDelete() {
    if (!target) return
    remove.mutate(target.id, {
      onSuccess: () => {
        // Kalau yang dihapus satu-satunya baris di halaman ini, mundur satu halaman.
        if (data && data.data.length === 1 && page > 1) setPage(page - 1)
        closeDialog()
      },
    })
  }

  return (
    <section>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-2xl font-semibold">Mahasiswa</h1>
        <Link to="/mahasiswa/baru" className={btnPrimary}>
          Tambah mahasiswa
        </Link>
      </div>

      <form
        role="search"
        onSubmit={(e) => e.preventDefault()}
        className="mt-5 grid gap-3 sm:grid-cols-[1fr_9rem_9rem]"
      >
        <div>
          <label htmlFor="cari" className="mb-1 block text-sm font-semibold">
            Cari
          </label>
          <input
            id="cari"
            type="search"
            className={inputClass}
            placeholder="NIM, nama, atau email"
            value={search}
            onChange={(e) => {
              setSearch(e.target.value)
              setPage(1)
            }}
          />
        </div>
        <div>
          <label htmlFor="filter-status" className="mb-1 block text-sm font-semibold">
            Status
          </label>
          <select
            id="filter-status"
            className={inputClass}
            value={filter.status}
            onChange={(e) => {
              setFilter({ ...filter, status: e.target.value as MahasiswaFilter['status'] })
              setPage(1)
            }}
          >
            <option value="">Semua</option>
            {STATUS_MAHASISWA.map((s) => (
              <option key={s} value={s}>
                {s}
              </option>
            ))}
          </select>
        </div>
        <div>
          <label htmlFor="filter-angkatan" className="mb-1 block text-sm font-semibold">
            Angkatan
          </label>
          <input
            id="filter-angkatan"
            type="number"
            className={inputClass}
            placeholder="2026"
            value={filter.angkatan}
            onChange={(e) => {
              setFilter({ ...filter, angkatan: e.target.value })
              setPage(1)
            }}
          />
        </div>
      </form>

      <div className={`mt-5 ${isPlaceholderData ? 'opacity-60' : ''}`}>
        {isPending && <LoadingState label="Memuat daftar mahasiswa" />}

        {isError && <ErrorState message={parseApiError(error).message} onRetry={() => refetch()} />}

        {data && data.data.length === 0 && (
          <EmptyState
            title={hasFilter ? 'Tidak ada mahasiswa yang cocok' : 'Belum ada mahasiswa'}
            description={
              hasFilter
                ? 'Ubah kata kunci atau filter, atau hapus semua filter.'
                : 'Tambahkan mahasiswa pertama untuk mulai.'
            }
            action={
              hasFilter ? (
                <button type="button" className={btnSecondary} onClick={resetFilters}>
                  Hapus filter
                </button>
              ) : (
                <Link to="/mahasiswa/baru" className={btnPrimary}>
                  Tambah mahasiswa
                </Link>
              )
            }
          />
        )}

        {data && data.data.length > 0 && (
          <>
            <Table
              caption="Daftar mahasiswa"
              columns={['NIM', 'Nama', 'Email', 'Angkatan', 'Status', '']}
            >
              {data.data.map((m) => (
                <tr key={m.id}>
                  <td className="font-semibold">{m.nim}</td>
                  <td>{m.nama}</td>
                  <td className="text-ink-soft">{m.email}</td>
                  <td>{m.angkatan}</td>
                  <td>
                    <StatusBadge status={m.status} />
                  </td>
                  <td>
                    <div className="flex justify-end gap-2">
                      <Link to={`/mahasiswa/${m.id}/ubah`} className={btnSmall}>
                        Ubah
                      </Link>
                      <button type="button" className={btnSmallDanger} onClick={() => setTarget(m)}>
                        Hapus
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </Table>
            <Pagination
              page={data.meta.page}
              pageSize={data.meta.page_size}
              total={data.meta.total}
              onChange={setPage}
            />
          </>
        )}
      </div>

      <ConfirmDialog
        open={target !== null}
        title="Hapus mahasiswa?"
        message={
          target
            ? `${target.nama} (${target.nim}) akan dihapus. Data yang sudah dihapus tidak bisa dikembalikan.`
            : ''
        }
        confirmLabel="Hapus mahasiswa"
        pending={remove.isPending}
        error={remove.isError ? parseApiError(remove.error).message : null}
        onConfirm={confirmDelete}
        onCancel={closeDialog}
      />
    </section>
  )
}
