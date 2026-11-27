import { Suspense } from 'react'
import StaffRecordView from './StaffRecordView'

export default function ManagerRecordPage() {
  return (
    <Suspense>
      <StaffRecordView />
    </Suspense>
  )
}
