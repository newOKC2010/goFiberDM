'use client'

import { useState, useEffect } from 'react'
import { Modal } from '@/components/modal/mainModal'
import { Button } from '@/components/buttonClick/mainButton'
import { InputText } from '@/components/input/text/mainInputText'
import Dropdown from '@/components/dropdown/mainDropdown'
import { API_BASE_URL, API_ENDPOINTS } from '@/global/globalApi'
import { AuthToken } from '@/global/globalAuth'
import { showAlert } from '@/global/globalSwal'
import type { RecordItem } from '../types'

interface Props {
  isOpen: boolean
  onClose: () => void
  onSaved: () => void
  record?: RecordItem | null   // มี = แก้ไข, ไม่มี = เพิ่มใหม่
}

const initForm = () => ({
  blood_sugar: '', meal_timing: '',
  systolic: '', diastolic: '', pulse: '',
  note: '',
})

const inRange = (v: string) => {
  const n = Number(v)
  return /^\d+$/.test(v) && n >= 1 && n <= 999
}

const numOnly = (v: string) => v.replace(/\D/g, '').slice(0, 3)

export default function RecordFormModal({ isOpen, onClose, onSaved, record }: Props) {
  const isEdit = !!record
  const [form, setForm]     = useState(initForm)
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [loading, setLoading] = useState(false)

  // เปิด modal → เติมค่าเดิมถ้าเป็นแก้ไข
  useEffect(() => {
    if (!isOpen) return
    setForm(record ? {
      blood_sugar: record.blood_sugar?.toString() ?? '',
      meal_timing: record.meal_timing ?? '',
      systolic:    record.systolic?.toString() ?? '',
      diastolic:   record.diastolic?.toString() ?? '',
      pulse:       record.pulse?.toString() ?? '',
      note:        record.note ?? '',
    } : initForm())
    setErrors({})
  }, [isOpen, record])

  const set = (k: keyof ReturnType<typeof initForm>) => (v: string) => {
    setForm(f => ({ ...f, [k]: v }))
    setErrors(e => ({ ...e, [k]: '' }))
  }

  const handleClose = () => { setForm(initForm()); setErrors({}); onClose() }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    const { blood_sugar: bs, meal_timing, systolic: sys, diastolic: dia, pulse, note } = form

    const er: Record<string, string> = {}
    if (bs && !inRange(bs))         er.blood_sugar = 'ใส่ตัวเลข 1-999'
    if (bs && !meal_timing)         er.meal_timing = 'กรุณาเลือกช่วงเวลาอาหาร'
    if (sys && !inRange(sys))       er.systolic    = 'ใส่ตัวเลข 1-999'
    else if (!sys && dia)           er.systolic    = 'กรุณากรอกความดันบน'
    if (dia && !inRange(dia))       er.diastolic   = 'ใส่ตัวเลข 1-999'
    else if (!dia && sys)           er.diastolic   = 'กรุณากรอกความดันล่าง'
    if (pulse && !inRange(pulse))   er.pulse       = 'ใส่ตัวเลข 1-999'

    if (!bs && !sys && !dia && !pulse) {
      showAlert('กรุณากรอกข้อมูล', 'ต้องกรอกค่าอย่างน้อย 1 ค่า (น้ำตาล / ความดัน / ชีพจร)', 'warning')
      return
    }
    setErrors(er)
    if (Object.values(er).some(Boolean)) return

    const body: Record<string, unknown> = {}
    if (bs)          { body.blood_sugar = Number(bs); body.meal_timing = meal_timing }
    if (sys && dia)  { body.systolic = Number(sys); body.diastolic = Number(dia) }
    if (pulse)         body.pulse = Number(pulse)
    if (note.trim())   body.note = note.trim()

    const url = isEdit
      ? `${API_BASE_URL}${API_ENDPOINTS.RECORD.PATIENT_EDIT}/${record.id}`
      : `${API_BASE_URL}${API_ENDPOINTS.RECORD.PATIENT_ADD}`

    setLoading(true)
    try {
      const res = await fetch(url, {
        method: isEdit ? 'PATCH' : 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${AuthToken.get() ?? ''}`,
        },
        body: JSON.stringify(body),
      })
      const json = await res.json().catch(() => null)
      if (res.ok && json?.success) {
        showAlert('สำเร็จ', json.message || 'บันทึกข้อมูลสำเร็จ', 'success')
        handleClose()
        onSaved()
      } else {
        showAlert('ไม่สำเร็จ', json?.message || 'บันทึกข้อมูลไม่สำเร็จ', 'error')
      }
    } catch {
      showAlert('ข้อผิดพลาด', 'ไม่สามารถเชื่อมต่อเซิร์ฟเวอร์ได้', 'error')
    } finally { setLoading(false) }
  }

  return (
    <Modal
      isOpen={isOpen}
      onClose={handleClose}
      title={isEdit ? 'แก้ไขข้อมูลสุขภาพ' : 'บันทึกข้อมูลสุขภาพ'}
      wrapperClassName="max-w-sm"
      icon={
        <span className={`material-symbols-outlined ${isEdit ? 'text-amber-500' : 'text-emerald-500'}`}
          style={{ fontVariationSettings: "'wght' 700", fontSize: '2.5rem' }}>
          {isEdit ? 'edit_document' : 'monitor_heart'}
        </span>
      }
    >
      <form onSubmit={handleSubmit} className="space-y-3">

        {/* น้ำตาล + ช่วงเวลาอาหาร */}
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
          <div className="space-y-1">
            <label className="text-xs font-bold text-gray-700 ml-1">น้ำตาล (mg/dL)</label>
            <InputText type="text" inputMode="numeric" icon="glucose"
              value={form.blood_sugar} disabled={loading} maxLength={3}
              placeholder="เช่น 120"
              onChange={e => set('blood_sugar')(numOnly(e.target.value))}
            />
            {errors.blood_sugar && <p className="text-xs text-red-500 font-bold ml-1">{errors.blood_sugar}</p>}
          </div>
          <div className="space-y-1">
            <label className="text-xs font-bold text-gray-700 ml-1">ช่วงเวลาอาหาร</label>
            <Dropdown
              options={[
                { value: 'before_meal', label: 'ก่อนอาหาร' },
                { value: 'after_meal',  label: 'หลังอาหาร' },
              ]}
              value={form.meal_timing || undefined}
              onChange={v => set('meal_timing')(v === form.meal_timing ? '' : v)}
              placeholder="เลือกช่วงเวลา"
              inModal
            />
            {errors.meal_timing && <p className="text-xs text-red-500 font-bold ml-1">{errors.meal_timing}</p>}
          </div>
        </div>

        {/* ความดัน */}
        <div className="grid grid-cols-2 gap-2">
          <div className="space-y-1">
            <label className="text-xs font-bold text-gray-700 ml-1">ความดันบน (SYS)</label>
            <InputText type="text" inputMode="numeric" icon="cardiology"
              value={form.systolic} disabled={loading} maxLength={3}
              placeholder="เช่น 120"
              onChange={e => set('systolic')(numOnly(e.target.value))}
            />
            {errors.systolic && <p className="text-xs text-red-500 font-bold ml-1">{errors.systolic}</p>}
          </div>
          <div className="space-y-1">
            <label className="text-xs font-bold text-gray-700 ml-1">ความดันล่าง (DIA)</label>
            <InputText type="text" inputMode="numeric" icon="cardiology"
              value={form.diastolic} disabled={loading} maxLength={3}
              placeholder="เช่น 80"
              onChange={e => set('diastolic')(numOnly(e.target.value))}
            />
            {errors.diastolic && <p className="text-xs text-red-500 font-bold ml-1">{errors.diastolic}</p>}
          </div>
        </div>

        {/* ชีพจร + หมายเหตุ */}
        <div className="grid grid-cols-2 gap-2">
          <div className="space-y-1">
            <label className="text-xs font-bold text-gray-700 ml-1">ชีพจร (bpm)</label>
            <InputText type="text" inputMode="numeric" icon="ecg_heart"
              value={form.pulse} disabled={loading} maxLength={3}
              placeholder="เช่น 72"
              onChange={e => set('pulse')(numOnly(e.target.value))}
            />
            {errors.pulse && <p className="text-xs text-red-500 font-bold ml-1">{errors.pulse}</p>}
          </div>
          <div className="space-y-1">
            <label className="text-xs font-bold text-gray-700 ml-1">หมายเหตุ</label>
            <InputText type="text" icon="note"
              value={form.note} disabled={loading}
              placeholder="ไม่บังคับ"
              onChange={e => set('note')(e.target.value)}
            />
          </div>
        </div>

        <div className="flex justify-center pt-2">
          <Button type="submit" variant="pastel" customWidth={200}
            loading={loading} disabled={loading}
            className="rounded-2xl bg-gradient-to-r from-emerald-400 to-teal-500 hover:from-emerald-500 hover:to-teal-600 text-white"
            icon="save"
          >
            บันทึก
          </Button>
        </div>
      </form>
    </Modal>
  )
}
