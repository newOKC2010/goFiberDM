'use client';

import { useState } from 'react';
import { Modal } from '@/components/modal/mainModal';
import { Button } from '@/components/buttonClick/mainButton';
import { InputText } from '@/components/input/text/mainInputText';
import { RegisterModalProps, RegisterRequest, RegisterErrors } from '@/app/auth/component/register/utils/types';
import { handleRegisterSubmit, emptyErrors } from '@/app/auth/component/register/handler/handlerRegister';

const THAI_REGEX = /^[ก-๙.\s]/;

const initForm = (): RegisterRequest => ({
  cid: '', first_name: '', last_name: '',
  gender: 'ชาย', birth_date: '', phone: '',
  email: '', role: 'patient',
});

export const RegisterModal = ({ isOpen, onClose }: RegisterModalProps) => {
  const [form, setForm]       = useState<RegisterRequest>(initForm);
  const [errors, setErrors]   = useState<RegisterErrors>(emptyErrors);
  const [loading, setLoading] = useState(false);

  const set = (field: keyof RegisterRequest) =>
    (val: string) => {
      setForm(f => ({ ...f, [field]: val }));
      setErrors(e => ({ ...e, [field]: '' }));
    };

  const handleClose = () => { setForm(initForm); setErrors(emptyErrors()); onClose(); };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    await handleRegisterSubmit(form, setErrors, setLoading, handleClose);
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
          <label className="text-xs font-bold text-gray-700 ml-1">เลขบัตรประชาชน</label>
          <InputText type="text" inputMode="numeric" icon="badge"
            value={form.cid} disabled={loading} maxLength={13}
            placeholder="เลขบัตรประชาชน 13 หลัก"
            onChange={e => set('cid')(e.target.value.replace(/\D/g, '').slice(0, 13))}
          />
          {errors.cid && <p className="text-xs text-red-500 font-bold ml-1">{errors.cid}</p>}
        </div>

        {/* ชื่อ / นามสกุล */}
        <div className="grid grid-cols-2 gap-2">
          <div className="space-y-1">
            <label className="text-xs font-bold text-gray-700 ml-1">ชื่อ</label>
            <InputText type="text" icon="person" value={form.first_name}
              placeholder="ชื่อ (ภาษาไทย)" disabled={loading}
              onChange={e => set('first_name')(e.target.value.replace(/[^ก-๙.\s]/g, ''))}
            />
            {errors.first_name && <p className="text-xs text-red-500 font-bold ml-1">{errors.first_name}</p>}
          </div>
          <div className="space-y-1">
            <label className="text-xs font-bold text-gray-700 ml-1">นามสกุล</label>
            <InputText type="text" icon="person" value={form.last_name}
              placeholder="นามสกุล (ภาษาไทย)" disabled={loading}
              onChange={e => set('last_name')(e.target.value.replace(/[^ก-๙.\s]/g, ''))}
            />
            {errors.last_name && <p className="text-xs text-red-500 font-bold ml-1">{errors.last_name}</p>}
          </div>
        </div>

        {/* เพศ / วันเกิด */}
        <div className="grid grid-cols-2 gap-2">
          <div className="space-y-1">
            <label className="text-xs font-bold text-gray-700 ml-1">เพศ</label>
            <select
              value={form.gender} disabled={loading}
              onChange={e => set('gender')(e.target.value)}
              className="w-full border border-gray-200 rounded-xl px-3 py-2 text-sm font-bold text-gray-700 bg-white focus:outline-none focus:ring-2 focus:ring-blue-300"
            >
              <option value="ชาย">ชาย</option>
              <option value="หญิง">หญิง</option>
            </select>
            {errors.gender && <p className="text-xs text-red-500 font-bold ml-1">{errors.gender}</p>}
          </div>
          <div className="space-y-1">
            <label className="text-xs font-bold text-gray-700 ml-1">วันเกิด (DD-MM-YYYY)</label>
            <InputText type="text" inputMode="numeric" icon="cake"
              value={form.birth_date} placeholder="เช่น 01-01-2000" disabled={loading}
              onChange={e => {
                let v = e.target.value.replace(/[^\d-]/g, '');
                // auto-insert dash
                if (v.length === 2 && !v.includes('-')) v += '-';
                else if (v.length === 5 && v.split('-').length === 2) v += '-';
                set('birth_date')(v.slice(0, 10));
              }}
            />
            {errors.birth_date && <p className="text-xs text-red-500 font-bold ml-1">{errors.birth_date}</p>}
          </div>
        </div>

        {/* เบอร์โทร */}
        <div className="space-y-1">
          <label className="text-xs font-bold text-gray-700 ml-1">เบอร์โทรศัพท์</label>
          <InputText type="text" inputMode="numeric" icon="phone"
            value={form.phone} placeholder="0812345678" disabled={loading} maxLength={10}
            onChange={e => set('phone')(e.target.value.replace(/\D/g, '').slice(0, 10))}
          />
          {errors.phone && <p className="text-xs text-red-500 font-bold ml-1">{errors.phone}</p>}
        </div>

        {/* อีเมล */}
        <div className="space-y-1">
          <label className="text-xs font-bold text-gray-700 ml-1">อีเมล</label>
          <InputText type="text" icon="mail"
            value={form.email} placeholder="name@example.com" disabled={loading}
            onChange={e => set('email')(e.target.value)}
          />
          {errors.email && <p className="text-xs text-red-500 font-bold ml-1">{errors.email}</p>}
        </div>

        {/* ประเภทผู้ใช้ */}
        <div className="space-y-1">
          <label className="text-xs font-bold text-gray-700 ml-1">ประเภทผู้ใช้</label>
          <select
            value={form.role} disabled={loading}
            onChange={e => set('role')(e.target.value)}
            className="w-full border border-gray-200 rounded-xl px-3 py-2 text-sm font-bold text-gray-700 bg-white focus:outline-none focus:ring-2 focus:ring-blue-300"
          >
            <option value="patient">ผู้ป่วย</option>
            <option value="staff">เจ้าหน้าที่</option>
          </select>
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
