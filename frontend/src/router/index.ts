import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import BasicLayout from '@/layouts/BasicLayout.vue'
import { useAuthStore } from '@/stores/modules/auth'

const routes: RouteRecordRaw[] = [
  { path: '/login', name: 'Login', component: () => import('@/views/login/index.vue'), meta: { title: '登录' } },
  { path: '/', redirect: '/weekly-report' },
  {
    path: '/',
    component: BasicLayout,
    children: [
      {
        path: 'todos',
        name: 'Todos',
        component: () => import('@/views/todo/index.vue'),
        meta: { title: '待办跟进' },
      },
      {
        path: 'weekly-report',
        name: 'WeeklyReport',
        component: () => import('@/views/weekly-report/index.vue'),
        meta: { title: '周报管理' },
      },
      {
        path: 'settings',
        name: 'Settings',
        component: () => import('@/views/settings/index.vue'),
        meta: { title: 'AI / MCP 配置' },
      },
      {
        path: 'system/users',
        name: 'SystemUsers',
        component: () => import('@/views/system/users.vue'),
        meta: { title: '用户管理' },
      },
      {
        path: 'system/roles',
        name: 'SystemRoles',
        component: () => import('@/views/system/roles.vue'),
        meta: { title: '角色管理' },
      },
      {
        path: 'system/menus',
        name: 'SystemMenus',
        component: () => import('@/views/system/menus.vue'),
        meta: { title: '菜单管理' },
      },
      {
        path: 'system/tokens',
        name: 'SystemTokens',
        component: () => import('@/views/system/tokens.vue'),
        meta: { title: 'Token 管理' },
      },
    ],
  },
  { path: '/:pathMatch(.*)*', redirect: '/weekly-report' },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to) => {
  const auth = useAuthStore()
  if (to.path !== '/login' && !auth.isLoggedIn) {
    return '/login'
  }
  if (to.path === '/login' && auth.isLoggedIn) {
    return '/'
  }
  return true
})

export default router
