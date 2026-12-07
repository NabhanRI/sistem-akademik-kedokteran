import { zodResolver } from '@hookform/resolvers/zod'
import { useState } from 'react'
import { Controller, useFieldArray, useForm } from 'react-hook-form'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { applyFieldErrors, parseApiError } from '../../api/errors'
import CheckboxGroup from '../../components/CheckboxGroup'
import ErrorState from '../../components/ErrorState'
import FormField from '../../components/FormField'
import LoadingState from '../../components/LoadingState'
import { btnPrimary, btnSecondary, btnSmallDanger, inputClass } from '../../components/styles'
import {
  JENIS_KOMPONEN,
  NILAI_MINIMUM_DEFAULT,
  NILAI_MINIMUM_OSCE,
  TOTAL_BOBOT,
} from '../../types/blok'
import type { BlokDetail } from '../../types/blok'
import { useBlok, useBlokOptions, useCreateBlok, useDosenOptions, useUpdateBlok } from './api'
import BobotMeter from './BobotMeter'
import { blokFormFields, blokSchema } from './schema'
import type { BlokFormValues } from './schema'

const JENIS_LABEL: Record<string, string> = {
  MCQ: 'MCQ',
  PBL: 'PBL',
  SKILLS_LAB: 'Skills Lab',
  OSCE: 'OSCE',
}

// OSCE → 70, lainnya → 60 (aturan A-04)
function nilaiMinimumDefault(jenis: string): number {
  return jenis === 'OSCE' ? NILAI_MINIMUM_OSCE : NILAI_MINIMUM_DEFAULT
}

// Satu halaman untuk /blok/baru dan /blok/:id/ubah.
export default function BlokFormPage() {
  const { id } = useParams()
  if (id === undefined) return <FormShell title="Tambah blok" />
  return <EditLoader id={Number(id)} />
}

// Mode ubah: data lama dimuat dulu, baru form tampil.
function EditLoader({ id }: { id: number }) {
  const { data, isPending, isError, error, refetch } = useBlok(id)

  if (!Number.isInteger(id) || id < 1) {
    return <ErrorState message="Alamat halaman tidak valid." />
  }
  if (isPending) return <LoadingState label="Memuat data blok" />
  if (isError) return <ErrorState message={parseApiError(error).message} onRetry={() => refetch()} />

  return <FormShell title="Ubah blok" existing={data} />
}

