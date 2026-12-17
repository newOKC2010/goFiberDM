'use client'

import HeaderFiltersDate from '@/components/dataPicker/headerFiltersDate'
import Dropdown from '@/components/dropdown/mainDropdown'
import type { Patient, TrendQuery } from '../types'

interface Props {
  pending: TrendQuery
  patients: Patient[]
  isAdmin: boolean          // false = ไม่ให้เลือกผู้ป่วย (ดูของตัวเอง)
  closeCal: number
  onUpdate: (patch: Partial<TrendQuery>) => void
  onSearch: () => void
  onReset: () => void
}

export default function TrendFilters({ pending, patients, isAdmin, closeCal, onUpdate, onSearch, onReset }: Props) {
  return (
    <div className="bg-white rounded-xl border border-gray-200 p-4 shadow-sm">
      <div className="flex flex-wrap items-end gap-x-4 gap-y-3">
        {isAdmin && (
          <div className="w-full sm:w-96">
            <label className="flex items-center gap-1.5 text-sm font-bold text-gray-700 mb-2">
              <span className="material-symbols-outlined text-emerald-500 text-xl">person_search</span>
              ผู้ป่วย
              <span className="text-red-500">*</span>
            </label>
            {/* ค้นได้ทั้งชื่อและเลขบัตร (อยู่ใน label) */}
            <Dropdown
              options={patients.map(p => ({ value: p.cid, label: `${p.name} (${p.cid})` }))}
              value={pending.cid || undefined}
              onChange={v => onUpdate({ cid: v })}
              placeholder="เลือกผู้ป่วย (ค้นด้วยชื่อหรือเลขบัตร)"
              searchable
            />
          </div>
        )}

        <div className="w-full sm:w-72">
          <HeaderFiltersDate
            label="วันที่เริ่มต้น *"
            selectedDate={pending.date_from}
            onDateChange={v => onUpdate({ date_from: v })}
            closeCalendar={closeCal}
          />
        </div>

        <div className="w-full sm:w-72">
          <HeaderFiltersDate
            label="วันที่สิ้นสุด *"
            selectedDate={pending.date_to}
            onDateChange={v => onUpdate({ date_to: v })}
            closeCalendar={closeCal}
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
