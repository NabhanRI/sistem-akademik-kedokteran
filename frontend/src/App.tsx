import { NavLink, Navigate, Route, Routes } from 'react-router-dom'
import BlokFormPage from './features/blok/BlokFormPage'
import BlokListPage from './features/blok/BlokListPage'
import MahasiswaFormPage from './features/mahasiswa/MahasiswaFormPage'
import MahasiswaListPage from './features/mahasiswa/MahasiswaListPage'

function Placeholder({ title }: { title: string }) {
  return <h1 className="text-2xl font-semibold">{title}</h1>
}

const navClass = ({ isActive }: { isActive: boolean }) =>
  `block rounded-ui px-3 py-2 text-sm font-medium transition-colors ${
    isActive
      ? 'bg-white text-hema'
      : 'text-hema-soft hover:bg-hema-dark hover:text-white'
  }`

export default function App() {
  return (
    <div className="min-h-screen md:grid md:grid-cols-[13rem_1fr]">
      <aside className="bg-hema md:sticky md:top-0 md:h-screen">
        <div className="flex items-center gap-3 px-4 py-4 md:block md:px-5 md:py-6">
          <p className="font-display text-lg font-semibold leading-tight text-white">
            Akademik
            <br className="hidden md:inline" /> FK UDINUS
          </p>
        </div>
        <nav className="flex gap-1 px-3 pb-3 md:flex-col md:pb-0">
          <NavLink to="/mahasiswa" className={navClass}>
            Mahasiswa
          </NavLink>
          <NavLink to="/blok" className={navClass}>
            Blok
          </NavLink>
        </nav>
      </aside>
      <main className="min-w-0 px-4 py-6 md:px-10 md:py-8">
        <div className="max-w-5xl">
          <Routes>
            <Route path="/" element={<Navigate to="/mahasiswa" replace />} />
            <Route path="/mahasiswa" element={<MahasiswaListPage />} />
            <Route path="/mahasiswa/baru" element={<MahasiswaFormPage />} />
            <Route path="/mahasiswa/:id/ubah" element={<MahasiswaFormPage />} />
            <Route path="/blok" element={<BlokListPage />} />
            <Route path="/blok/baru" element={<BlokFormPage />} />
            <Route path="/blok/:id/ubah" element={<BlokFormPage />} />
            <Route path="*" element={<Placeholder title="Halaman tidak ditemukan" />} />
          </Routes>
        </div>
      </main>
    </div>
  )
}
