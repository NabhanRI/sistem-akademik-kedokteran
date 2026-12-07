import { zodResolver } from '@hookform/resolvers/zod'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { applyFieldErrors, parseApiError } from '../../api/errors'
import ErrorState from '../../components/ErrorState'
import FormField from '../../components/FormField'
import LoadingState from '../../components/LoadingState'
import { btnPrimary, btnSecondary, inputClass } from '../../components/styles'
import { STATUS_MAHASISWA } from '../../types/mahasiswa'
import type { Mahasiswa } from '../../types/mahasiswa'
import { useCreateMahasiswa, useMahasiswa, useUpdateMahasiswa } from './api'
import { mahasiswaFormFields, mahasiswaSchema } from './schema'
import type { MahasiswaFormValues } from './schema'

// Halaman ini dipakai dua rute: /mahasiswa/baru dan /mahasiswa/:id/ubah.
export default function MahasiswaFormPage() {
  const { id } = useParams()
  if (id === undefined) return <FormShell title="Tambah mahasiswa" />
  return <EditLoader id={Number(id)} />
}

// Mode ubah: ambil data lama dulu, form baru dirender setelah data siap
// supaya nilai awalnya langsung benar.
function EditLoader({ id }: { id: number }) {
  const { data, isPending, isError, error, refetch } = useMahasiswa(id)

  if (!Number.isInteger(id) || id < 1) {
    return <ErrorState message="Alamat halaman tidak valid." />
  }
  if (isPending) return <LoadingState label="Memuat data mahasiswa" />
  if (isError) return <ErrorState message={parseApiError(error).message} onRetry={() => refetch()} />

  return <FormShell title="Ubah mahasiswa" existing={data} />
}

function FormShell({ title, existing }: { title: string; existing?: Mahasiswa }) {
  const navigate = useNavigate()
  const create = useCreateMahasiswa()
  const update = useUpdateMahasiswa(existing?.id ?? 0)
  const mutation = existing ? update : create

  // Pesan umum dari server yang tidak punya field di form (mis. 500, jaringan putus).
  const [formError, setFormError] = useState<string | null>(null)

  const {
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<MahasiswaFormValues>({
    resolver: zodResolver(mahasiswaSchema),
    defaultValues: existing
      ? {
          nim: existing.nim,
          nama: existing.nama,
          email: existing.email,
          angkatan: existing.angkatan,
          status: existing.status,
        }
      : { status: 'aktif' },
  })

  function onSubmit(values: MahasiswaFormValues) {
    setFormError(null)
    mutation.mutate(values, {
      onSuccess: () => navigate('/mahasiswa'),
      onError: (err) => {
        const parsed = parseApiError(err)
        const unplaced = applyFieldErrors(setError, parsed.fields, mahasiswaFormFields)
        const placed = Object.keys(parsed.fields).length - unplaced.length
        // Kalau tidak ada pesan yang menempel ke field, tampilkan pesan umumnya.
        if (placed === 0) setFormError(parsed.message)
        else if (unplaced.length > 0) setFormError(unplaced.join('; '))
      },
    })
  }

  const fieldProps = (name: keyof MahasiswaFormValues) => ({
    id: name,
    className: inputClass,
    'aria-invalid': errors[name] ? true : undefined,
    'aria-describedby': errors[name] ? `${name}-error` : undefined,
  })

  return (
    <section>
      <h1 className="text-2xl font-semibold">{title}</h1>

      <form onSubmit={handleSubmit(onSubmit)} noValidate className="mt-6 max-w-xl space-y-4">
        {formError && (
          <p role="alert" className="rounded-ui bg-danger-soft px-3 py-2 text-sm text-danger">
            {formError}
          </p>
        )}

        <FormField label="NIM" htmlFor="nim" error={errors.nim?.message}>
          <input {...fieldProps('nim')} autoComplete="off" {...register('nim')} />
        </FormField>

        <FormField label="Nama" htmlFor="nama" error={errors.nama?.message}>
          <input {...fieldProps('nama')} autoComplete="off" {...register('nama')} />
        </FormField>

        <FormField label="Email" htmlFor="email" error={errors.email?.message}>
          <input {...fieldProps('email')} type="email" autoComplete="off" {...register('email')} />
        </FormField>

        <div className="grid gap-4 sm:grid-cols-2">
          <FormField label="Angkatan" htmlFor="angkatan" error={errors.angkatan?.message}>
            <input
              {...fieldProps('angkatan')}
              type="number"
              placeholder="2026"
              {...register('angkatan', { valueAsNumber: true })}
            />
          </FormField>

          <FormField label="Status" htmlFor="status" error={errors.status?.message}>
            <select {...fieldProps('status')} {...register('status')}>
              {STATUS_MAHASISWA.map((s) => (
                <option key={s} value={s}>
                  {s}
                </option>
              ))}
            </select>
          </FormField>
        </div>

        <div className="flex gap-2 pt-2">
          <button type="submit" className={btnPrimary} disabled={mutation.isPending}>
            {mutation.isPending ? 'Menyimpan…' : 'Simpan mahasiswa'}
          </button>
          <Link to="/mahasiswa" className={btnSecondary}>
            Batal
          </Link>
        </div>
      </form>
    </section>
  )
}
