'use client'

import { useRecordData } from './hooks/useRecordData'
import RecordFilters from './components/RecordFilters'
import RecordTable from './components/RecordTable'

export default function RecordView() {
  const r = useRecordData()

  return (
    <div className="p-4 md:p-6 space-y-4">
      <div className="flex items-center gap-3">
        <span className="material-symbols-outlined text-emerald-600 text-3xl">list_alt</span>
        <div>
          <h1 className="text-xl font-bold text-gray-800">ประวัติของฉัน</h1>
          <p className="text-sm text-gray-500 font-bold">บันทึกสุขภาพของฉันทั้งหมด</p>
        </div>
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
      />
    </div>
  )
}
