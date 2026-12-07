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
import type { Blok } from '../../types/blok'
import { useBlokList, useDeleteBlok } from './api'

const PAGE_SIZE = 10
const SEMESTER = [1, 2, 3, 4, 5, 6, 7, 8]

export default function BlokListPage() {
  const [search, setSearch] = useState('')
  const [semester, setSemester] = useState('')
  const [page, setPage] = useState(1)
  const [target, setTarget] = useState<Blok | null>(null)

  const debouncedSearch = useDebouncedValue(search)

  const { data, isPending, isError, error, refetch, isPlaceholderData } = useBlokList(
    { page, page_size: PAGE_SIZE, q: debouncedSearch.trim() },
    { semester },
  )
  const remove = useDeleteBlok()

  const hasFilter = search.trim() !== '' || semester !== ''

  function resetFilters() {
    setSearch('')
    setSemester('')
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
        // Baris terakhir di halaman ini terhapus → mundur satu halaman
        if (data && data.data.length === 1 && page > 1) setPage(page - 1)
        closeDialog()
      },
    })
  }

  return (
    <section>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-2xl font-semibold">Blok</h1>
        <Link to="/blok/baru" className={btnPrimary}>
          Tambah blok
        </Link>
      </div>

      <form
        role="search"
        onSubmit={(e) => e.preventDefault()}
        className="mt-5 grid gap-3 sm:grid-cols-[1fr_9rem]"
      >
        <div>
          <label htmlFor="cari" className="mb-1 block text-sm font-semibold">
            Cari
          </label>
          <input
            id="cari"
            type="search"
            className={inputClass}
            placeholder="Kode atau nama blok"
            value={search}
            onChange={(e) => {
              setSearch(e.target.value)
              setPage(1)
            }}
          />
        </div>
        <div>
          <label htmlFor="filter-semester" className="mb-1 block text-sm font-semibold">
            Semester
          </label>
          <select
            id="filter-semester"
            className={inputClass}
            value={semester}
            onChange={(e) => {
              setSemester(e.target.value)
              setPage(1)
            }}
          >
            <option value="">Semua</option>
            {SEMESTER.map((s) => (
              <option key={s} value={s}>
                {s}
              </option>
            ))}
          </select>
        </div>
      </form>

      <div className={`mt-5 ${isPlaceholderData ? 'opacity-60' : ''}`}>
        {isPending && <LoadingState label="Memuat daftar blok" />}

        {isError && <ErrorState message={parseApiError(error).message} onRetry={() => refetch()} />}

        {data && data.data.length === 0 && (
          <EmptyState
            title={hasFilter ? 'Tidak ada blok yang cocok' : 'Belum ada blok'}
            description={
              hasFilter
                ? 'Ubah kata kunci atau filter, atau hapus semua filter.'
                : 'Tambahkan blok pertama untuk mulai.'
            }
            action={
              hasFilter ? (
                <button type="button" className={btnSecondary} onClick={resetFilters}>
                  Hapus filter
                </button>
              ) : (
                <Link to="/blok/baru" className={btnPrimary}>
                  Tambah blok
                </Link>
              )
            }
          />
        )}

        {data && data.data.length > 0 && (
          <>
            <Table caption="Daftar blok" columns={['Kode', 'Nama', 'SKS', 'Semester', '']}>
              {data.data.map((b) => (
                <tr key={b.id}>
                  <td className="font-semibold">{b.kode}</td>
                  <td>{b.nama}</td>
                  <td>{b.sks}</td>
                  <td>{b.semester}</td>
                  <td>
                    <div className="flex justify-end gap-2">
                      <Link to={`/blok/${b.id}/ubah`} className={btnSmall}>
                        Ubah
                      </Link>
                      <button type="button" className={btnSmallDanger} onClick={() => setTarget(b)}>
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
        title="Hapus blok?"
        message={
          target
            ? `${target.kode} – ${target.nama} akan dihapus beserta komponen penilaiannya.`
            : ''
        }
        confirmLabel="Hapus blok"
        pending={remove.isPending}
        error={remove.isError ? parseApiError(remove.error).message : null}
        onConfirm={confirmDelete}
        onCancel={closeDialog}
      />
    </section>
  )
}
