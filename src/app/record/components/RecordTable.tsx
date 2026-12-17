'use client'

import Table from '@/components/table/mainTable'
import Pagination from '@/components/pagination/mainPagination'
import Dropdown from '@/components/dropdown/mainDropdown'
import type { RecordItem } from '../types'
import { MEAL_LABELS, fmtDT, isAbnormal, isSugarAbnormal, isBpAbnormal } from '../utils'

interface Props {
  data: RecordItem[]
  total: number
  page: number
  limit: number
  loading: boolean
  onPageChange: (p: number) => void
  onLimitChange: (n: number) => void
  onEdit: (r: RecordItem) => void
}

const columns = [
  { key: 'id',          label: '#',              render: (r: RecordItem) => r.id },
  { key: 'recorded_at', label: 'วันที่/เวลา',    render: (r: RecordItem) => fmtDT(r.recorded_at) },
  { key: 'blood_sugar', label: 'น้ำตาล (mg/dL)', render: (r: RecordItem) => r.blood_sugar == null ? '-' : (
      <span className={isSugarAbnormal(r.blood_sugar) ? 'text-red-600' : ''}>{r.blood_sugar}</span>
    ) },
  { key: 'meal_timing', label: 'ช่วงเวลา',       render: (r: RecordItem) => r.meal_timing ? (MEAL_LABELS[r.meal_timing] ?? r.meal_timing) : '-' },
  { key: 'bp',          label: 'ความดัน (mmHg)',  render: (r: RecordItem) => r.systolic != null && r.diastolic != null ? (
      <span className={isBpAbnormal(r.systolic, r.diastolic) ? 'text-red-600' : ''}>{r.systolic}/{r.diastolic}</span>
    ) : '-' },
  { key: 'pulse',       label: 'ชีพจร (bpm)',     render: (r: RecordItem) => r.pulse ?? '-' },
  { key: 'weight',      label: 'น้ำหนัก (kg)',     render: (r: RecordItem) => r.weight ?? '-' },
  { key: 'waist',       label: 'รอบเอว (cm)',      render: (r: RecordItem) => r.waist ?? '-' },
  { key: 'height',      label: 'ส่วนสูง (cm)',     render: (r: RecordItem) => r.height ?? '-' },
  { key: 'note',        label: 'หมายเหตุ',        render: (r: RecordItem) => r.note ?? '-' },
  { key: 'recorded_by', label: 'บันทึกโดย',       render: (r: RecordItem) => r.recorded_by },
]

export default function RecordTable({ data, total, page, limit, loading, onPageChange, onLimitChange, onEdit }: Props) {
  const totalPages = Math.max(1, Math.ceil(total / limit))

  return (
    <div className="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
      {/* Toolbar */}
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
