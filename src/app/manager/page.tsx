'use client';

import { useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { AuthUser, USER_ROLES, getHomePath } from '@/global/globalAuth';

// /manager → redirect ไปหน้าหลักตาม role
export default function ManagerPage() {
  const router = useRouter();

  useEffect(() => {
    router.replace(getHomePath(AuthUser.getRole() ?? USER_ROLES.PATIENT));
  }, [router]);

  return null;
}
