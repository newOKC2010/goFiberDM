'use client'

import { useState, useEffect, useCallback, useRef } from 'react'
import { API_BASE_URL, API_ENDPOINTS } from '@/global/globalApi'
import { apiFetch, checkAuth } from '@/global/globalAuth'
import { showAlert, showToast, showConfirm } from '@/global/globalSwal'
import type { UserItem, UserFilters } from '../types'
import { EMPTY_FILTERS } from '../utils'

export function useUsersData() {
  const [data, setData]       = useState<UserItem[]>([])
  const [total, setTotal]     = useState(0)
  const [page, setPage]       = useState(1)
  const [limit, setLimit]     = useState(10)
  const [loading, setLoading] = useState(true)
  const [filters, setFilters] = useState<UserFilters>(EMPTY_FILTERS)
  const [pending, setPending] = useState<UserFilters>(EMPTY_FILTERS)
  const notifyRef = useRef(false)

  const fetchData = useCallback(async (p: number, l: number, f: UserFilters) => {
    setLoading(true)
    const notify = notifyRef.current
    notifyRef.current = false
    const q = new URLSearchParams({ limit: String(l), offset: String((p - 1) * l) })
    if (f.name)   q.set('name',   f.name.trim())
    if (f.role)   q.set('role',   f.role)
    if (f.status) q.set('status', f.status)
    try {
      const res = await apiFetch(`${API_BASE_URL}${API_ENDPOINTS.USERS.LIST}?${q}`)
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
  }, [])

  useEffect(() => { fetchData(page, limit, filters) }, [page, limit, filters, fetchData])

  const search = async () => {
    if (!(await checkAuth())) return
    if (!Object.values(pending).some(v => v !== '')) {
      showAlert('ไม่ได้เลือกเงื่อนไข', 'กรุณาเลือกเงื่อนไขการค้นหาอย่างน้อย 1 อย่าง', 'warning')
      return
    }
    notifyRef.current = true
    setFilters({ ...pending })
    setPage(1)
  }
  const reset  = async () => {
    if (!(await checkAuth())) return
    setPending(EMPTY_FILTERS); setFilters(EMPTY_FILTERS); setPage(1)
  }
  const setPageSize = (n: number) => { setLimit(n); setPage(1) }
  const updatePending = (patch: Partial<UserFilters>) => setPending(f => ({ ...f, ...patch }))
  const refetch = () => fetchData(page, limit, filters)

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
    search, reset, setPage, setPageSize, updatePending, refetch, toggleStatus, changeRole,
  }
}
