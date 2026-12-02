import { Suspense } from 'react'
import UsersView from './UsersView'

export default function ManagerUsersPage() {
  return (
    <Suspense>
      <UsersView />
    </Suspense>
  )
}
