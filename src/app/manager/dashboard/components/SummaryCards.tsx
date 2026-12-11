import type { Summary } from '../types'

const n = (v?: number) => v == null ? '-' : v.toLocaleString()

export default function SummaryCards({ summary: s }: { summary?: Summary }) {
  const cards = [
    { label: 'ผู้ป่วยที่ใช้งาน',        icon: 'personal_injury', value: s?.patient_active,
      sub: `ถูกระงับ ${n(s?.patient_inactive)} คน`,       color: 'text-emerald-600 bg-emerald-50' },
    { label: 'เจ้าหน้าที่ที่ใช้งาน',     icon: 'badge',           value: s?.staff_active,
      sub: `ยังไม่เปิดใช้งาน ${n(s?.staff_pending)} คน`,  color: 'text-blue-600 bg-blue-50' },
    { label: 'บันทึกวันนี้',            icon: 'edit_note',       value: s?.record_today,
      sub: `เดือนนี้ ${n(s?.record_month)} รายการ`,       color: 'text-amber-600 bg-amber-50' },
    { label: 'ผู้ป่วยค่าเกินเกณฑ์วันนี้', icon: 'warning',         value: s?.abnormal_patient_today,
      sub: 'น้ำตาลหรือความดันเกินเกณฑ์',                  color: 'text-red-600 bg-red-50' },
  ]

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
      {cards.map(c => (
        <div key={c.label} className="bg-white rounded-xl border border-gray-200 p-4 shadow-sm flex items-center gap-4">
          <div className={`w-12 h-12 rounded-xl flex items-center justify-center shrink-0 ${c.color}`}>
            <span className="material-symbols-outlined text-2xl">{c.icon}</span>
          </div>
          <div className="min-w-0">
            <p className="text-sm font-bold text-gray-500">{c.label}</p>
            <p className="text-2xl font-bold text-gray-800">{n(c.value)}</p>
            <p className="text-xs font-bold text-gray-400">{c.sub}</p>
          </div>
        </div>
      ))}
    </div>
  )
}
