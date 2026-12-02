'use client';

import { useState } from 'react';
import { usePathname, useRouter } from 'next/navigation';
import { UserInfo } from '@/global/globalAuth';
import { handleLogout, handleMenuClick } from '@/components/sidebar/handler/sidebarHandler';
import MobileToggle from '@/components/sidebar/component/MobileToggle';
import SidebarBackdrop from '@/components/sidebar/component/SidebarBackdrop';
import SidebarHeader from '@/components/sidebar/component/SidebarHeader';
import SidebarMenu from '@/components/sidebar/component/SidebarMenu';
import SidebarFooter from '@/components/sidebar/component/SidebarFooter';

// ─── menus ตาม role ───────────────────────────────────────────
const PATIENT_MENUS = [
  {
    name: 'บันทึกสุขภาพ',
    icon: 'health_metrics',
    children: [
      { name: 'ประวัติของฉัน', path: '/record',      icon: 'list_alt' },
    ],
  },
];

const STAFF_MENUS = [
  {
    name: 'บันทึกผู้ป่วย',
    icon: 'health_metrics',
    children: [
      { name: 'รายการทั้งหมด',  path: '/manager/record',      icon: 'format_list_bulleted' },
      { name: 'ที่ฉันบันทึก',   path: '/manager/record/mine', icon: 'assignment_ind' },
    ],
  },
  {
    name: 'ข้อมูลของฉัน',
    icon: 'person',
    children: [
      { name: 'ประวัติของฉัน', path: '/record', icon: 'list_alt' },
    ],
  },
];

const ADMIN_MENUS = [
  {
    name: 'ภาพรวม',
    icon: 'dashboard',
    children: [
      { name: 'Dashboard', path: '/manager/dashboard', icon: 'bar_chart' },
    ],
  },
  {
    name: 'บันทึกผู้ป่วย',
    icon: 'health_metrics',
    children: [
      { name: 'รายการทั้งหมด',  path: '/manager/record',      icon: 'format_list_bulleted' },
      { name: 'ที่ฉันบันทึก',   path: '/manager/record/mine', icon: 'assignment_ind' },
    ],
  },
  {
    name: 'จัดการผู้ใช้',
    icon: 'manage_accounts',
    children: [
      { name: 'รายชื่อผู้ใช้', path: '/manager/users', icon: 'group' },
    ],
  },
  {
    name: 'ข้อมูลของฉัน',
    icon: 'person',
    children: [
      { name: 'ประวัติของฉัน', path: '/record', icon: 'list_alt' },
    ],
  },
];

function getMenus(role?: string) {
  if (role === 'admin')   return ADMIN_MENUS;
  if (role === 'staff')   return STAFF_MENUS;
  if (role === 'patient') return PATIENT_MENUS;
  return []; // role ยังไม่โหลด → ไม่แสดงเมนู (กันเมนูผิด flash ตอน refresh)
}

interface SidebarProps {
  user: UserInfo | null;
  role?: string;
}

export default function Sidebar({ user, role }: SidebarProps) {
  const pathname = usePathname();
  const router   = useRouter();
  const [isOpen, setIsOpen] = useState(false);

  return (
    <>
      <MobileToggle isOpen={isOpen} onToggle={() => setIsOpen(true)} />
      <SidebarBackdrop isOpen={isOpen} onClose={() => setIsOpen(false)} />

      <aside className={`
        fixed lg:static inset-y-0 left-0 z-40
        w-64 bg-white border-r border-gray-200 flex flex-col h-screen
        transform transition-transform duration-300 ease-in-out
        ${isOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'}
      `}>
        <SidebarHeader user={user} onClose={() => setIsOpen(false)} />
        <SidebarMenu
          menus={getMenus(role)}
          currentPath={pathname}
          onMenuClick={(path) => handleMenuClick(path, router, () => setIsOpen(false))}
        />
        <SidebarFooter onLogout={() => handleLogout(router)} />
      </aside>
    </>
  );
}
