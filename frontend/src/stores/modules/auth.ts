import { defineStore } from 'pinia'
import type { SysUser } from '@/api/modules/system'

const TOKEN_KEY = 'chanops_token'
const USER_KEY = 'chanops_user'
const PERM_KEY = 'chanops_perms'

function readUser(): SysUser | null {
  try {
    const s = localStorage.getItem(USER_KEY)
    return s ? (JSON.parse(s) as SysUser) : null
  } catch {
    return null
  }
}

function readPerms(): string[] {
  try {
    const s = localStorage.getItem(PERM_KEY)
    return s ? (JSON.parse(s) as string[]) : []
  } catch {
    return []
  }
}

/** 判断权限集合是否包含某个权限码（支持 * 与 x:* 通配）。 */
export function hasPermission(perms: string[], code: string): boolean {
  if (!code) return true
  return perms.some((p) => {
    if (p === '*' || p === code) return true
    if (p.endsWith(':*')) return code.startsWith(p.slice(0, -1))
    return false
  })
}

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem(TOKEN_KEY) || '',
    user: readUser(),
    permissions: readPerms(),
  }),
  getters: {
    isLoggedIn: (state) => !!state.token,
  },
  actions: {
    setAuth(token: string, user: SysUser, permissions: string[]) {
      this.token = token
      this.user = user
      this.permissions = permissions ?? []
      localStorage.setItem(TOKEN_KEY, token)
      localStorage.setItem(USER_KEY, JSON.stringify(user))
      localStorage.setItem(PERM_KEY, JSON.stringify(this.permissions))
    },
    setPermissions(permissions: string[]) {
      this.permissions = permissions ?? []
      localStorage.setItem(PERM_KEY, JSON.stringify(this.permissions))
    },
    has(code: string) {
      return hasPermission(this.permissions, code)
    },
    clear() {
      this.token = ''
      this.user = null
      this.permissions = []
      localStorage.removeItem(TOKEN_KEY)
      localStorage.removeItem(USER_KEY)
      localStorage.removeItem(PERM_KEY)
    },
  },
})

export default useAuthStore