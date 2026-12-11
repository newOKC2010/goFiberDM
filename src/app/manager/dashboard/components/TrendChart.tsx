'use client'

import { useState } from 'react'
import {
  CartesianGrid, Legend, Line, LineChart, ReferenceLine,
  ResponsiveContainer, Tooltip, XAxis, YAxis,
} from 'recharts'
import TableLoading from '@/components/table/component/TableLoading'
import { Modal } from '@/components/modal/mainModal'
import { formatThaiDate } from '@/components/dataPicker/handler/datePickerHandlers'
import type { TrendRow } from '../types'

type ValueKey =
  | 'avg_sugar_before' | 'avg_sugar_after' | 'avg_systolic' | 'avg_diastolic'
  | 'avg_weight' | 'avg_waist'

interface Props {
  title: string
  icon: string
  unit: string
  data: TrendRow[] | null   // null = ยังไม่ได้เลือกผู้ป่วย
  loading: boolean
  lines: { key: ValueKey; label: string; color: string }[]
  limits?: { y: number; label: string }[]   // เส้นเกณฑ์ผิดปกติ
  criteria?: string                          // ข้อความเกณฑ์ปกติ มุมขวาบน
}

const DAY_WIDTH = 90   // px ต่อ 1 วันบนแกน X (พอดีป้าย DD/MM/พ.ศ.)

// YYYY-MM-DD → DD/MM/พ.ศ.
const shortDate = (d: string) => {
  const [y, m, day] = d.split('-')
  return `${day}/${m}/${Number(y) + 543}`
}

export default function TrendChart({ title, icon, unit, data, loading, lines, limits = [], criteria }: Props) {
  const [expand, setExpand] = useState(false)
  // เอาเฉพาะวันที่มีข้อมูลของกราฟนี้
  const rows = (data ?? []).filter(d => lines.some(l => d[l.key] != null))
  const empty = rows.length === 0
  const canExpand = !loading && !empty

  // แสดงป้ายวันที่ครบทุกจุด — จำนวนวันเกินความกว้างการ์ดให้เลื่อนแนวนอน
  const chartBody = (
    <div className="h-full overflow-x-auto overflow-y-hidden">
    <div className="h-full" style={{ minWidth: rows.length * DAY_WIDTH }}>
    <ResponsiveContainer width="100%" height="100%">
      <LineChart data={rows} margin={{ top: 8, right: 40, bottom: 0, left: -12 }}>
        <CartesianGrid strokeDasharray="3 3" stroke="#e5e7eb" />
        <XAxis dataKey="date" tickFormatter={shortDate} tick={{ fontSize: 12, fontWeight: 700 }} interval={0} />
        <YAxis tick={{ fontSize: 12, fontWeight: 700 }} domain={['auto', 'auto']} />
        <Tooltip
          labelFormatter={l => formatThaiDate(String(l))}
          labelStyle={{ fontWeight: 700 }}
          itemStyle={{ fontWeight: 700 }}
        />
        <Legend wrapperStyle={{ fontSize: 13, fontWeight: 700 }} />
        {limits.map(t => (
          <ReferenceLine key={t.label} y={t.y} stroke="#ef4444" strokeDasharray="4 4"
            label={{ value: t.label, position: 'insideTopRight', fontSize: 11, fill: '#ef4444' }} />
        ))}
        {lines.map(l => (
          <Line key={l.key} type="monotone" dataKey={l.key} name={l.label} stroke={l.color}
            strokeWidth={2} dot={{ r: 3 }} connectNulls />
        ))}
      </LineChart>
    </ResponsiveContainer>
    </div>
    </div>
  )

  return (
    <div className="bg-white rounded-xl border border-gray-200 shadow-sm p-4">
      <div className="flex items-center gap-2 mb-3">
        <span className="material-symbols-outlined text-emerald-500 text-xl">{icon}</span>
        <h2 className="text-sm font-bold text-gray-700">{title}</h2>
        <span className="text-xs font-bold text-gray-400">({unit})</span>
        {criteria && <span className="text-xs font-bold text-red-500">{criteria}</span>}
        {canExpand && (
          <button onClick={() => setExpand(true)} title="ขยายกราฟ"
            className="ml-auto text-gray-400 hover:text-emerald-600 transition-colors cursor-pointer">
            <span className="material-symbols-outlined text-xl">open_in_full</span>
          </button>
        )}
      </div>

      {loading ? <TableLoading /> : empty ? (
        <p className="py-16 text-center text-sm font-bold text-gray-400">
          {data ? 'ไม่มีข้อมูลในช่วงวันที่นี้' : 'เลือกผู้ป่วยแล้วกดค้นหาเพื่อดูแนวโน้ม'}
        </p>
      ) : (
        <div className="h-72 cursor-pointer" onClick={() => setExpand(true)} title="คลิกเพื่อขยาย">
          {chartBody}
        </div>
      )}

      <Modal isOpen={expand} onClose={() => setExpand(false)} wrapperClassName="max-w-6xl"
        title={<span>{title} <span className="text-sm font-bold text-gray-400">({unit})</span></span>}>
        <div className="h-[70vh]">{chartBody}</div>
      </Modal>
    </div>
  )
}
