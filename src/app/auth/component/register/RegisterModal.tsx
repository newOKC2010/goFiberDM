'use client';

import { useState } from 'react';
import { Modal } from '@/components/modal/mainModal';
import { Button } from '@/components/buttonClick/mainButton';
import { InputText } from '@/components/input/text/mainInputText';
import Dropdown from '@/components/dropdown/mainDropdown';
import { DropdownOption } from '@/components/dropdown/handler/TYPE';
import { RegisterModalProps, RegisterRequest, RegisterErrors } from '@/app/auth/component/register/utils/types';
import { handleRegisterSubmit, emptyErrors } from '@/app/auth/component/register/handler/handlerRegister';

const THAI_REGEX = /^[ก-๙.\s]/;

// ─── birth date options ───────────────────────────────────────
const DAYS: DropdownOption[] = Array.from({ length: 31 }, (_, i) => {
  const v = String(i + 1).padStart(2, '0');
  return { value: v, label: v };
});

const MONTHS: DropdownOption[] = [
  'มกราคม','กุมภาพันธ์','มีนาคม','เมษายน','พฤษภาคม','มิถุนายน',
  'กรกฎาคม','สิงหาคม','กันยายน','ตุลาคม','พฤศจิกายน','ธันวาคม'
].map((m, i) => ({ value: String(i + 1).padStart(2, '0'), label: m }));

const CURRENT_BE = new Date().getFullYear() + 543; // ปี พ.ศ. ปัจจุบัน
const YEARS: DropdownOption[] = Array.from(
  { length: CURRENT_BE - 2300 + 1 },
  (_, i) => { const y = CURRENT_BE - i; return { value: String(y), label: String(y) }; }
);

const initForm = (): RegisterRequest => ({
  cid: '', first_name: '', last_name: '',
  gender: 'ชาย', birth_date: '', phone: '',
  email: '', role: 'patient',
});

export const RegisterModal = ({ isOpen, onClose }: RegisterModalProps) => {
  const [form, setForm]       = useState<RegisterRequest>(initForm);
  const [errors, setErrors]   = useState<RegisterErrors>(emptyErrors);
  const [loading, setLoading] = useState(false);
  const [birth, setBirth]     = useState({ day: '', month: '', year: '' });

  const set = (field: keyof RegisterRequest) =>
    (val: string) => {
      setForm(f => ({ ...f, [field]: val }));
      setErrors(e => ({ ...e, [field]: '' }));
    };

  const handleClose = () => {
    setForm(initForm);
    setErrors(emptyErrors());
    setBirth({ day: '', month: '', year: '' });
    onClose();
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    // backend expects ค.ศ. (CE) — แปลง พ.ศ. → ค.ศ. ตอนส่ง
    const birth_date = birth.day && birth.month && birth.year
      ? `${birth.day}-${birth.month}-${parseInt(birth.year) - 543}`
      : '';
    await handleRegisterSubmit({ ...form, birth_date }, setErrors, setLoading, handleClose);
  };

  return (
    <Modal
      isOpen={isOpen}
      onClose={handleClose}
      title="สมัครใช้งาน"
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

        {/* ชื่อ / นามสกุล — stack บน mobile, 2col บน sm+ */}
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

        {/* เพศ / วันเกิด — stack บน mobile, 2col บน sm+ */}
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
          <div className="space-y-1">
            <label className="text-xs font-bold text-gray-700 ml-1 cursor-pointer">เพศ <span className="text-red-500">*</span></label>
            <Dropdown
              options={[
                { value: 'ชาย',   label: 'ชาย' },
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

        {/* อีเมล */}
        <div className="space-y-1">
          <label className="text-xs font-bold text-gray-700 ml-1">อีเมล <span className="text-red-500">*</span></label>
          <InputText type="text" icon="mail"
            value={form.email} placeholder="name@example.com" disabled={loading}
            onChange={e => set('email')(e.target.value)}
          />
          {errors.email && <p className="text-xs text-red-500 font-bold ml-1">{errors.email}</p>}
        </div>

        {/* ประเภทผู้ใช้ */}
        <div className="space-y-1">
          <label className="text-xs font-bold text-gray-700 ml-1">ประเภทผู้ใช้ <span className="text-red-500">*</span></label>
          <Dropdown
            options={[
              { value: 'patient', label: 'ผู้ป่วย' },
              { value: 'staff',   label: 'เจ้าหน้าที่' },
            ] as DropdownOption[]}
            value={form.role}
            onChange={set('role')}
            placeholder="เลือกประเภท"
            inModal
          />
          {errors.role && <p className="text-xs text-red-500 font-bold ml-1">{errors.role}</p>}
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
  );
};
