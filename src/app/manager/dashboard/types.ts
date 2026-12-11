import type { StaffRecordItem } from '../record/types'

export interface Summary {
  patient_active: number
  patient_inactive: number
  staff_active: number
  staff_pending: number
  record_today: number
  record_month: number
  abnormal_patient_today: number
}

// สรุป 1 วันของผู้ป่วย 1 คน — ค่าเฉลี่ยเป็น null ถ้าวันนั้นไม่มีข้อมูล
export interface TrendRow {
  date: string   // YYYY-MM-DD
  record_count: number
  avg_sugar_before: number | null
  avg_sugar_after: number | null
  avg_systolic: number | null
  avg_diastolic: number | null
  avg_weight: number | null
  avg_waist: number | null
  abnormal_count: number
}

export interface Patient {
  cid: string
  name: string
}

// เกณฑ์ค่าผิดปกติ (มาจาก backend .env)
export interface Threshold {
  sugar_low: number
  sugar_high: number
  systolic: number
  diastolic: number
}

// ภาพรวมทุกคน
export interface DashboardData {
  summary: Summary
  abnormal: StaffRecordItem[]
  threshold?: Threshold
}

// แนวโน้มรายบุคคล
export interface TrendData {
  patient: Patient
  trend: TrendRow[]
}

export interface TrendQuery {
  cid: string
  date_from: string   // YYYY-MM-DD (datePicker format) — บังคับทั้งคู่
  date_to: string
}
