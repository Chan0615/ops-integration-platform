import request from '@/utils/request'

export interface AIProvider {
  id: number
  name: string
  base_url: string
  model: string
  builtin: boolean
  active: boolean
  api_key: string
  api_key_set: boolean
  api_key_tail: string
  created_at: string
  updated_at: string
}

export interface MCPSettings {
  enabled: boolean
  default_author: string
}

export interface ProviderInput {
  name: string
  base_url: string
  model: string
  api_key?: string
  active?: boolean
}

export interface SaveMCPInput {
  enabled: boolean
  default_author?: string
}

export const settingsApi = {
  listProviders() {
    return request.get<unknown, AIProvider[]>('/settings/ai/providers')
  },
  createProvider(data: ProviderInput) {
    return request.post<unknown, AIProvider>('/settings/ai/providers', data)
  },
  updateProvider(id: number, data: ProviderInput) {
    return request.put<unknown, AIProvider>(`/settings/ai/providers/${id}`, data)
  },
  deleteProvider(id: number) {
    return request.delete<unknown, null>(`/settings/ai/providers/${id}`)
  },
  activateProvider(id: number) {
    return request.post<unknown, AIProvider>(`/settings/ai/providers/${id}/activate`)
  },
  getMCP() {
    return request.get<unknown, MCPSettings>('/settings/mcp')
  },
  saveMCP(data: SaveMCPInput) {
    return request.put<unknown, MCPSettings>('/settings/mcp', data)
  },
}