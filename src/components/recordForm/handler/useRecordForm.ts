'use client'

import { useState, useCallback } from 'react'
import { API_BASE_URL } from '@/global/globalApi'
import { apiFetch, checkAuth } from '@/global/globalAuth'
import { showAlert, showToast } from '@/global/globalSwal'
import type { RecordFormData, FormErrors } from './TYPE'
import { initForm, validateForm, buildBody } from './recordFormUtils'

interface Options {
  url: string                // endpoint path (ไม่รวม base)
  method: 'POST' | 'PATCH'
  withCid?: boolean          // true = staff กรอกให้ผู้ป่วย
  onSaved: () => void
  onClose: () => void
}

export function useRecordForm({ url, method, withCid = false, onSaved, onClose }: Options) {
  const [form, setForm]       = useState<RecordFormData>(initForm())
  const [errors, setErrors]   = useState<FormErrors>({})
  const [loading, setLoading] = useState(false)

  const set = (k: keyof RecordFormData) => (v: string) => {
    setForm(f => ({ ...f, [k]: v }))
    setErrors(e => ({ ...e, [k]: '' }))
  }

  const reset = useCallback((initial?: Partial<RecordFormData>) => {
    setForm(initForm(initial)); setErrors({})
  }, [])

  // ไม่ reset ตอนปิด — กันค่าวาปกลับเป็นค่าเดิม/ว่างระหว่าง animation ปิด
  // (เปิดใหม่ effect ใน modal จะ reset ให้อยู่แล้ว)
  const handleClose = () => onClose()

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    const er = validateForm(form, withCid)
    setErrors(er)
    if (Object.values(er).some(Boolean)) return

    if (!(await checkAuth())) return
    setLoading(true)
    try {
      const res = await apiFetch(`${API_BASE_URL}${url}`, {
        method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(buildBody(form, withCid)),
      })
      if (!res) return
      const json = await res.json().catch(() => null)
      if (res.ok && json?.success) {
        showToast(json.message || 'บันทึกข้อมูลสำเร็จ', 'success')
        handleClose()
        onSaved()
      } else {
        showAlert('ไม่สำเร็จ', json?.message || 'บันทึกข้อมูลไม่สำเร็จ', 'error')
      }
    } catch {
      showAlert('ข้อผิดพลาด', 'ไม่สามารถเชื่อมต่อเซิร์ฟเวอร์ได้', 'error')
    } finally { setLoading(false) }
  }

  return { form, errors, loading, set, reset, handleClose, handleSubmit }
}
