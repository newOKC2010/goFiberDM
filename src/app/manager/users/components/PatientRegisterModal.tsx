'use client'

import { useState } from 'react'
import { Modal } from '@/components/modal/mainModal'
import { Button } from '@/components/buttonClick/mainButton'
import { InputText } from '@/components/input/text/mainInputText'
import Dropdown from '@/components/dropdown/mainDropdown'
import { DropdownOption } from '@/components/dropdown/handler/TYPE'
import { API_BASE_URL, API_ENDPOINTS } from '@/global/globalApi'
import { apiFetch, checkAuth } from '@/global/globalAuth'
import { showAlert, showToast } from '@/global/globalSwal'

interface Props {
  isOpen: boolean
  onClose: () => void
  onSaved?: () => void
}

const initForm = () => ({
  cid: '', first_name: '', last_name: '',
  gender: 'ชาย', phone: '',
})

// ─── birth date options (เหมือน RegisterModal หน้า auth) ───
const DAYS: DropdownOption[] = Array.from({ length: 31 }, (_, i) => {
  const v = String(i + 1).padStart(2, '0')
  return { value: v, label: v }
})
const MONTHS: DropdownOption[] = [
  'มกราคม','กุมภาพันธ์','มีนาคม','เมษายน','พฤษภาคม','มิถุนายน',
  'กรกฎาคม','สิงหาคม','กันยายน','ตุลาคม','พฤศจิกายน','ธันวาคม'
].map((m, i) => ({ value: String(i + 1).padStart(2, '0'), label: m }))
const CURRENT_BE = new Date().getFullYear() + 543
const YEARS: DropdownOption[] = Array.from(
  { length: CURRENT_BE - 2300 + 1 },
  (_, i) => { const y = CURRENT_BE - i; return { value: String(y), label: String(y) } }
)

const THAI_REGEX  = /^[ก-๙.\s]+$/

