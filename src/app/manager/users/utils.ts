import type { UserFilters } from './types'

export const EMPTY_FILTERS: UserFilters = { name: '', role: '', status: '' }

export const ROLE_LABELS: Record<string, string> = {
  patient: 'ผู้ป่วย',
  staff:   'เจ้าหน้าที่',
}

// ISO8601 → วันที่ภาษาไทย
export const fmtDate = (iso: string) =>
  new Date(iso).toLocaleDateString('th-TH', { day: '2-digit', month: 'short', year: 'numeric' })
