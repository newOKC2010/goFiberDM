'use client'

import Table from '@/components/table/mainTable'
import Pagination from '@/components/pagination/mainPagination'
import Dropdown from '@/components/dropdown/mainDropdown'
import type { StaffRecordItem } from '../types'
import { MEAL_LABELS, fmtDT, isAbnormal, isSugarAbnormal, isBpAbnormal } from '../utils'

interface Props {
  data: StaffRecordItem[]
  total: number
  page: number
  limit: number
  loading: boolean
  onPageChange: (p: number) => void
  onLimitChange: (n: number) => void
  onEdit?: (r: StaffRecordItem) => void
}

const columns = [
  { key: 'id',           label: '#',               render: (r: StaffRecordItem) => r.id },
  { key: 'patient_name', label: 'ผู้ป่วย',          render: (r: StaffRecordItem) => r.patient_name },
  { key: 'patient_cid',  label: 'เลขบัตรประชาชน',   render: (r: StaffRecordItem) => r.patient_cid },
  { key: 'recorded_at',  label: 'วันที่/เวลา',      render: (r: StaffRecordItem) => fmtDT(r.recorded_at) },
  { key: 'blood_sugar',  label: 'น้ำตาล (mg/dL)',   render: (r: StaffRecordItem) => r.blood_sugar == null ? '-' : (
      <span className={isSugarAbnormal(r.blood_sugar) ? 'text-red-600' : ''}>{r.blood_sugar}</span>
    ) },
  { key: 'meal_timing',  label: 'ช่วงเวลา',         render: (r: StaffRecordItem) => r.meal_timing ? (MEAL_LABELS[r.meal_timing] ?? r.meal_timing) : '-' },
  { key: 'bp',           label: 'ความดัน (mmHg)',   render: (r: StaffRecordItem) => r.systolic != null && r.diastolic != null ? (
      <span className={isBpAbnormal(r.systolic, r.diastolic) ? 'text-red-600' : ''}>{r.systolic}/{r.diastolic}</span>
    ) : '-' },
  { key: 'pulse',        label: 'ชีพจร (bpm)',      render: (r: StaffRecordItem) => r.pulse ?? '-' },
  { key: 'weight',       label: 'น้ำหนัก (kg)',      render: (r: StaffRecordItem) => r.weight ?? '-' },
  { key: 'waist',        label: 'รอบเอว (cm)',       render: (r: StaffRecordItem) => r.waist ?? '-' },
  { key: 'height',       label: 'ส่วนสูง (cm)',      render: (r: StaffRecordItem) => r.height ?? '-' },
  { key: 'note',         label: 'หมายเหตุ',         render: (r: StaffRecordItem) => r.note ?? '-' },
  { key: 'recorded_by',  label: 'บันทึกโดย',        render: (r: StaffRecordItem) => r.recorded_by },
]

export default function StaffRecordTable({ data, total, page, limit, loading, onPageChange, onLimitChange, onEdit }: Props) {
  const totalPages = Math.max(1, Math.ceil(total / limit))

  return (
    <div className="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
      <div className="flex items-center justify-between px-4 py-3 border-b border-gray-100">
        <span className="text-sm text-gray-500 font-bold">
          {!loading && `ทั้งหมด ${total.toLocaleString()} รายการ`}
        </span>
        <div className="flex items-center gap-2">
          <span className="text-sm font-bold text-gray-600">แสดง</span>
          <div className="w-32">
            <Dropdown
              options={[5, 10, 20].map(n => ({ value: String(n), label: `${n} แถว` }))}
              value={String(limit)}
              onChange={v => onLimitChange(Number(v))}
              placeholder="5 แถว"
            />
          </div>
        </div>
      </div>

      <Table columns={columns} data={data} loading={loading} getItemId={r => r.id}
        onEdit={onEdit}
        getRowClassName={r => isAbnormal(r) ? 'bg-red-50 hover:bg-red-100' : ''} />
      {!loading && data.length > 0 && (
        <div className="px-4 py-3 border-t border-gray-100">
          <Pagination
            paginationData={{ count: data.length, total_count: total, total_pages: totalPages, current_page: page }}
            onPageChange={onPageChange}
            loading={loading}
          />
        </div>
      )}
    </div>
  )
}
