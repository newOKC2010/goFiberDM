'use client'

import Table from '@/components/table/mainTable'
import Pagination from '@/components/pagination/mainPagination'
import Dropdown from '@/components/dropdown/mainDropdown'
import type { UserItem } from '../types'
import { ROLE_LABELS, fmtDate } from '../utils'

interface Props {
  data: UserItem[]
  total: number
  page: number
  limit: number
  loading: boolean
  onPageChange: (p: number) => void
  onLimitChange: (n: number) => void
  onToggleStatus: (u: UserItem) => void
  onEditRole: (u: UserItem) => void
}

const roleBadge = (role: string) =>
  role === 'staff'
    ? 'bg-indigo-100 text-indigo-700'
    : 'bg-emerald-100 text-emerald-700'

const columns = [
  { key: 'id',         label: '#',              render: (u: UserItem) => u.id },
  { key: 'cid',        label: 'เลขบัตรประชาชน',  render: (u: UserItem) => u.cid },
  { key: 'name',       label: 'ชื่อ-นามสกุล',    render: (u: UserItem) => u.name },
  { key: 'email',      label: 'อีเมล',           render: (u: UserItem) => u.email || '-' },
  { key: 'role',       label: 'ประเภท',          render: (u: UserItem) => (
      <span className={`px-2.5 py-1 rounded-full text-xs font-bold ${roleBadge(u.role)}`}>
        {ROLE_LABELS[u.role] ?? u.role}
      </span>
    ) },
  { key: 'created_at', label: 'วันที่สร้าง',      render: (u: UserItem) => fmtDate(u.created_at) },
]

export default function UsersTable({ data, total, page, limit, loading, onPageChange, onLimitChange, onToggleStatus, onEditRole }: Props) {
  const totalPages = Math.max(1, Math.ceil(total / limit))

  return (
    <div className="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
      <div className="flex items-center justify-between px-4 py-3 border-b border-gray-100">
        <span className="text-sm text-gray-500 font-bold">
          {!loading && `ทั้งหมด ${total.toLocaleString()} รายการ`}
        </span>
        <div className="flex items-center gap-2">
          <span className="text-sm font-bold text-gray-600">แสดง</span>
          <div className="w-32">
            <Dropdown
              options={[10, 20, 50].map(n => ({ value: String(n), label: `${n} แถว` }))}
              value={String(limit)}
              onChange={v => onLimitChange(Number(v))}
              placeholder="10 แถว"
            />
          </div>
        </div>
      </div>

      <Table columns={columns} data={data} loading={loading} getItemId={u => u.id}
        onEdit={onEditRole}
        onToggleStatus={onToggleStatus}
        getItemStatus={u => u.is_active}
        toggleBothWays
        activeStatusText="ระงับ"
        inactiveStatusText="เปิดใช้งาน"
        getRowClassName={u => !u.is_active ? 'bg-red-50 hover:bg-red-100' : ''} />
      {!loading && data.length > 0 && (
        <div className="px-4 py-3 border-t border-gray-100">
          <Pagination
            paginationData={{ count: data.length, total_count: total, total_pages: totalPages, current_page: page }}
            onPageChange={onPageChange}
            loading={loading}
          />
        </div>
      )}
    </div>
  )
}
