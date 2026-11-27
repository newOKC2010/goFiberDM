'use client'

import { useStaffRecordData } from './hooks/useStaffRecordData'
import StaffRecordFilters from './components/StaffRecordFilters'
import StaffRecordTable from './components/StaffRecordTable'

export default function StaffRecordView() {
  const r = useStaffRecordData()

  return (
    <div className="p-4 md:p-6 space-y-4">
      <div className="flex items-center gap-3">
        <span className="material-symbols-outlined text-emerald-600 text-3xl">format_list_bulleted</span>
        <div>
          <h1 className="text-xl font-bold text-gray-800">รายการบันทึกทั้งหมด</h1>
          <p className="text-sm text-gray-500 font-bold">บันทึกสุขภาพของผู้ป่วยทั้งหมด</p>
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
      />
    </div>
  )
}
