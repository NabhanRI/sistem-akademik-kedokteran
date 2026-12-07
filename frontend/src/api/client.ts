import axios from 'axios'

// Semua request lewat satu instance ini.
// baseURL relatif: di dev diteruskan oleh proxy Vite, di Docker oleh nginx.
// Nanti (Fase 7) token login cukup dipasang di sini.
export const api = axios.create({
  baseURL: '/api/v1',
  headers: { 'Content-Type': 'application/json' },
})
