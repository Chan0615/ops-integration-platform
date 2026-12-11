import request from '@/utils/request'

export type TodoStatus = 'pending' | 'done' | 'overdue'
export type TodoFieldType = 'text' | 'url' | 'image' | 'select'

export interface TodoField {
  id: number
  name: string
  type: TodoFieldType
  options: string
  sort: number
  created_at?: string
  updated_at?: string
}

export interface TodoInput {
  title: string
  content: string
  user_id: number | null
  priority: number
  due_date: string | null
  extra?: Record<string, string>
}

export interface TodoItem extends TodoInput {
  id: number
  assignee: string
  assignee_name: string
  status: TodoStatus
  is_done: boolean
  overdue_days: number | null
  completed_at: string
  extra: Record<string, string>
  created_at: string
}

export interface TodoFieldInput {
  name: string
  type: TodoFieldType
  options: string
  sort?: number
}

export interface TodoCount { assignee: string; count: number }
export interface TodoStats {
  total: number
  pending: number
  done: number
  overdue: number
  done_rate: number
  by_assignee: TodoCount[]
}
export interface TodoList {
  items: TodoItem[]
  total: number
  page: number
  page_size: number
  groups?: TodoCount[]
}

export const todoApi = {
  list: (params: Record<string, string | number>) => request.get<unknown, TodoList>('/todos', { params }),
  stats: () => request.get<unknown, TodoStats>('/todos/stats'),
  create: (data: TodoInput) => request.post<unknown, TodoItem>('/todos', data),
  update: (id: number, data: TodoInput) => request.put<unknown, TodoItem>(`/todos/${id}`, data),
  done: (id: number, is_done: boolean) => request.patch<unknown, TodoItem>(`/todos/${id}/done`, { is_done }),
  remove: (id: number) => request.delete<unknown, { deleted: boolean }>(`/todos/${id}`),
  listFields: () => request.get<unknown, TodoField[]>('/todos/fields'),
  createField: (data: TodoFieldInput) => request.post<unknown, TodoField>('/todos/fields', data),
  updateField: (id: number, data: TodoFieldInput) => request.put<unknown, TodoField>(`/todos/fields/${id}`, data),
  deleteField: (id: number) => request.delete<unknown, { deleted: boolean }>(`/todos/fields/${id}`),
}