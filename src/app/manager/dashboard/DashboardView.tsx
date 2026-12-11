'use client'

import { useDashboardData } from './hooks/useDashboardData'
import SummaryCards from './components/SummaryCards'
import TrendFilters from './components/TrendFilters'
import TrendChart from './components/TrendChart'
import AbnormalTable from './components/AbnormalTable'

export default function DashboardView() {
  const d = useDashboardData()
  const chart = { data: d.trend?.trend ?? null, loading: d.trendLoading }
  const th = d.data?.threshold   // เกณฑ์จาก backend (.env) — โหลดมาก่อนแสดงเส้นเกณฑ์

  return (
    <div className="p-4 md:p-6 space-y-4">
      <div className="flex items-center gap-3">
        <span className="material-symbols-outlined text-emerald-600 text-3xl">bar_chart</span>
        <div>
          <h1 className="text-xl font-bold text-gray-800">Dashboard</h1>
          <p className="text-sm text-gray-500 font-bold">ภาพรวมข้อมูลสุขภาพผู้ป่วย</p>
        </div>
      </div>

      <SummaryCards summary={d.data?.summary} />

      <TrendFilters
        pending={d.pending}
        patients={d.patients}
        closeCal={d.closeCal}
        onUpdate={d.updatePending}
        onSearch={d.search}
        onReset={d.reset}
      />

      {d.trend && !d.trendLoading && (
        <div className="flex items-center gap-2 px-1">
          <span className="material-symbols-outlined text-emerald-600 text-xl">person</span>
          <p className="text-sm font-bold text-gray-700">
            แนวโน้มของ {d.trend.patient.name}
            <span className="text-gray-400"> ({d.trend.patient.cid})</span>
          </p>
        </div>
      )}

      <div className="grid grid-cols-1 xl:grid-cols-2 gap-4">
        <TrendChart
          title="แนวโน้มน้ำตาลในเลือด (DM)" icon="glucose" unit="mg/dL" {...chart}
          criteria={th ? `เกณฑ์ปกติ ${th.sugar_low}–${th.sugar_high}` : undefined}
          lines={[
            { key: 'avg_sugar_before', label: 'ก่อนอาหาร', color: '#10b981' },
            { key: 'avg_sugar_after',  label: 'หลังอาหาร', color: '#f59e0b' },
          ]}
          limits={th ? [
            { y: th.sugar_high, label: `สูง ${th.sugar_high}` },
            { y: th.sugar_low,  label: `ต่ำ ${th.sugar_low}` },
          ] : []}
        />
        <TrendChart
          title="แนวโน้มความดันโลหิต (HT)" icon="monitor_heart" unit="mmHg" {...chart}
          criteria={th ? `เกณฑ์ปกติ SYS < ${th.systolic} / DIA < ${th.diastolic}` : undefined}
          lines={[
            { key: 'avg_systolic',  label: 'ความดันบน (SYS)',  color: '#3b82f6' },
            { key: 'avg_diastolic', label: 'ความดันล่าง (DIA)', color: '#8b5cf6' },
          ]}
          limits={th ? [
            { y: th.systolic,  label: `SYS ${th.systolic}` },
            { y: th.diastolic, label: `DIA ${th.diastolic}` },
          ] : []}
        />
        <TrendChart
          title="แนวโน้มน้ำหนัก" icon="monitor_weight" unit="kg" {...chart}
          lines={[{ key: 'avg_weight', label: 'น้ำหนัก', color: '#ec4899' }]}
        />
        <TrendChart
          title="แนวโน้มรอบเอว" icon="straighten" unit="cm" {...chart}
          lines={[{ key: 'avg_waist', label: 'รอบเอว', color: '#14b8a6' }]}
        />
      </div>

      <AbnormalTable data={d.data?.abnormal ?? []} loading={d.loading} />
    </div>
  )
}
