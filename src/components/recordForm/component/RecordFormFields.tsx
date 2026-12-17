'use client'

import type { ReactNode } from 'react'
import { InputText } from '@/components/input/text/mainInputText'
import Dropdown from '@/components/dropdown/mainDropdown'
import type { RecordFormData, FormErrors } from '../handler/TYPE'
import { numOnly, decOnly } from '../handler/recordFormUtils'

// label + error — required=true แสดง * สีแดง
export function Field({ label, required, error, children }: {
  label: string
  required?: boolean
  error?: string
  children: ReactNode
}) {
  return (
    <div className="space-y-1">
      <label className="text-xs font-bold text-gray-700 ml-1">
        {label} {required && <span className="text-red-500">*</span>}
      </label>
      {children}
      {error && <p className="text-xs text-red-500 font-bold ml-1">{error}</p>}
    </div>
  )
}

interface Props {
  form: RecordFormData
  errors: FormErrors
  loading: boolean
  onChange: (k: keyof RecordFormData) => (v: string) => void
}

// ช่องกรอกข้อมูลสุขภาพทั้งหมด — ใช้ร่วมกัน patient/staff (ไม่รวม cid กับปุ่ม submit)
export function RecordFormFields({ form, errors, loading, onChange }: Props) {
  return (
    <>
      {/* น้ำตาล + ช่วงเวลาอาหาร */}
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <Field label="น้ำตาล (mg/dL)" required error={errors.blood_sugar}>
          <InputText type="text" inputMode="numeric" icon="glucose"
            value={form.blood_sugar} disabled={loading} maxLength={3}
            placeholder="เช่น 120"
            onChange={e => onChange('blood_sugar')(numOnly(e.target.value))}
          />
        </Field>
        <Field label="ช่วงเวลาอาหาร" required error={errors.meal_timing}>
          <Dropdown
            options={[
              { value: 'before_meal', label: 'ก่อนอาหาร' },
              { value: 'after_meal',  label: 'หลังอาหาร' },
            ]}
            value={form.meal_timing || undefined}
            onChange={v => onChange('meal_timing')(v === form.meal_timing ? '' : v)}
            placeholder="เลือกช่วงเวลา"
            inModal
          />
        </Field>
      </div>

      {/* ความดัน + ชีพจร (optional — บน/ล่างต้องกรอกคู่กัน) */}
      <div className="grid grid-cols-3 gap-2">
        <Field label="ความดันบน" error={errors.systolic}>
          <InputText type="text" inputMode="numeric" icon="cardiology"
            value={form.systolic} disabled={loading} maxLength={3}
            placeholder="120"
            onChange={e => onChange('systolic')(numOnly(e.target.value))}
          />
        </Field>
        <Field label="ความดันล่าง" error={errors.diastolic}>
          <InputText type="text" inputMode="numeric" icon="cardiology"
            value={form.diastolic} disabled={loading} maxLength={3}
            placeholder="80"
            onChange={e => onChange('diastolic')(numOnly(e.target.value))}
          />
        </Field>
        <Field label="ชีพจร" error={errors.pulse}>
          <InputText type="text" inputMode="numeric" icon="ecg_heart"
            value={form.pulse} disabled={loading} maxLength={3}
            placeholder="72"
            onChange={e => onChange('pulse')(numOnly(e.target.value))}
          />
        </Field>
      </div>

      {/* น้ำหนัก + รอบเอว + ส่วนสูง (optional) */}
      <div className="grid grid-cols-3 gap-2">
        <Field label="น้ำหนัก (kg)" error={errors.weight}>
          <InputText type="text" inputMode="decimal" icon="weight"
            value={form.weight} disabled={loading} maxLength={6}
            placeholder="65.5"
            onChange={e => onChange('weight')(decOnly(e.target.value))}
          />
        </Field>
        <Field label="รอบเอว (cm)" error={errors.waist}>
          <InputText type="text" inputMode="decimal" icon="straighten"
            value={form.waist} disabled={loading} maxLength={6}
            placeholder="85"
            onChange={e => onChange('waist')(decOnly(e.target.value))}
          />
        </Field>
        <Field label="ส่วนสูง (cm)" error={errors.height}>
          <InputText type="text" inputMode="decimal" icon="height"
            value={form.height} disabled={loading} maxLength={6}
            placeholder="170"
            onChange={e => onChange('height')(decOnly(e.target.value))}
          />
        </Field>
      </div>

      {/* หมายเหตุ */}
      <Field label="หมายเหตุ">
        <InputText type="text" icon="note"
          value={form.note} disabled={loading}
          placeholder="ไม่บังคับ"
          onChange={e => onChange('note')(e.target.value)}
        />
      </Field>
    </>
  )
}
