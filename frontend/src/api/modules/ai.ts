import request from '@/utils/request'

export interface SummarizeResult {
  items: string[]
}

export interface StructuredWorkItem {
  date: string
  project: string
  type: string
  text: string
  assignee: string
  status: string
}

export const aiApi = {
  // AI 调用较慢，单独放宽到 60s（与后端一致），避免被全局 15s 超时切断。
  summarize(text: string) {
    return request.post<unknown, SummarizeResult>('/ai/summarize', { text }, { timeout: 60_000 })
  },
  summarizeStructured(text: string) {
    return request.post<unknown, { items: StructuredWorkItem[] }>('/ai/summarize-structured', { text }, { timeout: 60_000 })
  },
}
