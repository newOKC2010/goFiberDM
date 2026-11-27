export const instant = false;

import AppShell from '@/components/layout/AppShell';

export default function RecordLayout({ children }: { children: React.ReactNode }) {
  return <AppShell>{children}</AppShell>;
}
