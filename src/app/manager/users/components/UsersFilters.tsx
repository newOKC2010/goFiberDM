'use client'

import Dropdown from '@/components/dropdown/mainDropdown'
import { InputText } from '@/components/input/text/mainInputText'
import type { UserFilters } from '../types'

interface Props {
  pending: UserFilters
  onUpdate: (patch: Partial<UserFilters>) => void
  onSearch: () => void
  onReset: () => void
}

const labelCls = 'flex items-center gap-1.5 text-sm font-bold text-gray-700 mb-2'
const iconCls  = 'material-symbols-outlined text-emerald-500 text-xl'

export default function UsersFilters({ pending, onUpdate, onSearch, onReset }: Props) {
  const pick = (field: 'role' | 'status') => (v: string) =>
    onUpdate({ [field]: v === pending[field] ? '' : v })

  return (
    <div className="bg-white rounded-xl border border-gray-200 p-4 shadow-sm">
      <div className="flex flex-wrap items-end gap-x-4 gap-y-3">

        <div className="w-full sm:w-64">
          <label className={labelCls}>
            <span className={iconCls}>person_search</span>
            ชื่อผู้ใช้
          </label>
          <InputText type="text" icon="person"
            value={pending.name}
            placeholder="ชื่อหรือนามสกุล"
            onChange={e => onUpdate({ name: e.target.value })}
          />
        </div>

        <div className="w-full sm:w-44">
          <label className={labelCls}>
            <span className={iconCls}>badge</span>
            ประเภทผู้ใช้
          </label>
          <Dropdown
            options={[
              { value: 'patient', label: 'ผู้ป่วย' },
              { value: 'staff',   label: 'เจ้าหน้าที่' },
            ]}
            value={pending.role || undefined}
            onChange={pick('role')}
            placeholder="ทั้งหมด"
          />
        </div>

        <div className="w-full sm:w-44">
          <label className={labelCls}>
            <span className={iconCls}>toggle_on</span>
            สถานะ
          </label>
          <Dropdown
            options={[
              { value: 'true',  label: 'ใช้งาน' },
              { value: 'false', label: 'ระงับ' },
            ]}
            value={pending.status || undefined}
            onChange={pick('status')}
            placeholder="ทั้งหมด"
          />
        </div>

        <div className="flex gap-2 ml-auto">
          <button onClick={onReset}
            className="px-6 py-2.5 text-sm font-bold text-gray-600 bg-gray-100 hover:bg-gray-200 rounded-lg transition-colors cursor-pointer flex items-center gap-1.5">
            <span className="material-symbols-outlined text-lg">restart_alt</span>
            ล้าง
          </button>
          <button onClick={onSearch}
            className="px-6 py-2.5 text-sm font-bold text-white bg-emerald-500 hover:bg-emerald-600 rounded-lg transition-colors cursor-pointer flex items-center gap-1.5 shadow-sm">
            <span className="material-symbols-outlined text-lg">search</span>
            ค้นหา
          </button>
        </div>

      </div>
    </div>
  )
}