function FormShell({ title, existing }: { title: string; existing?: BlokDetail }) {
  const navigate = useNavigate()
  const create = useCreateBlok()
  const update = useUpdateBlok(existing?.id ?? 0)
  const mutation = existing ? update : create

  const blokOptions = useBlokOptions()
  const dosenOptions = useDosenOptions()

  // Pesan server yang tidak punya field di form (500, jaringan putus)
  const [formError, setFormError] = useState<string | null>(null)

  const {
    register,
    handleSubmit,
    setError,
    setValue,
    control,
    watch,
    formState: { errors },
  } = useForm<BlokFormValues>({
    resolver: zodResolver(blokSchema),
    defaultValues: existing
      ? {
          kode: existing.kode,
          nama: existing.nama,
          sks: existing.sks,
          semester: existing.semester,
          komponen: existing.komponen.map((k) => ({
            jenis: k.jenis,
            bobot: k.bobot,
            wajib: k.wajib,
            nilai_minimum: k.nilai_minimum,
          })),
          prasyarat_ids: existing.prasyarat.map((p) => p.id),
          dosen_ids: existing.dosen.map((d) => d.id),
        }
      : {
          komponen: [
            { jenis: 'MCQ', bobot: TOTAL_BOBOT, wajib: true, nilai_minimum: NILAI_MINIMUM_DEFAULT },
          ],
          prasyarat_ids: [],
          dosen_ids: [],
        },
  })

  const { fields, append, remove } = useFieldArray({ control, name: 'komponen' })
  const komponen = watch('komponen')

  function tambahKomponen() {
    const terpakai = komponen.reduce((sum, k) => sum + (Number.isFinite(k.bobot) ? k.bobot : 0), 0)
    append({
      jenis: 'MCQ',
      bobot: Math.max(0, TOTAL_BOBOT - terpakai), // isi sisa bobot
      wajib: true,
      nilai_minimum: NILAI_MINIMUM_DEFAULT,
    })
  }

  function onSubmit(values: BlokFormValues) {
    setFormError(null)
    mutation.mutate(values, {
      onSuccess: () => navigate('/blok'),
      onError: (err) => {
        const parsed = parseApiError(err)
        const unplaced = applyFieldErrors(setError, parsed.fields, blokFormFields)
        const placed = Object.keys(parsed.fields).length - unplaced.length
        if (placed === 0) setFormError(parsed.message)
        else if (unplaced.length > 0) setFormError(unplaced.join('; '))
      },
    })
  }

  const fieldProps = (name: 'kode' | 'nama' | 'sks' | 'semester') => ({
    id: name,
    className: inputClass,
    'aria-invalid': errors[name] ? true : undefined,
    'aria-describedby': errors[name] ? `${name}-error` : undefined,
  })

  // 422 total bobot / jenis dobel dari backend memakai key "komponen"
  const komponenError = errors.komponen?.message ?? errors.komponen?.root?.message

  const prasyaratPilihan = (blokOptions.data ?? [])
    .filter((b) => b.id !== existing?.id) // blok tidak boleh jadi prasyarat dirinya sendiri
    .map((b) => ({ id: b.id, label: `${b.kode} – ${b.nama}` }))
  const dosenPilihan = (dosenOptions.data ?? []).map((d) => ({
    id: d.id,
    label: `${d.nama} (${d.nidn})`,
  }))

  return (
    <section>
      <h1 className="text-2xl font-semibold">{title}</h1>

      <form onSubmit={handleSubmit(onSubmit)} noValidate className="mt-6 max-w-3xl space-y-6">
        {formError && (
          <p role="alert" className="rounded-ui bg-danger-soft px-3 py-2 text-sm text-danger">
            {formError}
          </p>
        )}

        <div className="grid gap-4 sm:grid-cols-[10rem_1fr]">
          <FormField label="Kode" htmlFor="kode" error={errors.kode?.message}>
            <input {...fieldProps('kode')} autoComplete="off" placeholder="B4.1" {...register('kode')} />
          </FormField>
          <FormField label="Nama" htmlFor="nama" error={errors.nama?.message}>
            <input {...fieldProps('nama')} autoComplete="off" {...register('nama')} />
          </FormField>
        </div>

        <div className="grid gap-4 sm:grid-cols-2">
          <FormField label="SKS" htmlFor="sks" error={errors.sks?.message}>
            <input {...fieldProps('sks')} type="number" {...register('sks', { valueAsNumber: true })} />
          </FormField>
          <FormField label="Semester" htmlFor="semester" error={errors.semester?.message}>
            <input
              {...fieldProps('semester')}
              type="number"
              {...register('semester', { valueAsNumber: true })}
            />
          </FormField>
        </div>

        <fieldset>
          <legend className="text-lg font-semibold">Komponen penilaian</legend>
          <p className="mt-1 text-sm text-ink-soft">Total bobot semua komponen harus {TOTAL_BOBOT}.</p>

          <div className="mt-3 space-y-3">
            {fields.map((field, i) => {
              const rowErrors = errors.komponen?.[i]
              return (
                <div
                  key={field.id}
                  className="grid items-start gap-3 border-b border-line pb-3 sm:grid-cols-[1.3fr_1fr_1fr_auto_auto]"
                >
                  <FormField
                    label="Jenis"
                    htmlFor={`komponen-${i}-jenis`}
                    error={rowErrors?.jenis?.message}
                  >
                    <select
                      id={`komponen-${i}-jenis`}
                      className={inputClass}
                      {...register(`komponen.${i}.jenis`, {
                        // Ganti jenis → nilai minimum ikut default jenis itu
                        onChange: (e) =>
                          setValue(`komponen.${i}.nilai_minimum`, nilaiMinimumDefault(e.target.value)),
                      })}
                    >
                      {JENIS_KOMPONEN.map((j) => (
                        <option key={j} value={j}>
                          {JENIS_LABEL[j]}
                        </option>
                      ))}
                    </select>
                  </FormField>

                  <FormField
                    label="Bobot"
                    htmlFor={`komponen-${i}-bobot`}
                    error={rowErrors?.bobot?.message}
                  >
                    <input
                      id={`komponen-${i}-bobot`}
                      type="number"
                      className={inputClass}
                      aria-invalid={rowErrors?.bobot ? true : undefined}
                      {...register(`komponen.${i}.bobot`, { valueAsNumber: true })}
                    />
                  </FormField>

                  <FormField
                    label="Nilai minimum"
                    htmlFor={`komponen-${i}-nilai_minimum`}
                    error={rowErrors?.nilai_minimum?.message}
                  >
                    <input
                      id={`komponen-${i}-nilai_minimum`}
                      type="number"
                      className={inputClass}
                      aria-invalid={rowErrors?.nilai_minimum ? true : undefined}
                      {...register(`komponen.${i}.nilai_minimum`, { valueAsNumber: true })}
                    />
                  </FormField>

                  <label className="flex items-center gap-2 text-sm sm:pt-8">
                    <input
                      type="checkbox"
                      className="size-4 accent-hema"
                      {...register(`komponen.${i}.wajib`)}
                    />
                    Wajib
                  </label>

                  <div className="sm:pt-7">
                    <button
                      type="button"
                      className={btnSmallDanger}
                      onClick={() => remove(i)}
                      aria-label={`Hapus komponen ${i + 1}`}
                    >
                      Hapus
                    </button>
                  </div>
                </div>
              )
            })}
          </div>

          <button type="button" className={`${btnSecondary} mt-3`} onClick={tambahKomponen}>
            Tambah komponen
          </button>

          <BobotMeter items={komponen.map((k) => ({ jenis: k.jenis, bobot: k.bobot }))} />

          {komponenError && (
            <p role="alert" className="mt-2 text-sm text-danger">
              {komponenError}
            </p>
          )}
        </fieldset>

        <div className="space-y-5">
          {blokOptions.isError && (
            <p role="alert" className="text-sm text-danger">
              Daftar blok untuk prasyarat gagal dimuat. Muat ulang halaman.
            </p>
          )}
          <Controller
            control={control}
            name="prasyarat_ids"
            render={({ field }) => (
              <CheckboxGroup
                legend="Prasyarat"
                options={prasyaratPilihan}
                value={field.value}
                onChange={field.onChange}
                error={errors.prasyarat_ids?.message}
                emptyText={blokOptions.isPending ? 'Memuat…' : 'Belum ada blok lain.'}
              />
            )}
          />

          {dosenOptions.isError && (
            <p role="alert" className="text-sm text-danger">
              Daftar dosen gagal dimuat. Muat ulang halaman.
            </p>
          )}
          <Controller
            control={control}
            name="dosen_ids"
            render={({ field }) => (
              <CheckboxGroup
                legend="Dosen pengampu"
                options={dosenPilihan}
                value={field.value}
                onChange={field.onChange}
                error={errors.dosen_ids?.message}
                emptyText={dosenOptions.isPending ? 'Memuat…' : 'Belum ada dosen.'}
              />
            )}
          />
        </div>

        <div className="flex gap-2 pt-2">
          <button type="submit" className={btnPrimary} disabled={mutation.isPending}>
            {mutation.isPending ? 'Menyimpan…' : 'Simpan blok'}
          </button>
          <Link to="/blok" className={btnSecondary}>
            Batal
          </Link>
        </div>
      </form>
    </section>
  )
}
