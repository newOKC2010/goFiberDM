import { Suspense } from 'react'
import MineRecordView from './MineRecordView'

export default function ManagerRecordMinePage() {
  return (
    <Suspense>
      <MineRecordView />
    </Suspense>
  )
}
