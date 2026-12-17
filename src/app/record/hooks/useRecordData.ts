'use client'

import { useState, useEffect, useCallback, useRef } from 'react'
import { API_BASE_URL, API_ENDPOINTS } from '@/global/globalApi'
import { apiFetch, checkAuth } from '@/global/globalAuth'
import { showAlert, showToast } from '@/global/globalSwal'
import type { RecordItem, Filters } from '../types'
import { EMPTY_FILTERS, toApiDate } from '../utils'

interface FetchResult {
  data: RecordItem[]
  total: number
  ok: boolean
  notify: boolean
  msg: string
}

export function useRecordData() {
  const [data, setData]       = useState<RecordItem[]>([])
  const [total, setTotal]     = useState(0)
  const [page, setPage]       = useState(1)
  const [limit, setLimit]     = useState(5)
  const [loading, setLoading] = useState(true)
  const [filters, setFilters] = useState<Filters>(EMPTY_FILTERS)
  const [pending, setPending] = useState<Filters>(EMPTY_FILTERS)
  const [closeCal, setCloseCal] = useState(0)
  const notifyRef = useRef(false)

  const fetchRows = useCallback(async (p: number, l: number, f: Filters): Promise<FetchResult | null> => {
    const notify = notifyRef.current
    notifyRef.current = false
    const q = new URLSearchParams({ limit: String(l), offset: String((p - 1) * l) })
    if (f.date_from)   q.set('date_from',   toApiDate(f.date_from))
    if (f.date_to)     q.set('date_to',     toApiDate(f.date_to))
    if (f.time_from)   q.set('time_from',   f.time_from)
    if (f.time_to)     q.set('time_to',     f.time_to)
    if (f.meal_timing) q.set('meal_timing', f.meal_timing)
    try {
      const res = await apiFetch(`${API_BASE_URL}${API_ENDPOINTS.RECORD.PATIENT_VIEW}?${q}`)
      if (!res) return null   // ไม่มี token/หมดอายุ → เด้งไป login
      const json = await res.json().catch(() => null)
      if (res.ok && json?.success) {
        return { data: json.data, total: json.total, ok: true, notify, msg: `พบ ${json.total.toLocaleString()} รายการ` }
      }
      return { data: [], total: 0, ok: false, notify, msg: 'ไม่พบข้อมูล' }
    } catch {
      return { data: [], total: 0, ok: false, notify, msg: 'ไม่สามารถเชื่อมต่อเซิร์ฟเวอร์ได้' }
    }
  }, [])

  const applyResult = useCallback((r: FetchResult | null) => {
    setLoading(false)
    if (!r) return
    setData(r.data); setTotal(r.total)
    if (r.notify) showToast(r.msg, r.ok ? 'success' : 'error')
  }, [])

  useEffect(() => {
    let alive = true
    fetchRows(page, limit, filters).then(r => { if (alive) applyResult(r) })
    return () => { alive = false }
  }, [page, limit, filters, fetchRows, applyResult])

  const search = async () => {
    if (!(await checkAuth())) return
    if (!Object.values(pending).some(v => v !== '')) {
      showAlert('ไม่ได้เลือกเงื่อนไข', 'กรุณาเลือกเงื่อนไขการค้นหาอย่างน้อย 1 อย่าง', 'warning')
      return
    }
    if (pending.date_from && pending.date_to && pending.date_from > pending.date_to) {
      showAlert('ช่วงวันที่ไม่ถูกต้อง', 'วันที่เริ่มต้นต้องไม่มากกว่าวันที่สิ้นสุด', 'error')
      return
    }
    if (pending.time_from && pending.time_to && pending.time_from > pending.time_to) {
      showAlert('ช่วงเวลาไม่ถูกต้อง', 'เวลาเริ่มต้นต้องไม่มากกว่าเวลาสิ้นสุด', 'error')
      return
    }
    notifyRef.current = true
    setLoading(true)
    setFilters({ ...pending }) // object ใหม่ทุกครั้ง → effect ยิง fetch เสมอ
    setPage(1)
    setCloseCal(c => c + 1)
  }
  const reset  = async () => {
    if (!(await checkAuth())) return
    setPending(EMPTY_FILTERS); setCloseCal(c => c + 1)
    if (filters === EMPTY_FILTERS && page === 1) return   // ไม่มีอะไรให้ล้าง → ไม่ต้อง fetch ใหม่
    setLoading(true); setFilters(EMPTY_FILTERS); setPage(1)
  }
  // state ไม่เปลี่ยน = effect ไม่ยิง fetch → ห้ามตั้ง loading ค้าง
  const goToPage    = (p: number) => { if (p === page) return; setLoading(true); setPage(p) }
  const setPageSize = (n: number) => {
    if (n === limit && page === 1) return
    setLoading(true); setLimit(n); setPage(1)
  }
  const updatePending = (patch: Partial<Filters>) => setPending(f => ({ ...f, ...patch }))
  const refetch = () => { setLoading(true); fetchRows(page, limit, filters).then(applyResult) }

  return {
    data, total, page, limit, loading,
    filters, pending, closeCal,
    search, reset, setPage: goToPage, setPageSize, updatePending, refetch,
  }
}
