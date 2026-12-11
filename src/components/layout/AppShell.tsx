'use client';

import { useEffect, useSyncExternalStore } from 'react';
import { usePathname, useRouter } from 'next/navigation';
import Sidebar from '@/components/sidebar/mainSidebar';
import { AuthUser, UserRole } from '@/global/globalAuth';

const emptySubscribe = () => () => {};

export default function AppShell({ children }: { children: React.ReactNode }) {
  const router   = useRouter();
  const pathname = usePathname();
  const isAuthPage = pathname.startsWith('/auth');
  const role  = useSyncExternalStore<UserRole | null>(emptySubscribe, () => AuthUser.getRole(), () => null);
  const email = useSyncExternalStore(emptySubscribe, () => AuthUser.getEmail(), () => '');

  useEffect(() => {
    if (!isAuthPage && !role) router.replace('/auth?error=auth_failed');
  }, [router, isAuthPage, role]);

  if (isAuthPage) return <>{children}</>;

  return (
    <div className="flex h-screen bg-gray-50">
      <Sidebar user={role ? { id: 0, email, role } : null} role={role ?? undefined} />
      <main className="flex-1 overflow-auto">{children}</main>
    </div>
  );
}
