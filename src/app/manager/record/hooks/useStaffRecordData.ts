'use client'

import { useState, useEffect, useCallback, useRef } from 'react'
import { API_BASE_URL, API_ENDPOINTS } from '@/global/globalApi'
import { apiFetch, checkAuth } from '@/global/globalAuth'
import { showAlert, showToast } from '@/global/globalSwal'
import type { StaffRecordItem, StaffFilters } from '../types'
import { EMPTY_FILTERS, toApiDate } from '../utils'

// endpoint: STAFF_VIEW = ทั้งหมด / STAFF_MINE = เฉพาะที่ตัวเองกรอกให้คนอื่น
export function useStaffRecordData(endpoint: string = API_ENDPOINTS.RECORD.STAFF_VIEW) {
  const [data, setData]       = useState<StaffRecordItem[]>([])
  const [total, setTotal]     = useState(0)
  const [page, setPage]       = useState(1)
  const [limit, setLimit]     = useState(5)
  const [loading, setLoading] = useState(true)
  const [filters, setFilters] = useState<StaffFilters>(EMPTY_FILTERS)
  const [pending, setPending] = useState<StaffFilters>(EMPTY_FILTERS)
  const [closeCal, setCloseCal] = useState(0)
  const notifyRef = useRef(false)

  const fetchData = useCallback(async (p: number, l: number, f: StaffFilters) => {
    setLoading(true)
    const notify = notifyRef.current
    notifyRef.current = false
    const q = new URLSearchParams({ limit: String(l), offset: String((p - 1) * l) })
    if (f.cid)         q.set('cid',         f.cid)
    if (f.name)        q.set('name',        f.name.trim())
    if (f.date_from)   q.set('date_from',   toApiDate(f.date_from))
    if (f.date_to)     q.set('date_to',     toApiDate(f.date_to))
    if (f.time_from)   q.set('time_from',   f.time_from)
    if (f.time_to)     q.set('time_to',     f.time_to)
    if (f.meal_timing) q.set('meal_timing', f.meal_timing)
    try {
      const res = await apiFetch(`${API_BASE_URL}${endpoint}?${q}`)
      if (!res) return
      const json = await res.json().catch(() => null)
      if (res.ok && json?.success) {
        setData(json.data); setTotal(json.total)
        if (notify) showToast(`พบ ${json.total.toLocaleString()} รายการ`, 'success')
      } else {
        setData([]); setTotal(0)
        if (notify) showToast('ไม่พบข้อมูล', 'error')
      }
    } catch {
      setData([]); setTotal(0)
      if (notify) showToast('ไม่สามารถเชื่อมต่อเซิร์ฟเวอร์ได้', 'error')
    }
    finally { setLoading(false) }
  }, [endpoint])

  useEffect(() => { fetchData(page, limit, filters) }, [page, limit, filters, fetchData])

  const search = async () => {
    if (!(await checkAuth())) return
    if (!Object.values(pending).some(v => v !== '')) {
      showAlert('ไม่ได้เลือกเงื่อนไข', 'กรุณาเลือกเงื่อนไขการค้นหาอย่างน้อย 1 อย่าง', 'warning')
      return
    }
    if (pending.cid && !/^\d{13}$/.test(pending.cid)) {
      showAlert('เลขบัตรประชาชนไม่ถูกต้อง', 'กรุณากรอกเลขบัตรประชาชน 13 หลัก', 'error')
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
    setFilters({ ...pending })
    setPage(1)
    setCloseCal(c => c + 1)
  }
  const reset  = async () => {
    if (!(await checkAuth())) return
    setPending(EMPTY_FILTERS); setFilters(EMPTY_FILTERS); setPage(1); setCloseCal(c => c + 1)
  }
  const setPageSize = (n: number) => { setLimit(n); setPage(1) }
  const updatePending = (patch: Partial<StaffFilters>) => setPending(f => ({ ...f, ...patch }))
  const refetch = () => fetchData(page, limit, filters)

  return {
    data, total, page, limit, loading,
    filters, pending, closeCal,
    search, reset, setPage, setPageSize, updatePending, refetch,
  }
}
