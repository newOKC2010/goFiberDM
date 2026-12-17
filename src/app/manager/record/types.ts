export interface StaffRecordItem {
  id: number
  recorded_at: string
  blood_sugar: number | null
  meal_timing: 'before_meal' | 'after_meal' | null
  systolic: number | null
  diastolic: number | null
  pulse: number | null
  weight: number | null
  waist: number | null
  height: number | null
  note: string | null
  recorded_by: string
  patient_name: string
  patient_cid: string
}

export interface StaffFilters {
  cid: string
  name: string
  date_from: string   // YYYY-MM-DD (datePicker format)
  date_to: string
  time_from: string   // HH:MM
  time_to: string
  meal_timing: string
}
