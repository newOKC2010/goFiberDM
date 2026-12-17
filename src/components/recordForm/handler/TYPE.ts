// ข้อมูลฟอร์มบันทึกสุขภาพ (string ทั้งหมด — แปลงเป็น number ตอน build body)
export interface RecordFormData {
  cid: string          // เฉพาะ staff กรอกให้ผู้ป่วย
  blood_sugar: string
  meal_timing: string
  systolic: string
  diastolic: string
  pulse: string
  weight: string
  waist: string
  height: string
  note: string
}

export type FormErrors = Partial<Record<keyof RecordFormData, string>>
