'use client'

import { useEffect } from 'react'
import { Modal } from '@/components/modal/mainModal'
import { Button } from '@/components/buttonClick/mainButton'
import { API_ENDPOINTS } from '@/global/globalApi'
import { useRecordForm } from '@/components/recordForm/handler/useRecordForm'
import { RecordFormFields } from '@/components/recordForm/component/RecordFormFields'
import type { RecordFormData } from '@/components/recordForm/handler/TYPE'
import type { RecordItem } from '../types'

interface Props {
  isOpen: boolean
  onClose: () => void
  onSaved: () => void
  record?: RecordItem | null   // มี = แก้ไข, ไม่มี = เพิ่มใหม่
}

const fromRecord = (r: RecordItem): Partial<RecordFormData> => ({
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

export default function RecordFormModal({ isOpen, onClose, onSaved, record }: Props) {
  const isEdit = !!record
  const { form, errors, loading, set, reset, handleClose, handleSubmit } = useRecordForm({
    url: isEdit
      ? `${API_ENDPOINTS.RECORD.PATIENT_EDIT}/${record.id}`
      : API_ENDPOINTS.RECORD.PATIENT_ADD,
    method: isEdit ? 'PATCH' : 'POST',
    onSaved, onClose,
  })

  // เปิด modal → เติมค่าเดิมถ้าเป็นแก้ไข
  useEffect(() => { if (isOpen) reset(record ? fromRecord(record) : undefined) }, [isOpen, record, reset])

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
