'use client'

import { useState, useEffect, useCallback, useRef } from 'react'
import { API_BASE_URL, API_ENDPOINTS } from '@/global/globalApi'
import { apiFetch, checkAuth } from '@/global/globalAuth'
import { showAlert, showToast, showConfirm } from '@/global/globalSwal'
import type { UserItem, UserFilters } from '../types'
import { EMPTY_FILTERS } from '../utils'

interface FetchResult {
  data: UserItem[]
  total: number
  ok: boolean
  notify: boolean
  msg: string
}

export function useUsersData() {
  const [data, setData]       = useState<UserItem[]>([])
  const [total, setTotal]     = useState(0)
  const [page, setPage]       = useState(1)
  const [limit, setLimit]     = useState(10)
  const [loading, setLoading] = useState(true)
  const [filters, setFilters] = useState<UserFilters>(EMPTY_FILTERS)
  const [pending, setPending] = useState<UserFilters>(EMPTY_FILTERS)
  const notifyRef = useRef(false)

  const fetchRows = useCallback(async (p: number, l: number, f: UserFilters): Promise<FetchResult | null> => {
    const notify = notifyRef.current
    notifyRef.current = false
    const q = new URLSearchParams({ limit: String(l), offset: String((p - 1) * l) })
    if (f.name)   q.set('name',   f.name.trim())
    if (f.role)   q.set('role',   f.role)
    if (f.status) q.set('status', f.status)
    try {
      const res = await apiFetch(`${API_BASE_URL}${API_ENDPOINTS.USERS.LIST}?${q}`)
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
    notifyRef.current = true
    setLoading(true)
    setFilters({ ...pending })
    setPage(1)
  }
  const reset  = async () => {
    if (!(await checkAuth())) return
    setPending(EMPTY_FILTERS)
    if (filters === EMPTY_FILTERS && page === 1) return   // ไม่มีอะไรให้ล้าง → ไม่ต้อง fetch ใหม่
    setLoading(true); setFilters(EMPTY_FILTERS); setPage(1)
  }
  // state ไม่เปลี่ยน = effect ไม่ยิง fetch → ห้ามตั้ง loading ค้าง
  const goToPage    = (p: number) => { if (p === page) return; setLoading(true); setPage(p) }
  const setPageSize = (n: number) => {
    if (n === limit && page === 1) return
    setLoading(true); setLimit(n); setPage(1)
  }
  const updatePending = (patch: Partial<UserFilters>) => setPending(f => ({ ...f, ...patch }))
  const refetch = () => { setLoading(true); fetchRows(page, limit, filters).then(applyResult) }

  // PATCH /users/:id — เปิด/ระงับใช้งาน
  const toggleStatus = async (u: UserItem) => {
    if (!(await checkAuth())) return
    const ok = await showConfirm(
      `ยืนยัน${u.is_active ? 'ระงับ' : 'เปิด'}ใช้งาน "${u.name}"?`,
      {},
      { confirm: u.is_active ? '#ef4444' : '#10b981', cancel: '#9ca3af' },
      { confirm: u.is_active ? 'ระงับ' : 'เปิดใช้งาน', cancel: 'ยกเลิก' },
    )
    if (!ok) return
    try {
      const res = await apiFetch(`${API_BASE_URL}${API_ENDPOINTS.USERS.UPDATE}/${u.id}`, {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ is_active: !u.is_active }),
      })
      if (!res) return
      const json = await res.json().catch(() => null)
      if (res.ok && json?.success) {
        showToast(json.message || 'อัปเดตสถานะสำเร็จ', 'success')
        refetch()
      } else {
        showAlert('ไม่สำเร็จ', json?.message || 'อัปเดตสถานะไม่สำเร็จ', 'error')
      }
    } catch {
      showAlert('ข้อผิดพลาด', 'ไม่สามารถเชื่อมต่อเซิร์ฟเวอร์ได้', 'error')
    }
  }

  // PATCH /users/:id — เปลี่ยน role patient ↔ staff (admin ตั้งไม่ได้)
  const [saving, setSaving] = useState(false)
  const changeRole = async (u: UserItem, next: string): Promise<boolean> => {
    if (next === u.role) return false
    if (!(await checkAuth())) return false
    setSaving(true)
    try {
      const res = await apiFetch(`${API_BASE_URL}${API_ENDPOINTS.USERS.UPDATE}/${u.id}`, {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ role: next }),
      })
      if (!res) return false
      const json = await res.json().catch(() => null)
      if (res.ok && json?.success) {
        showToast(json.message || 'เปลี่ยน role สำเร็จ', 'success')
        refetch()
        return true
      }
      showAlert('ไม่สำเร็จ', json?.message || 'เปลี่ยน role ไม่สำเร็จ', 'error')
    } catch {
      showAlert('ข้อผิดพลาด', 'ไม่สามารถเชื่อมต่อเซิร์ฟเวอร์ได้', 'error')
    } finally { setSaving(false) }
    return false
  }

  return {
    data, total, page, limit, loading, saving,
    filters, pending,
    search, reset, setPage: goToPage, setPageSize, updatePending, refetch, toggleStatus, changeRole,
  }
}
