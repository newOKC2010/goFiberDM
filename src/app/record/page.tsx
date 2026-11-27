import { Suspense } from 'react'
import RecordView from './RecordView'

export default function RecordPage() {
  return (
    <Suspense>
      <RecordView />
    </Suspense>
  )
}
