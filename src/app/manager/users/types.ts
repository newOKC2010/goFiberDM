export interface UserItem {
  id: number
  cid: string
  name: string
  email: string
  role: 'patient' | 'staff'
  is_active: boolean
  created_at: string
}

export interface UserFilters {
  name: string
  role: string    // 'patient' | 'staff' | ''
  status: string  // 'true' | 'false' | ''
}
