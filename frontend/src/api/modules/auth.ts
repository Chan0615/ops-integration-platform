import request from '@/utils/request'
import type { SysUser } from './system'

export interface LoginResult {
  token: string
  user: SysUser
  permissions: string[]
}

export interface MeResult {
  user: SysUser
  permissions: string[]
}

export const authApi = {
  login(data: { username: string; password: string }) {
    return request.post<unknown, LoginResult>('/auth/login', data)
  },
  logout() {
    return request.post<unknown, null>('/auth/logout')
  },
  me() {
    return request.get<unknown, MeResult>('/auth/me')
  },
}