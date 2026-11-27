'use client'

import HeaderFiltersDate from '@/components/dataPicker/headerFiltersDate'
import Dropdown from '@/components/dropdown/mainDropdown'
import { InputText } from '@/components/input/text/mainInputText'
import type { StaffFilters } from '../types'

interface Props {
  pending: StaffFilters
  closeCal: number
  onUpdate: (patch: Partial<StaffFilters>) => void
  onSearch: () => void
  onReset: () => void
}

const labelCls = 'flex items-center gap-1.5 text-sm font-bold text-gray-700 mb-2'
const iconCls  = 'material-symbols-outlined text-emerald-500 text-xl'

const TIME_OPTIONS = Array.from({ length: 48 }, (_, i) => {
  const v = `${String(Math.floor(i / 2)).padStart(2, '0')}:${i % 2 ? '30' : '00'}`
  return { value: v, label: v }
})

export default function StaffRecordFilters({ pending, closeCal, onUpdate, onSearch, onReset }: Props) {
  const pick = (field: 'meal_timing' | 'time_from' | 'time_to') => (v: string) =>
    onUpdate({ [field]: v === pending[field] ? '' : v })

  return (
    <div className="bg-white rounded-xl border border-gray-200 p-4 shadow-sm">
      <div className="flex flex-wrap items-end gap-x-4 gap-y-3">

        <div className="w-full sm:w-52">
          <label className={labelCls}>
            <span className={iconCls}>badge</span>
            เลขบัตรประชาชน
          </label>
          <InputText type="text" inputMode="numeric" icon="badge"
            value={pending.cid} maxLength={13}
            placeholder="13 หลัก"
            onChange={e => onUpdate({ cid: e.target.value.replace(/\D/g, '').slice(0, 13) })}
          />
        </div>

        <div className="w-full sm:w-56">
          <label className={labelCls}>
            <span className={iconCls}>person_search</span>
            ชื่อผู้ป่วย
          </label>
          <InputText type="text" icon="person"
            value={pending.name}
            placeholder="ชื่อหรือนามสกุล"
            onChange={e => onUpdate({ name: e.target.value })}
          />
        </div>

        <div className="w-full sm:w-72">
          <HeaderFiltersDate
            label="วันที่เริ่มต้น"
            selectedDate={pending.date_from}
            onDateChange={v => onUpdate({ date_from: v })}
            closeCalendar={closeCal}
          />
        </div>

        <div className="w-full sm:w-72">
          <HeaderFiltersDate
            label="วันที่สิ้นสุด"
            selectedDate={pending.date_to}
            onDateChange={v => onUpdate({ date_to: v })}
            closeCalendar={closeCal}
          />
        </div>

        <div className="w-full sm:w-44">
          <label className={labelCls}>
            <span className={iconCls}>restaurant</span>
            ช่วงเวลาอาหาร
          </label>
          <Dropdown
            options={[
              { value: 'before_meal', label: 'ก่อนอาหาร' },
              { value: 'after_meal',  label: 'หลังอาหาร' },
            ]}
            value={pending.meal_timing || undefined}
            onChange={pick('meal_timing')}
            placeholder="ทั้งหมด"
          />
        </div>

        <div className="w-full sm:w-36">
          <label className={labelCls}>
            <span className={iconCls}>schedule</span>
            เวลาเริ่มต้น
          </label>
          <Dropdown
            options={TIME_OPTIONS}
            value={pending.time_from || undefined}
            onChange={pick('time_from')}
            placeholder="--:--"
            searchable
          />
        </div>

        <div className="w-full sm:w-36">
          <label className={labelCls}>
            <span className={iconCls}>schedule</span>
            เวลาสิ้นสุด
          </label>
          <Dropdown
            options={TIME_OPTIONS}
            value={pending.time_to || undefined}
            onChange={pick('time_to')}
            placeholder="--:--"
            searchable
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