export default function PatientRegisterModal({ isOpen, onClose, onSaved }: Props) {
  const [form, setForm]       = useState(initForm)
  const [errors, setErrors]   = useState<Record<string, string>>({})
  const [loading, setLoading] = useState(false)
  const [birth, setBirth]     = useState({ day: '', month: '', year: '' })

  // reset ฟอร์มทุกครั้งที่ modal เปิด (adjust state during render)
  const [wasOpen, setWasOpen] = useState(false)
  if (isOpen !== wasOpen) {
    setWasOpen(isOpen)
    if (isOpen) {
      setForm(initForm()); setErrors({}); setBirth({ day: '', month: '', year: '' })
    }
  }

  const set = (k: keyof ReturnType<typeof initForm>) => (v: string) => {
    setForm(f => ({ ...f, [k]: v }))
    setErrors(e => ({ ...e, [k]: '' }))
  }

  const handleClose = () => { setForm(initForm()); setErrors({}); setBirth({ day: '', month: '', year: '' }); onClose() }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    const { cid, first_name, last_name, gender, phone } = form
    const birth_date = birth.day && birth.month && birth.year
      ? `${birth.day}-${birth.month}-${parseInt(birth.year) - 543}`
      : ''

    const er: Record<string, string> = {}
    if (!cid)                            er.cid        = 'กรุณากรอกเลขบัตรประชาชน'
    else if (cid.length !== 13)          er.cid        = 'ต้องเป็นตัวเลข 13 หลัก'
    if (!first_name.trim())              er.first_name = 'กรุณากรอกชื่อ'
    else if (!THAI_REGEX.test(first_name.trim())) er.first_name = 'ใส่ได้เฉพาะภาษาไทย'
    if (!last_name.trim())               er.last_name  = 'กรุณากรอกนามสกุล'
    else if (!THAI_REGEX.test(last_name.trim()))  er.last_name  = 'ใส่ได้เฉพาะภาษาไทย'
    if (!gender)                         er.gender     = 'กรุณาเลือกเพศ'
    if (!birth_date)                     er.birth_date = 'กรุณาเลือกวันเกิดให้ครบ'
    if (!phone)                          er.phone      = 'กรุณากรอกเบอร์โทร'
    else if (!/^\d{9,10}$/.test(phone))  er.phone      = 'เบอร์โทร 9-10 หลัก'

    setErrors(er)
    if (Object.values(er).some(Boolean)) return

    const body = {
      cid, first_name: first_name.trim(), last_name: last_name.trim(),
      gender, birth_date, phone,
    }

    if (!(await checkAuth())) return
    setLoading(true)
    try {
      const res = await apiFetch(`${API_BASE_URL}${API_ENDPOINTS.USERS.REGISTER}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
      })
      if (!res) return
      const json = await res.json().catch(() => null)
      if (res.ok && json?.success) {
        showToast(json.message || 'เพิ่มข้อมูลผู้ป่วยสำเร็จ', 'success')
        handleClose()
        onSaved?.()
      } else {
        showAlert('ไม่สำเร็จ', json?.message || 'เพิ่มข้อมูลไม่สำเร็จ', 'error')
      }
    } catch {
      showAlert('ข้อผิดพลาด', 'ไม่สามารถเชื่อมต่อเซิร์ฟเวอร์ได้', 'error')
    } finally { setLoading(false) }
  }

  return (
    <Modal
      isOpen={isOpen}
      onClose={handleClose}
      title="ลงทะเบียนผู้ป่วย"
      contentClassName="!bg-white"
      icon={
        <span className="material-symbols-outlined text-emerald-500"
          style={{ fontVariationSettings: "'wght' 700", fontSize: '2.5rem' }}>
          person_add
        </span>
      }
    >
      <form onSubmit={handleSubmit} className="space-y-3">

        {/* CID */}
        <div className="space-y-1">
          <label className="text-xs font-bold text-gray-700 ml-1">เลขบัตรประชาชน <span className="text-red-500">*</span></label>
          <InputText type="text" inputMode="numeric" icon="badge"
            value={form.cid} disabled={loading} maxLength={13}
            placeholder="เลขบัตรประชาชน 13 หลัก"
            onChange={e => set('cid')(e.target.value.replace(/\D/g, '').slice(0, 13))}
          />
          {errors.cid && <p className="text-xs text-red-500 font-bold ml-1">{errors.cid}</p>}
        </div>

        {/* ชื่อ / นามสกุล */}
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
          <div className="space-y-1">
            <label className="text-xs font-bold text-gray-700 ml-1">ชื่อ <span className="text-red-500">*</span></label>
            <InputText type="text" icon="person" value={form.first_name}
              placeholder="ชื่อ (ภาษาไทย)" disabled={loading}
              onChange={e => set('first_name')(e.target.value.replace(/[^ก-๙.\s]/g, ''))}
            />
            {errors.first_name && <p className="text-xs text-red-500 font-bold ml-1">{errors.first_name}</p>}
          </div>
          <div className="space-y-1">
            <label className="text-xs font-bold text-gray-700 ml-1">นามสกุล <span className="text-red-500">*</span></label>
            <InputText type="text" icon="person" value={form.last_name}
              placeholder="นามสกุล (ภาษาไทย)" disabled={loading}
              onChange={e => set('last_name')(e.target.value.replace(/[^ก-๙.\s]/g, ''))}
            />
            {errors.last_name && <p className="text-xs text-red-500 font-bold ml-1">{errors.last_name}</p>}
          </div>
        </div>

        {/* เพศ / วันเกิด */}
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
          <div className="space-y-1">
            <label className="text-xs font-bold text-gray-700 ml-1">เพศ <span className="text-red-500">*</span></label>
            <Dropdown
              options={[
                { value: 'ชาย',  label: 'ชาย' },
                { value: 'หญิง', label: 'หญิง' },
              ] as DropdownOption[]}
              value={form.gender}
              onChange={set('gender')}
              placeholder="เลือกเพศ"
              inModal
            />
            {errors.gender && <p className="text-xs text-red-500 font-bold ml-1">{errors.gender}</p>}
          </div>
          <div className="space-y-1 col-span-full">
            <label className="text-xs font-bold text-gray-700 ml-1">วันเกิด <span className="text-red-500">*</span></label>
            <div className="grid grid-cols-3 gap-1">
              <Dropdown options={DAYS}   value={birth.day}   onChange={v => setBirth(b => ({...b, day:   v}))} placeholder="วัน"   inModal searchable />
              <Dropdown options={MONTHS} value={birth.month} onChange={v => setBirth(b => ({...b, month: v}))} placeholder="เดือน" inModal searchable />
              <Dropdown options={YEARS}  value={birth.year}  onChange={v => setBirth(b => ({...b, year:  v}))} placeholder="ปี"    inModal searchable />
            </div>
            {errors.birth_date && <p className="text-xs text-red-500 font-bold ml-1">{errors.birth_date}</p>}
          </div>
        </div>

        {/* เบอร์โทร */}
        <div className="space-y-1">
          <label className="text-xs font-bold text-gray-700 ml-1">เบอร์โทรศัพท์ <span className="text-red-500">*</span></label>
          <InputText type="text" inputMode="numeric" icon="phone"
            value={form.phone} placeholder="0812345678" disabled={loading} maxLength={10}
            onChange={e => set('phone')(e.target.value.replace(/\D/g, '').slice(0, 10))}
          />
          {errors.phone && <p className="text-xs text-red-500 font-bold ml-1">{errors.phone}</p>}
        </div>

        <div className="flex justify-center pt-2">
          <Button type="submit" variant="pastel" customWidth={200}
            loading={loading} disabled={loading}
            className="rounded-2xl bg-gradient-to-r from-emerald-400 to-teal-500 hover:from-emerald-500 hover:to-teal-600 text-white"
            icon="how_to_reg"
          >
            ลงทะเบียน
          </Button>
        </div>
      </form>
    </Modal>
  )
}
