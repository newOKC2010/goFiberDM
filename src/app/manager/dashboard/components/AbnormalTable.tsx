'use client'

import Table from '@/components/table/mainTable'
import type { StaffRecordItem } from '../../record/types'
import { MEAL_LABELS, fmtDT, isSugarAbnormal, isBpAbnormal } from '../../record/utils'

const red = (bad: boolean) => bad ? 'text-red-600' : ''

interface Props {
  data: StaffRecordItem[]
  loading: boolean
  onPick?: (cid: string) => void   // คลิกชื่อผู้ป่วย → ดูแนวโน้มของคนนั้น
}

export default function AbnormalTable({ data, loading, onPick }: Props) {
  const columns = [
    { key: 'patient_name', label: 'ผู้ป่วย',         render: (r: StaffRecordItem) => onPick ? (
        <button onClick={() => onPick(r.patient_cid)} title="ดูแนวโน้มของผู้ป่วยคนนี้"
          className="font-bold text-emerald-700 hover:text-emerald-900 hover:underline cursor-pointer">
          {r.patient_name}
        </button>
      ) : r.patient_name },
    { key: 'patient_cid',  label: 'เลขบัตรประชาชน',  render: (r: StaffRecordItem) => r.patient_cid },
    { key: 'recorded_at',  label: 'วันที่/เวลา',     render: (r: StaffRecordItem) => fmtDT(r.recorded_at) },
    { key: 'blood_sugar',  label: 'น้ำตาล (mg/dL)',  render: (r: StaffRecordItem) => r.blood_sugar == null ? '-' : (
        <span className={red(isSugarAbnormal(r.blood_sugar))}>{r.blood_sugar}</span>
      ) },
    { key: 'meal_timing',  label: 'ช่วงเวลา',        render: (r: StaffRecordItem) => r.meal_timing ? (MEAL_LABELS[r.meal_timing] ?? r.meal_timing) : '-' },
    { key: 'bp',           label: 'ความดัน (mmHg)',  render: (r: StaffRecordItem) => r.systolic != null && r.diastolic != null ? (
        <span className={red(isBpAbnormal(r.systolic, r.diastolic))}>{r.systolic}/{r.diastolic}</span>
      ) : '-' },
    { key: 'pulse',        label: 'ชีพจร (bpm)',     render: (r: StaffRecordItem) => r.pulse ?? '-' },
    { key: 'recorded_by',  label: 'บันทึกโดย',       render: (r: StaffRecordItem) => r.recorded_by },
  ]

  return (
    <div className="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
      <div className="flex items-center gap-2 px-4 py-3 border-b border-gray-100">
        <span className="material-symbols-outlined text-red-500 text-xl">warning</span>
        <h2 className="text-sm font-bold text-gray-700">ค่าเกินเกณฑ์ล่าสุด</h2>
        {!loading && <span className="text-xs font-bold text-gray-400">({data.length} รายการ)</span>}
      </div>
      <Table columns={columns} data={data} loading={loading} getItemId={r => r.id} />
    </div>
  )
}
