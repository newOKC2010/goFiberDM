import type { RecordFormData, FormErrors } from './TYPE'

export const initForm = (over: Partial<RecordFormData> = {}): RecordFormData => ({
  cid: '',
  blood_sugar: '', meal_timing: '',
  systolic: '', diastolic: '', pulse: '',
  weight: '', waist: '', height: '',
  note: '',
  ...over,
})

export const numOnly = (v: string) => v.replace(/\D/g, '').slice(0, 3)

export const decOnly = (v: string) => {
  const [int, ...rest] = v.replace(/[^\d.]/g, '').split('.')
  return (rest.length ? `${int}.${rest.join('')}` : int).slice(0, 6)
}

const inRange = (v: string) => {
  const n = Number(v)
  return /^\d+$/.test(v) && n >= 1 && n <= 999
}

const inRangeDec = (v: string, max: number) => {
  const n = Number(v)
  return /^\d+(\.\d+)?$/.test(v) && n >= 1 && n <= max
}

// validate — withCid=true เมื่อ staff กรอกให้ผู้ป่วย (ต้องมีเลขบัตร)
export function validateForm(f: RecordFormData, withCid: boolean): FormErrors {
  const er: FormErrors = {}
  if (withCid) {
    if (!f.cid)                          er.cid         = 'กรุณากรอกเลขบัตรประชาชน'
    else if (!/^\d{13}$/.test(f.cid))    er.cid         = 'ต้องเป็นตัวเลข 13 หลัก'
  }
  if (!f.blood_sugar)                    er.blood_sugar = 'กรุณากรอกค่าน้ำตาล'
  else if (!inRange(f.blood_sugar))      er.blood_sugar = 'ใส่ตัวเลข 1-999'
  if (!f.meal_timing)                    er.meal_timing = 'กรุณาเลือกช่วงเวลาอาหาร'
  // ความดันบน/ล่าง optional แต่ต้องกรอกคู่กัน — ชีพจร optional
  if (f.systolic && !inRange(f.systolic))     er.systolic    = 'ใส่ตัวเลข 1-999'
  if (f.diastolic && !inRange(f.diastolic))   er.diastolic   = 'ใส่ตัวเลข 1-999'
  if (f.pulse && !inRange(f.pulse))           er.pulse       = 'ใส่ตัวเลข 1-999'
  if (f.systolic && !f.diastolic)             er.diastolic   = 'กรุณากรอกความดันล่างคู่กัน'
  if (f.diastolic && !f.systolic)             er.systolic    = 'กรุณากรอกความดันบนคู่กัน'
  if (f.weight && !inRangeDec(f.weight, 500)) er.weight      = 'ใส่ตัวเลข 1-500'
  if (f.waist && !inRangeDec(f.waist, 300))   er.waist       = 'ใส่ตัวเลข 1-300'
  if (f.height && !inRangeDec(f.height, 300)) er.height      = 'ใส่ตัวเลข 1-300'
  return er
}

// แปลง form → body ส่ง API (required ส่งเสมอ, optional ส่งเมื่อมีค่า)
export function buildBody(f: RecordFormData, withCid: boolean): Record<string, unknown> {
  const body: Record<string, unknown> = {
    blood_sugar: Number(f.blood_sugar),
    meal_timing: f.meal_timing,
  }
  if (withCid)       body.cid       = f.cid
  if (f.systolic)    body.systolic  = Number(f.systolic)
  if (f.diastolic)   body.diastolic = Number(f.diastolic)
  if (f.pulse)       body.pulse     = Number(f.pulse)
  if (f.weight)      body.weight    = Number(f.weight)
  if (f.waist)       body.waist     = Number(f.waist)
  if (f.height)      body.height    = Number(f.height)
  if (f.note.trim()) body.note      = f.note.trim()
  return body
}
