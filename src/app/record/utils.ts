import type { Filters } from './types'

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
