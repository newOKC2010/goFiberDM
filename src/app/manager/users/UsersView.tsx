'use client'

import { useState } from 'react'
import { checkAuth } from '@/global/globalAuth'
import { useUsersData } from './hooks/useUsersData'
import UsersFilters from './components/UsersFilters'
import UsersTable from './components/UsersTable'
import RoleChangeModal from './components/RoleChangeModal'
import type { UserItem } from './types'

export default function UsersView() {
  const r = useUsersData()
  const [editingRole, setEditingRole] = useState<UserItem | null>(null)

  return (
    <div className="p-4 md:p-6 space-y-4">
      <div className="flex items-center gap-3">
        <span className="material-symbols-outlined text-emerald-600 text-3xl">group</span>
        <div>
          <h1 className="text-xl font-bold text-gray-800">จัดการผู้ใช้งาน</h1>
          <p className="text-sm text-gray-500 font-bold">บัญชีผู้ป่วยและเจ้าหน้าที่ทั้งหมด</p>
        </div>
      </div>

      <UsersFilters
        pending={r.pending}
        onUpdate={r.updatePending}
        onSearch={r.search}
        onReset={r.reset}
      />

      <UsersTable
        data={r.data}
        total={r.total}
        page={r.page}
        limit={r.limit}
        loading={r.loading}
        onPageChange={r.setPage}
        onLimitChange={r.setPageSize}
        onToggleStatus={r.toggleStatus}
        onEditRole={async u => { if (await checkAuth()) setEditingRole(u) }}
      />

      <RoleChangeModal
        isOpen={!!editingRole}
        user={editingRole}
        loading={r.saving}
        onClose={() => setEditingRole(null)}
        onSave={async (u, role) => {
          if (await r.changeRole(u, role)) setEditingRole(null)
        }}
      />
    </div>
  )
}
