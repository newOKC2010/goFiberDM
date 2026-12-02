import type { RecordFormData, FormErrors } from './TYPE'

export const initForm = (over: Partial<RecordFormData> = {}): RecordFormData => ({
  cid: '',
  blood_sugar: '', meal_timing: '',
  systolic: '', diastolic: '', pulse: '',
  weight: '', waist: '',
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
  if (!f.systolic)                       er.systolic    = 'กรุณากรอกความดันบน'
  else if (!inRange(f.systolic))         er.systolic    = 'ใส่ตัวเลข 1-999'
  if (!f.diastolic)                      er.diastolic   = 'กรุณากรอกความดันล่าง'
  else if (!inRange(f.diastolic))        er.diastolic   = 'ใส่ตัวเลข 1-999'
  if (!f.pulse)                          er.pulse       = 'กรุณากรอกชีพจร'
  else if (!inRange(f.pulse))            er.pulse       = 'ใส่ตัวเลข 1-999'
  if (f.weight && !inRangeDec(f.weight, 500)) er.weight  = 'ใส่ตัวเลข 1-500'
  if (f.waist && !inRangeDec(f.waist, 300))   er.waist   = 'ใส่ตัวเลข 1-300'
  return er
}

// แปลง form → body ส่ง API (required ส่งเสมอ, optional ส่งเมื่อมีค่า)
export function buildBody(f: RecordFormData, withCid: boolean): Record<string, unknown> {
  const body: Record<string, unknown> = {
    blood_sugar: Number(f.blood_sugar),
    meal_timing: f.meal_timing,
    systolic:    Number(f.systolic),
    diastolic:   Number(f.diastolic),
    pulse:       Number(f.pulse),
  }
  if (withCid)       body.cid    = f.cid
  if (f.weight)      body.weight = Number(f.weight)
  if (f.waist)       body.waist  = Number(f.waist)
  if (f.note.trim()) body.note   = f.note.trim()
  return body
}
