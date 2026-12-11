import request from '@/utils/request'

export type ReportStatus = 'draft' | 'submitted'

export interface Section {
  key: string
  title: string
  items: WorkItem[]
}
export interface WorkItem { date: string; project?: string; type?: string; text: string; assignee?: string; status?: string }

export interface WeeklyReport {
  id: number
  author: string
  week_start: string
  week_end: string
  title: string
  status: ReportStatus
  summary: string
  content: Section[]
  submitted_at: string
  created_at: string
  updated_at: string
}

export interface ListParams {
  page: number
  page_size: number
  author?: string
  status?: string
  week_start?: string
  week_start_from?: string
  week_start_to?: string
  keyword?: string
}

export interface ListResult {
  list: WeeklyReport[]
  total: number
  page: number
  page_size: number
}

export interface DayCount {
  date: string
  count: number
}

export interface WeekCount {
  week_start: string
  week_end: string
  count: number
}

export interface WeeklyStats {
  total: number
  draft: number
  submitted: number
  authors: number
  daily: DayCount[]
  weekly: WeekCount[]
  recent: WeeklyReport[]
}

export interface ReportInput {
  author: string
  week_start: string
  title: string
  summary: string
  content: Section[]
}

export const weeklyReportApi = {
  list(params: ListParams) {
    return request.get<unknown, ListResult>('/weekly-report', { params })
  },
  detail(id: number) {
    return request.get<unknown, WeeklyReport>(`/weekly-report/${id}`)
  },
  create(data: ReportInput) {
    return request.post<unknown, WeeklyReport>('/weekly-report', data)
  },
  update(id: number, data: ReportInput) {
    return request.put<unknown, WeeklyReport>(`/weekly-report/${id}`, data)
  },
  submit(id: number) {
    return request.post<unknown, WeeklyReport>(`/weekly-report/${id}/submit`)
  },
  withdraw(id: number) {
    return request.post<unknown, WeeklyReport>(`/weekly-report/${id}/withdraw`)
  },
  remove(id: number) {
    return request.delete<unknown, null>(`/weekly-report/${id}`)
  },
  authors() {
    return request.get<unknown, string[]>('/weekly-report/authors')
  },
  stats() {
    return request.get<unknown, WeeklyStats>('/weekly-report/stats')
  },
  generate(week_start?: string, force = false) {
    return request.post<unknown, WeeklyReport>('/weekly-report/generate', { week_start, force })
  },
}
