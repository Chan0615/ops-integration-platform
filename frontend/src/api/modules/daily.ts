import request from '@/utils/request'

export interface DailyEntry {
  id?: number
  entry_date: string
  project: string
  type: string
  text: string
  assignee: string
  status: string
  source?: string
}

export interface ReplaceWeekResult {
  items: DailyEntry[]
  weekly_refreshed: boolean
}

export const dailyApi = {
  list(params?: { from?: string; to?: string }) {
    return request.get<unknown, DailyEntry[]>('/daily-entries', { params })
  },
  replaceWeek(data: { from: string; to: string; entries: DailyEntry[] }) {
    return request.post<unknown, ReplaceWeekResult>('/daily-entries', data)
  },
  remove(id: number) {
    return request.delete<unknown, null>(`/daily-entries/${id}`)
  },
}