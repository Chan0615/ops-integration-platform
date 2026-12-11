import request from '@/utils/request'

export interface SysUser {
  id: number
  username: string
  real_name: string
  email: string
  manager_id: number
  status: boolean
  remark: string
  roles: string[]
  role_ids: number[]
  created_at: string
  updated_at: string
}

export interface SysRole {
  id: number
  project_id: number
  name: string
  code: string
  description: string
  status: boolean
  created_at: string
  updated_at: string
}

export interface SysMenu {
  id: number
  project_id: number
  parent_id: number
  name: string
  type: 'dir' | 'menu' | 'button'
  path: string
  icon: string
  permission: string
  sort: number
  status: boolean
  created_at: string
  updated_at: string
}

export interface SysProject {
  id: number
  name: string
  code: string
  description: string
  status: boolean
  created_at: string
  updated_at: string
}

export interface SysToken {
  id: number
  name: string
  token: string
  status: boolean
  permissions: string[]
  expires_at: string
  remark: string
  created_at: string
  updated_at: string
}

export interface UserInput {
  username: string
  real_name: string
  email: string
  manager_id: number
  password?: string
  status: boolean
  remark: string
}

export interface RoleInput {
  project_id: number
  name: string
  code: string
  description: string
  status: boolean
}

export interface MenuInput {
  project_id: number
  parent_id: number
  name: string
  type: 'dir' | 'menu' | 'button'
  path: string
  icon: string
  permission: string
  sort: number
  status: boolean
}

export interface ProjectInput {
  name: string
  code: string
  description: string
  status: boolean
}

export interface TokenInput {
  name: string
  permissions: string[]
  expires_at: string
  remark: string
}

export interface TokenUpdateInput extends TokenInput {
  status?: boolean
}

export const systemApi = {
  // 用户
  listUsers() {
    return request.get<unknown, SysUser[]>('/system/users')
  },
  createUser(data: UserInput) {
    return request.post<unknown, SysUser>('/system/users', data)
  },
  updateUser(id: number, data: UserInput) {
    return request.put<unknown, SysUser>(`/system/users/${id}`, data)
  },
  deleteUser(id: number) {
    return request.delete<unknown, null>(`/system/users/${id}`)
  },
  getUserRoles(id: number) {
    return request.get<unknown, { user_id: number; role_ids: number[] }>(`/system/users/${id}/roles`)
  },
  setUserRoles(id: number, role_ids: number[]) {
    return request.put<unknown, null>(`/system/users/${id}/roles`, { role_ids })
  },
  getUserPermissions(id: number) {
    return request.get<unknown, { user_id: number; permissions: string[] }>(`/system/users/${id}/permissions`)
  },
  // 角色
  listRoles(project_id?: number) {
    return request.get<unknown, SysRole[]>('/system/roles', {
      params: project_id === undefined ? {} : { project_id },
    })
  },
  createRole(data: RoleInput) {
    return request.post<unknown, SysRole>('/system/roles', data)
  },
  updateRole(id: number, data: RoleInput) {
    return request.put<unknown, SysRole>(`/system/roles/${id}`, data)
  },
  deleteRole(id: number) {
    return request.delete<unknown, null>(`/system/roles/${id}`)
  },
  getRolePermissions(id: number) {
    return request.get<unknown, { role_id: number; permissions: string[] }>(`/system/roles/${id}/permissions`)
  },
  setRolePermissions(id: number, permissions: string[]) {
    return request.put<unknown, null>(`/system/roles/${id}/permissions`, { permissions })
  },
  // 菜单
  listMenus(project_id?: number) {
    return request.get<unknown, SysMenu[]>('/system/menus', {
      params: project_id === undefined ? {} : { project_id },
    })
  },
  createMenu(data: MenuInput) {
    return request.post<unknown, SysMenu>('/system/menus', data)
  },
  updateMenu(id: number, data: MenuInput) {
    return request.put<unknown, SysMenu>(`/system/menus/${id}`, data)
  },
  deleteMenu(id: number) {
    return request.delete<unknown, null>(`/system/menus/${id}`)
  },
  // Token
  listTokens(mine?: boolean) {
    return request.get<unknown, SysToken[]>('/system/tokens', {
      params: mine ? { mine: 1 } : {},
    })
  },
  createToken(data: TokenInput) {
    return request.post<unknown, SysToken>('/system/tokens', data)
  },
  updateToken(id: number, data: TokenUpdateInput) {
    return request.put<unknown, SysToken>(`/system/tokens/${id}`, data)
  },
  deleteToken(id: number) {
    return request.delete<unknown, null>(`/system/tokens/${id}`)
  },
  // 项目
  listProjects() {
    return request.get<unknown, SysProject[]>('/system/projects')
  },
  createProject(data: ProjectInput) {
    return request.post<unknown, SysProject>('/system/projects', data)
  },
  updateProject(id: number, data: ProjectInput) {
    return request.put<unknown, SysProject>(`/system/projects/${id}`, data)
  },
  deleteProject(id: number) {
    return request.delete<unknown, null>(`/system/projects/${id}`)
  },
}