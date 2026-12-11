import type { Filters, RecordItem } from './types'

// เกณฑ์ผิดปกติ — ตรงกับ backend (.env THRESHOLD_*)
export const THRESHOLD = { sugarLow: 70, sugarHigh: 250, systolic: 140, diastolic: 90 }

export const isSugarAbnormal = (v: number | null) =>
  v != null && (v < THRESHOLD.sugarLow || v > THRESHOLD.sugarHigh)

export const isBpAbnormal = (sys: number | null, dia: number | null) =>
  sys != null && dia != null && (sys >= THRESHOLD.systolic || dia >= THRESHOLD.diastolic)

export const isAbnormal = (r: RecordItem) =>
  isSugarAbnormal(r.blood_sugar) || isBpAbnormal(r.systolic, r.diastolic)

export const MEAL_LABELS: Record<string, string> = {
  before_meal: 'ก่อนอาหาร',
  after_meal:  'หลังอาหาร',
}

export const EMPTY_FILTERS: Filters = {
  date_from: '', date_to: '',
  time_from: '', time_to: '',
  meal_timing: '',
}

// YYYY-MM-DD (datePicker) → DD-MM-YYYY (backend)
export const toApiDate = (d: string) => d.split('-').reverse().join('-')

// ISO8601 → วันที่+เวลาภาษาไทย
export const fmtDT = (iso: string) => {
  const d = new Date(iso)
  const date = d.toLocaleDateString('th-TH', { day: '2-digit', month: 'short', year: 'numeric' })
  const time = d.toLocaleTimeString('th-TH', { hour: '2-digit', minute: '2-digit' })
  return `${date} ${time} น.`
}
