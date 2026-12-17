'use client'

import { useEffect, useState } from 'react'
import { Modal } from '@/components/modal/mainModal'
import { Button } from '@/components/buttonClick/mainButton'
import { InputText } from '@/components/input/text/mainInputText'
import Dropdown from '@/components/dropdown/mainDropdown'
import { API_BASE_URL, API_ENDPOINTS } from '@/global/globalApi'
import { apiFetch } from '@/global/globalAuth'
import { useRecordForm } from '@/components/recordForm/handler/useRecordForm'
import { RecordFormFields, Field } from '@/components/recordForm/component/RecordFormFields'
import type { RecordFormData } from '@/components/recordForm/handler/TYPE'
import type { StaffRecordItem } from '../types'

interface Props {
  isOpen: boolean
  onClose: () => void
  onSaved: () => void
  record?: StaffRecordItem | null   // มี = แก้ไข, ไม่มี = เพิ่มใหม่
}

const fromRecord = (r: StaffRecordItem): Partial<RecordFormData> => ({
  cid:         r.patient_cid ?? '',
  blood_sugar: r.blood_sugar?.toString() ?? '',
  meal_timing: r.meal_timing ?? '',
  systolic:    r.systolic?.toString() ?? '',
  diastolic:   r.diastolic?.toString() ?? '',
  pulse:       r.pulse?.toString() ?? '',
  weight:      r.weight?.toString() ?? '',
  waist:       r.waist?.toString() ?? '',
  height:      r.height?.toString() ?? '',
  note:        r.note ?? '',
})

// staff/admin บันทึก/แก้ไขข้อมูลสุขภาพให้ผู้ป่วย
export default function StaffRecordFormModal({ isOpen, onClose, onSaved, record }: Props) {
  const isEdit = !!record
  const { form, errors, loading, set, reset, handleClose, handleSubmit } = useRecordForm({
    url: isEdit
      ? `${API_ENDPOINTS.RECORD.STAFF_EDIT}/${record.id}`
      : API_ENDPOINTS.RECORD.STAFF_ADD,
    method: isEdit ? 'PATCH' : 'POST',
    withCid: true,
    onSaved, onClose,
  })

  // เปิด modal → เติมค่าเดิมถ้าเป็นแก้ไข
  useEffect(() => { if (isOpen) reset(record ? fromRecord(record) : undefined) }, [isOpen, record, reset])

  // โหลดรายชื่อผู้ป่วยสำหรับ dropdown (เฉพาะโหมดเพิ่ม — โหลดครั้งเดียวพอ)
  const [patients, setPatients] = useState<{ cid: string; name: string }[]>([])
  useEffect(() => {
    if (!isOpen || isEdit || patients.length) return
    apiFetch(`${API_BASE_URL}${API_ENDPOINTS.RECORD.STAFF_PATIENTS}`)
      .then(r => r?.json())
      .then(j => { if (j?.success) setPatients(j.patients) })
      .catch(() => {})
  }, [isOpen, isEdit, patients.length])

  return (
    <Modal
      isOpen={isOpen}
      onClose={handleClose}
      title={isEdit ? 'แก้ไขข้อมูลของคนไข้' : 'บันทึกข้อมูลให้คนไข้'}
      wrapperClassName="max-w-sm"
      icon={
        <span className={`material-symbols-outlined ${isEdit ? 'text-amber-500' : 'text-emerald-500'}`}
          style={{ fontVariationSettings: "'wght' 700", fontSize: '2.5rem' }}>
          {isEdit ? 'edit_document' : 'patient_list'}
        </span>
      }
    >
      <form onSubmit={handleSubmit} className="space-y-3">

        {/* เลขบัตรผู้ป่วย — แก้ไขได้เฉพาะค่าสุขภาพ เปลี่ยนคนไข้ไม่ได้ */}
        <Field label="เลขบัตรประชาชนผู้ป่วย" required error={errors.cid}>
          {isEdit ? (
            <InputText type="text" inputMode="numeric" icon="badge"
              value={form.cid} disabled maxLength={13} placeholder="13 หลัก" />
          ) : (
            <Dropdown
              options={patients.map(p => ({ value: p.cid, label: `${p.name} (${p.cid})` }))}
              value={form.cid || undefined}
              onChange={v => set('cid')(v)}
              placeholder="เลือกผู้ป่วย (ค้นด้วยชื่อหรือเลขบัตร)"
              searchable inModal
            />
          )}
        </Field>

        <RecordFormFields form={form} errors={errors} loading={loading} onChange={set} />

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
