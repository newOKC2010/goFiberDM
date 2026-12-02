'use client'

import { useState } from 'react'
import { API_ENDPOINTS } from '@/global/globalApi'
import { checkAuth } from '@/global/globalAuth'
import { useStaffRecordData } from '../hooks/useStaffRecordData'
import type { StaffRecordItem } from '../types'
import StaffRecordFilters from '../components/StaffRecordFilters'
import StaffRecordTable from '../components/StaffRecordTable'
import StaffRecordFormModal from '../components/StaffRecordFormModal'
import PatientRegisterModal from '../../users/components/PatientRegisterModal'

export default function MineRecordView() {
  const r = useStaffRecordData(API_ENDPOINTS.RECORD.STAFF_MINE)
  const [showForm, setShowForm]       = useState(false)
  const [showRegister, setShowRegister] = useState(false)
  const [editing, setEditing]         = useState<StaffRecordItem | null>(null)

  return (
    <div className="p-4 md:p-6 space-y-4">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <span className="material-symbols-outlined text-emerald-600 text-3xl">assignment_ind</span>
          <div>
            <h1 className="text-xl font-bold text-gray-800">ที่ฉันบันทึกให้คนไข้</h1>
            <p className="text-sm text-gray-500 font-bold">บันทึกสุขภาพที่คุณกรอกให้ผู้ป่วย</p>
          </div>
        </div>
        <div className="flex gap-2">
          <button
            onClick={async () => { if (await checkAuth()) setShowRegister(true) }}
            className="flex items-center gap-1.5 px-4 py-2.5 text-sm font-bold text-emerald-600 bg-emerald-50 hover:bg-emerald-100 border border-emerald-200 rounded-xl shadow-sm transition-colors cursor-pointer">
            <span className="material-symbols-outlined text-lg">person_add</span>
            ลงทะเบียนผู้ป่วย
          </button>
          <button
            onClick={async () => { if (await checkAuth()) { setEditing(null); setShowForm(true) } }}
            className="flex items-center gap-1.5 px-4 py-2.5 text-sm font-bold text-white bg-emerald-500 hover:bg-emerald-600 rounded-xl shadow-sm transition-colors cursor-pointer">
            <span className="material-symbols-outlined text-lg">add</span>
            บันทึกให้คนไข้
          </button>
        </div>
      </div>

      <StaffRecordFilters
        pending={r.pending}
        closeCal={r.closeCal}
        onUpdate={r.updatePending}
        onSearch={r.search}
        onReset={r.reset}
      />

      <StaffRecordTable
        data={r.data}
        total={r.total}
        page={r.page}
        limit={r.limit}
        loading={r.loading}
        onPageChange={r.setPage}
        onLimitChange={r.setPageSize}
        onEdit={async item => { if (await checkAuth()) { setEditing(item); setShowForm(true) } }}
      />

      <StaffRecordFormModal
        isOpen={showForm}
        onClose={() => { setShowForm(false); setEditing(null) }}
        onSaved={r.refetch}
        record={editing}
      />

      <PatientRegisterModal
        isOpen={showRegister}
        onClose={() => setShowRegister(false)}
      />
    </div>
  )
}
