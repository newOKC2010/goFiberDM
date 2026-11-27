import type { StaffFilters } from './types'

// reuse helpers + เกณฑ์ผิดปกติจากหน้า /record
export {
  THRESHOLD, isSugarAbnormal, isBpAbnormal, isAbnormal,
  MEAL_LABELS, toApiDate, fmtDT,
} from '@/app/record/utils'

export const EMPTY_FILTERS: StaffFilters = {
  cid: '', name: '',
  date_from: '', date_to: '',
  time_from: '', time_to: '',
  meal_timing: '',
}
