import { TOTAL_BOBOT } from '../../types/blok'

interface Item {
  jenis: string
  bobot: number
}

// Warna segmen per jenis komponen
const warna: Record<string, string> = {
  MCQ: '#3d3b8e',
  PBL: '#e9a8bc',
  SKILLS_LAB: '#2f7d5b',
  OSCE: '#1e1b33',
}

// Bilah total bobot: tiap komponen satu segmen, penuh = 100.
// 40 + 30 + 30 → "Total 100, sudah pas"; 40 + 30 + 20 → "Total 90, kurang 10"
export default function BobotMeter({ items }: { items: Item[] }) {
  const clean = items.map((i) => ({
    jenis: i.jenis,
    bobot: Number.isFinite(i.bobot) && i.bobot > 0 ? i.bobot : 0,
  }))
  const total = clean.reduce((sum, i) => sum + i.bobot, 0)
  const pas = total === TOTAL_BOBOT
  // Kalau lebih dari 100, skala dilebarkan supaya semua segmen tetap muat.
  const skala = Math.max(total, TOTAL_BOBOT)

  const pesan = pas
    ? `Total ${total}, sudah pas`
    : total < TOTAL_BOBOT
      ? `Total ${total}, kurang ${TOTAL_BOBOT - total}`
      : `Total ${total}, lebih ${total - TOTAL_BOBOT}`

  return (
    <div className="mt-4">
      <div
        aria-hidden="true"
        className={`flex h-3 overflow-hidden rounded-ui bg-hema-soft ${
          total > TOTAL_BOBOT ? 'ring-2 ring-danger' : ''
        }`}
      >
        {clean.map(
          (c, i) =>
            c.bobot > 0 && (
              <div
                key={i}
                className="h-full border-r border-white last:border-r-0"
                style={{ width: `${(c.bobot / skala) * 100}%`, background: warna[c.jenis] }}
              />
            ),
        )}
      </div>
      <p
        role="status"
        className={`mt-2 text-sm font-semibold ${pas ? 'text-ok' : 'text-danger'}`}
      >
        {pesan}
      </p>
    </div>
  )
}
