import { useEffect, useState } from 'react'

// Tahan nilai sampai berhenti berubah selama `delay` ms.
// ketik "d", "di", "dim" cepat → hasilnya "dim" (sekali, setelah 300 ms)
export function useDebouncedValue<T>(value: T, delay = 300): T {
  const [debounced, setDebounced] = useState(value)

  useEffect(() => {
    const timer = setTimeout(() => setDebounced(value), delay)
    return () => clearTimeout(timer)
  }, [value, delay])

  return debounced
}
