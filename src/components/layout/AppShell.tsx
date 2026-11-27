'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import Sidebar from '@/components/sidebar/mainSidebar';
import { AuthUser, UserRole } from '@/global/globalAuth';

export default function AppShell({ children }: { children: React.ReactNode }) {
  const router  = useRouter();
  const [role, setRole] = useState<UserRole | null>(null);
  const [email, setEmail] = useState('');

  useEffect(() => {
    const r = AuthUser.getRole();
    if (!r) { router.replace('/auth?error=auth_failed'); return; }
    setRole(r);
    setEmail(AuthUser.getEmail());
  }, [router]);

  return (
    <div className="flex h-screen bg-gray-50">
      <Sidebar user={role ? { id: 0, email, role } : null} role={role ?? undefined} />
      <main className="flex-1 overflow-auto">{children}</main>
    </div>
  );
}
