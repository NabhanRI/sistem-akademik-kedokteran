# Frontend

React + TypeScript (Vite) untuk Sistem Akademik Prodi Kedokteran. Cara menjalankan seluruh aplikasi ada di [README utama](../README.md).

```bash
npm install
npm run dev      # http://localhost:5173, /api diteruskan ke http://localhost:8080
npm run build    # type-check (tsc) + build ke dist/
npm run lint     # oxlint
```

| Folder | Isi |
| --- | --- |
| `src/api/` | instance axios dan parser error API |
| `src/types/` | tipe data yang mencerminkan DTO backend |
| `src/components/` | komponen umum (tabel, pagination, state, dialog, field form) |
| `src/features/` | halaman per fitur: `mahasiswa/`, `blok/` |
| `src/hooks/` | hook umum (`useDebouncedValue`) |

Di Docker, hasil build disajikan nginx (`nginx.conf.template`), yang juga meneruskan `/api` ke service `backend`.
