'use client'

import { useState } from 'react'
import { checkAuth } from '@/global/globalAuth'
import { useRecordData } from './hooks/useRecordData'
import RecordFilters from './components/RecordFilters'
import RecordTable from './components/RecordTable'
import RecordFormModal from './components/RecordFormModal'
import type { RecordItem } from './types'

export default function RecordView() {
  const r = useRecordData()
  const [showForm, setShowForm] = useState(false)
  const [editing, setEditing] = useState<RecordItem | null>(null)

  return (
    <div className="p-4 md:p-6 space-y-4">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <span className="material-symbols-outlined text-emerald-600 text-3xl">list_alt</span>
          <div>
            <h1 className="text-xl font-bold text-gray-800">ประวัติของฉัน</h1>
            <p className="text-sm text-gray-500 font-bold">บันทึกสุขภาพของฉันทั้งหมด</p>
          </div>
        </div>
        <button
          onClick={async () => { if (await checkAuth()) { setEditing(null); setShowForm(true) } }}
          className="flex items-center gap-1.5 px-4 py-2.5 text-sm font-bold text-white bg-emerald-500 hover:bg-emerald-600 rounded-xl shadow-sm transition-colors cursor-pointer">
          <span className="material-symbols-outlined text-lg">add</span>
          บันทึกข้อมูล
        </button>
      </div>

      <RecordFilters
        pending={r.pending}
        closeCal={r.closeCal}
        onUpdate={r.updatePending}
        onSearch={r.search}
        onReset={r.reset}
      />

      <RecordTable
        data={r.data}
        total={r.total}
        page={r.page}
        limit={r.limit}
        loading={r.loading}
        onPageChange={r.setPage}
        onLimitChange={r.setPageSize}
        onEdit={async item => { if (await checkAuth()) { setEditing(item); setShowForm(true) } }}
      />

      <RecordFormModal
        isOpen={showForm}
        onClose={() => { setShowForm(false); setEditing(null) }}
        onSaved={r.refetch}
        record={editing}
      />
    </div>
  )
}
