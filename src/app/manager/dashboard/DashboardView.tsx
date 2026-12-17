'use client'

import { useSyncExternalStore } from 'react'
import { AuthUser } from '@/global/globalAuth'
import { useDashboardData } from './hooks/useDashboardData'
import SummaryCards from './components/SummaryCards'
import TrendFilters from './components/TrendFilters'
import TrendChart from './components/TrendChart'
import AbnormalTable from './components/AbnormalTable'
import type { PointRow } from './components/TrendChart'

const emptySubscribe = () => () => {}

// "YYYY-MM-DD HH:MM" → "DD/MM/YY(พ.ศ.) HH:MM"
const pointX = (at: string) => {
  const [d, t] = at.split(' ')
  const [y, m, dd] = d.split('-')
  return `${dd}/${m}/${String(Number(y) + 543).slice(-2)} ${t}`
}

export default function DashboardView() {
  const role = useSyncExternalStore(emptySubscribe, () => AuthUser.getRole(), () => null)
  const isAdmin = role === 'admin'
  const d = useDashboardData(isAdmin)
  const chart = { data: d.trend?.trend ?? null, loading: d.trendLoading }
  const th = d.data?.threshold   // เกณฑ์จาก backend (.env) — โหลดมาก่อนแสดงเส้นเกณฑ์

  // จุดวัดจริงรายเวลา สำหรับกราฟ DM/HT (ไม่เฉลี่ยรายวัน)
  const pts = d.trend?.points ?? null
  const sugarPoints: PointRow[] | null = pts?.flatMap(p =>
    p.blood_sugar == null ? [] : [{
      x: pointX(p.at),
      before: p.meal_timing === 'before_meal' ? p.blood_sugar : null,
      after:  p.meal_timing === 'after_meal'  ? p.blood_sugar : null,
    }]) ?? null
  const bpPoints: PointRow[] | null = pts?.flatMap(p =>
    p.systolic == null && p.diastolic == null ? [] : [{
      x: pointX(p.at), sys: p.systolic, dia: p.diastolic,
    }]) ?? null

  return (
    <div className="p-4 md:p-6 space-y-4">
      <div className="flex items-center gap-3">
        <span className="material-symbols-outlined text-emerald-600 text-3xl">bar_chart</span>
        <div>
          <h1 className="text-xl font-bold text-gray-800">Dashboard</h1>
          <p className="text-sm text-gray-500 font-bold">ภาพรวมข้อมูลสุขภาพผู้ป่วย</p>
        </div>
      </div>

      {isAdmin && <SummaryCards summary={d.data?.summary} />}

      <div id="trend-section" className="scroll-mt-4" />

      <TrendFilters
        pending={d.pending}
        patients={d.patients}
        isAdmin={isAdmin}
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
          points={sugarPoints}
          criteria={th ? `เกณฑ์ปกติ ${th.sugar_low}–${th.sugar_high}` : undefined}
          lines={[
            { key: 'before', label: 'ก่อนอาหาร', color: '#10b981' },
            { key: 'after',  label: 'หลังอาหาร', color: '#f59e0b' },
          ]}
          limits={th ? [
            { y: th.sugar_high, label: `สูง ${th.sugar_high}` },
            { y: th.sugar_low,  label: `ต่ำ ${th.sugar_low}` },
          ] : []}
        />
        <TrendChart
          title="แนวโน้มความดันโลหิต (HT)" icon="monitor_heart" unit="mmHg" {...chart}
          points={bpPoints}
          criteria={th ? `เกณฑ์ปกติ SYS < ${th.systolic} / DIA < ${th.diastolic}` : undefined}
          lines={[
            { key: 'sys', label: 'ความดันบน (SYS)',  color: '#3b82f6' },
            { key: 'dia', label: 'ความดันล่าง (DIA)', color: '#8b5cf6' },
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
        <TrendChart
          title="แนวโน้มดัชนีมวลกาย (BMI)" icon="health_metrics" unit="kg/m²" {...chart}
          criteria="เกณฑ์ปกติ 18.5–24.9"
          lines={[{ key: 'avg_bmi', label: 'BMI', color: '#a855f7' }]}
          limits={[
            { y: 25,   label: 'อ้วน ≥ 25' },
            { y: 18.5, label: 'ผอม < 18.5' },
          ]}
        />
      </div>

      {isAdmin && (
        <AbnormalTable data={d.data?.abnormal ?? []} loading={d.loading}
          onPick={cid => {
            d.pickPatient(cid)
            document.getElementById('trend-section')?.scrollIntoView({ behavior: 'smooth' })
          }} />
      )}
    </div>
  )
}
