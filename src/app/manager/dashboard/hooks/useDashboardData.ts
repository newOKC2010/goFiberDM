'use client'

import { useState, useEffect } from 'react'
import { API_BASE_URL, API_ENDPOINTS } from '@/global/globalApi'
import { apiFetch, checkAuth } from '@/global/globalAuth'
import { showAlert, showToast } from '@/global/globalSwal'
import { toApiDate } from '../../record/utils'
import type { DashboardData, Patient, TrendData, TrendQuery } from '../types'

const EMPTY_QUERY: TrendQuery = { cid: '', date_from: '', date_to: '' }

// GET json — null = ไม่สำเร็จ (แจ้ง error แล้ว) หรือเด้งไป login
async function getJson<T>(path: string): Promise<T | null> {
  try {
    const res = await apiFetch(`${API_BASE_URL}${path}`)
    if (!res) return null
    const json = await res.json().catch(() => null)
    if (res.ok && json?.success) return json
    showAlert('ไม่สำเร็จ', json?.message ?? 'ไม่สามารถโหลดข้อมูลได้', 'error')
  } catch {
    showToast('ไม่สามารถเชื่อมต่อเซิร์ฟเวอร์ได้', 'error')
  }
  return null
}

const trendPath = (q: TrendQuery) => {
  const p = new URLSearchParams({ cid: q.cid })
  if (q.date_from) p.set('date_from', toApiDate(q.date_from))
  if (q.date_to)   p.set('date_to',   toApiDate(q.date_to))
  return `${API_ENDPOINTS.DASHBOARD.TREND}?${p}`
}

// isAdmin=false → ไม่โหลดภาพรวม/รายชื่อผู้ป่วย และ trend บังคับของตัวเอง (backend ละ cid ทิ้ง)
export function useDashboardData(isAdmin: boolean) {
  const [data, setData]           = useState<DashboardData | null>(null)
  const [loading, setLoading]     = useState(isAdmin)   // non-admin ไม่โหลดภาพรวม → ไม่ต้อง loading
  const [patients, setPatients]   = useState<Patient[]>([])
  const [trend, setTrend]         = useState<TrendData | null>(null)
  const [trendLoading, setTrendLoading] = useState(false)
  const [query, setQuery]         = useState<TrendQuery | null>(null)   // null = ยังไม่เลือกผู้ป่วย
  const [pending, setPending]     = useState<TrendQuery>(EMPTY_QUERY)
  const [closeCal, setCloseCal]   = useState(0)

  // ภาพรวม + รายชื่อผู้ป่วย — โหลดครั้งเดียว (admin เท่านั้น)
  useEffect(() => {
    if (!isAdmin) return
    let alive = true
    Promise.all([
      getJson<DashboardData>(API_ENDPOINTS.DASHBOARD.VIEW),
      getJson<{ patients: Patient[] }>(API_ENDPOINTS.DASHBOARD.PATIENTS),
    ]).then(([d, p]) => {
      if (!alive) return
      if (d) setData(d)
      if (p) setPatients(p.patients)
      setLoading(false)
    })
    return () => { alive = false }
  }, [isAdmin])

  // แนวโน้มรายบุคคล — โหลดเมื่อกดค้นหา
  useEffect(() => {
    if (!query) return
    let alive = true
    getJson<TrendData>(trendPath(query)).then(t => {
      if (!alive) return
      setTrend(t)
      setTrendLoading(false)
      if (t && !t.trend.some(r => r.record_count > 0)) {
        showToast('ไม่พบข้อมูลในช่วงวันที่นี้', 'error')
      }
    })
    return () => { alive = false }
  }, [query])

  // ใส่ค่าลงช่องกรองก่อน แล้วตรวจความถูกต้องและยิงค้นหา (ใช้ร่วมทั้งปุ่มค้นหาและคลิกชื่อในตารางเกินเกณฑ์)
  const runSearch = (q: TrendQuery) => {
    setPending(q)
    if (!q.date_from || !q.date_to) {
      showAlert('ยังไม่ได้เลือกช่วงวันที่', 'กรุณาเลือกวันที่เริ่มต้นและวันที่สิ้นสุด', 'warning')
      return
    }
    if (q.date_from > q.date_to) {
      showAlert('ช่วงวันที่ไม่ถูกต้อง', 'วันที่เริ่มต้นต้องไม่มากกว่าวันที่สิ้นสุด', 'error')
      return
    }
    // query object ใหม่ทุกครั้ง → effect ยิง fetch ใหม่เสมอ
    setTrendLoading(true); setQuery({ ...q }); setCloseCal(c => c + 1)
  }
  const search = async () => {
    if (!(await checkAuth())) return
    if (isAdmin && !pending.cid) {
      showAlert('ยังไม่ได้เลือกผู้ป่วย', 'กรุณาเลือกผู้ป่วยที่ต้องการดูแนวโน้ม', 'warning')
      return
    }
    runSearch(pending)
  }
  // คลิกชื่อผู้ป่วยในตารางเกินเกณฑ์ → ใส่ cid ในช่องผู้ป่วยแล้วค้นหาเลย (admin เท่านั้น)
  const pickPatient = async (cid: string) => {
    if (!(await checkAuth())) return
    runSearch({ ...pending, cid })
  }
  const reset = async () => {
    if (!(await checkAuth())) return
    setPending(EMPTY_QUERY); setQuery(null); setTrend(null); setTrendLoading(false)
    setCloseCal(c => c + 1)
  }
  const updatePending = (patch: Partial<TrendQuery>) => setPending(p => ({ ...p, ...patch }))

  return {
    data, loading, patients, trend, trendLoading,
    pending, closeCal, search, pickPatient, reset, updatePending,
  }
}
