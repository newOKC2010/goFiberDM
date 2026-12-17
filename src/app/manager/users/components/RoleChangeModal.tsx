'use client'

import { useState } from 'react'
import { Modal } from '@/components/modal/mainModal'
import { Button } from '@/components/buttonClick/mainButton'
import Dropdown from '@/components/dropdown/mainDropdown'
import type { UserItem } from '../types'

interface Props {
  isOpen: boolean
  user: UserItem | null
  loading: boolean
  onClose: () => void
  onSave: (u: UserItem, role: string) => void
}

export default function RoleChangeModal({ isOpen, user, loading, onClose, onSave }: Props) {
  const [role, setRole] = useState('')

  // sync role ตาม user ที่เปิด modal (adjust state during render)
  const [prev, setPrev] = useState<{ open: boolean; user: UserItem | null }>({ open: false, user: null })
  if (isOpen !== prev.open || user !== prev.user) {
    setPrev({ open: isOpen, user })
    if (isOpen && user) setRole(user.role)
  }

  if (!user) return null

  return (
    <Modal
      isOpen={isOpen}
      onClose={onClose}
      title="เปลี่ยนประเภทผู้ใช้"
      wrapperClassName="max-w-xs"
      icon={
        <span className="material-symbols-outlined text-amber-500"
          style={{ fontVariationSettings: "'wght' 700", fontSize: '2.5rem' }}>
          manage_accounts
        </span>
      }
    >
      <div className="space-y-4">
        <p className="text-sm font-bold text-gray-600 text-center">
          {user.name}
        </p>

        <Dropdown
          options={[
            { value: 'patient', label: 'ผู้ป่วย' },
            { value: 'staff',   label: 'เจ้าหน้าที่' },
          ]}
          value={role}
          onChange={setRole}
          placeholder="เลือกประเภท"
          inModal
        />

        <div className="flex justify-center">
          <Button
            type="button" variant="pastel" customWidth={180}
            loading={loading} disabled={loading || role === user.role}
            onClick={() => onSave(user, role)}
            className="rounded-2xl bg-gradient-to-r from-emerald-400 to-teal-500 hover:from-emerald-500 hover:to-teal-600 text-white"
            icon="save"
          >
            บันทึก
          </Button>
        </div>
      </div>
    </Modal>
  )
}
