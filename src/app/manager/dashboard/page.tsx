import { Suspense } from 'react'
import DashboardView from './DashboardView'

export default function ManagerDashboardPage() {
  return (
    <Suspense>
      <DashboardView />
    </Suspense>
  )
}
