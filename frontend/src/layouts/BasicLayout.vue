<script setup lang="ts">
import { computed, h, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { MenuProps } from 'ant-design-vue'
import { message } from 'ant-design-vue'
import { MenuFoldOutlined, MenuUnfoldOutlined } from '@ant-design/icons-vue'
import { systemApi, type SysMenu, type SysToken } from '@/api/modules/system'
import { authApi } from '@/api/modules/auth'
import { useAuthStore } from '@/stores/modules/auth'
import { iconOf } from '@/utils/icons'
import { roleColor } from '@/utils/colors'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const collapsed = ref(false)

const menus = ref<SysMenu[]>([])
const selectedKeys = computed(() => [route.path])
const openKeys = ref<string[]>([])

// 只展开包含当前路由的父级目录（手风琴）
watch(
  () => [menus.value.length, route.path] as const,
  () => {
    const path = route.path
    const must: string[] = []
    menus.value.forEach((m) => {
      if (m.type !== 'dir') return
      const has = menus.value.some((c) => c.parent_id === m.id && c.path === path)
      if (has) must.push(`dir-${m.id}`)
    })
    openKeys.value = must
  },
  { immediate: true },
)

// 从 sys_menus 动态构建导航，并按当前用户权限过滤菜单
const menuItems = computed<MenuProps['items']>(() => {
  const dirs = menus.value
    .filter((m) => m.type === 'dir')
    .sort((a, b) => a.sort - b.sort)

  const visible: MenuProps['items'] = []
  dirs.forEach((dir) => {
    if (dir.permission && !authStore.has(dir.permission)) return

    const children = menus.value
      .filter((m) => m.parent_id === dir.id && m.type === 'menu' && m.path)
      .filter((m) => !m.permission || authStore.has(m.permission))
      .sort((a, b) => a.sort - b.sort)

    if (children.length === 0 && !dir.path) return

    const icon = (name: string) => {
      const c = iconOf(name)
      return c ? () => h(c) : undefined
    }

    visible.push({
      key: `dir-${dir.id}`,
      icon: icon(dir.icon),
      label: dir.name,
      children: children.map((c) => ({
        key: c.path,
        icon: icon(c.icon),
        label: c.name,
      })),
    })
  })
  return visible
})

const pageTitle = computed(() => (route.meta.title as string) || 'CHANOPS')
const displayName = computed(() => authStore.user?.real_name || authStore.user?.username || '—')
const avatarChar = computed(() => (displayName.value ? displayName.value[0] : 'C'))

const onMenuClick: MenuProps['onClick'] = ({ key }) => {
  if (typeof key === 'string' && key.startsWith('/')) {
    router.push(key)
  }
}

const loadMenus = async () => {
  menus.value = await systemApi.listMenus(0) // 侧边栏只展示平台内置菜单
}

const refreshProfile = async () => {
  try {
    const me = await authApi.me()
    authStore.user = me.user
    authStore.setPermissions(me.permissions)
  } catch {
    // 会话失效时由拦截器统一跳登录
  }
}

// ---------- 我的 Token ----------
const PERM_OPTIONS = [
  { value: '*', label: '全部功能' },
  { value: 'weekly-report', label: '周报' },
  { value: 'ai', label: 'AI 总结' },
]
const myTokens = ref<SysToken[]>([])
const tokenLoading = ref(false)
const tokenModalOpen = ref(false)
const tokenSaving = ref(false)
const tokenForm = reactive({ name: '', permissions: ['*'] as string[] })
const generatedOpen = ref(false)
const generated = ref<SysToken | null>(null)

const loadMyTokens = async () => {
  tokenLoading.value = true
  try {
    myTokens.value = await systemApi.listTokens(true)
  } finally {
    tokenLoading.value = false
  }
}

const onUserMenuOpen = (open: boolean) => {
  if (open) loadMyTokens()
}

const openTokenModal = () => {
  Object.assign(tokenForm, { name: '', permissions: ['*'] })
  tokenModalOpen.value = true
}

const saveToken = async () => {
  if (!tokenForm.name.trim()) {
    message.warning('请填写 Token 名称')
    return
  }
  tokenSaving.value = true
  try {
    const created = await systemApi.createToken({
      name: tokenForm.name.trim(),
      permissions: tokenForm.permissions,
      expires_at: '',
      remark: '',
    })
    tokenModalOpen.value = false
    generated.value = created
    generatedOpen.value = true
    loadMyTokens()
  } finally {
    tokenSaving.value = false
  }
}

const removeToken = async (t: SysToken) => {
  await systemApi.deleteToken(t.id)
  message.success('已删除')
  loadMyTokens()
}

const maskToken = (token: string) => (token.length > 16 ? `${token.slice(0, 12)}…` : token)

const copy = async (text: string) => {
  try {
    await navigator.clipboard.writeText(text)
    message.success('已复制')
  } catch {
    message.error('复制失败，请手动复制')
  }
}

const logout = async () => {
  try {
    await authApi.logout()
  } catch {
    // ignore
  }
  authStore.clear()
  router.push('/login')
}

onMounted(() => {
  loadMenus()
  refreshProfile()
  loadMyTokens()
})

// 路由切换时刷新菜单
watch(() => route.path, loadMenus)
</script>

<template>
  <a-layout class="chanops-layout">
    <a-layout-sider class="chanops-sider" width="232" :collapsed-width="72" v-model:collapsed="collapsed" collapsible>
      <div class="brand" :class="{ collapsed }" @click="router.push('/')">
        <span class="brand-mark">C</span>
        <span v-if="!collapsed" class="brand-title">CHANOPS</span>
      </div>
      <a-menu
        mode="inline"
        :accordion="true"
        :inline-collapsed="collapsed"
        v-model:open-keys="openKeys"
        :selected-keys="selectedKeys"
        :items="menuItems"
        @click="onMenuClick"
      />
      <template #trigger>
        <MenuUnfoldOutlined v-if="collapsed" />
        <MenuFoldOutlined v-else />
      </template>
    </a-layout-sider>

    <a-layout :style="{ marginLeft: collapsed ? '72px' : '232px' }">
      <a-layout-header class="chanops-header">
        <span class="header-title">{{ pageTitle }}<span class="tap">ops</span></span>

        <a-dropdown :trigger="['click']" @open-change="onUserMenuOpen">
          <span class="user-chip">
            <span class="user-ava">{{ avatarChar }}</span>
            <span class="user-name">{{ displayName }}</span>
          </span>
          <template #overlay>
            <div class="user-menu">
              <div class="um-head">
                <span class="user-ava lg">{{ avatarChar }}</span>
                <div class="um-id">
                  <div class="um-name">{{ displayName }}</div>
                  <div class="um-sub">个人信息</div>
                </div>
              </div>

              <div class="um-table">
                <div class="um-row">
                  <span class="um-k">姓名</span>
                  <span class="um-v">{{ authStore.user?.real_name || '—' }}</span>
                </div>
                <div class="um-row">
                  <span class="um-k">用户名</span>
                  <span class="um-v">{{ authStore.user?.username || '—' }}</span>
                </div>
                <div class="um-row">
                  <span class="um-k">邮箱</span>
                  <span class="um-v">{{ authStore.user?.email || '—' }}</span>
                </div>
                <div class="um-row">
                  <span class="um-k">角色</span>
                  <span class="um-v">
                    <template v-if="authStore.user?.roles?.length">
                      <a-tag v-for="r in authStore.user.roles" :key="r" :color="roleColor(r)">{{ r }}</a-tag>
                    </template>
                    <span v-else style="color: var(--faint)">未分配</span>
                  </span>
                </div>
              </div>

              <div class="um-section">我的 Token</div>
              <div class="um-tokens">
                <div v-if="!myTokens.length && !tokenLoading" class="um-empty">
                  <div>暂无 Token</div>
                  <a-button type="link" size="small" @click="openTokenModal">+ 生成一个</a-button>
                </div>
                <div v-for="t in myTokens" :key="t.id" class="um-token">
                  <div class="ut-main">
                    <div class="ut-name">{{ t.name }}</div>
                    <code class="ut-value">{{ maskToken(t.token) }}</code>
                  </div>
                  <a-space :size="4">
                    <a-button type="link" size="small" @click="copy(t.token)">复制</a-button>
                    <a-popconfirm title="删除该 Token？" @confirm="removeToken(t)">
                      <a-button type="link" size="small" danger>删除</a-button>
                    </a-popconfirm>
                  </a-space>
                </div>
              </div>
              <a-button v-if="myTokens.length" block size="small" class="um-new" @click="openTokenModal">
                + 生成新 Token
              </a-button>

              <div class="um-divider"></div>
              <a-button block @click="logout">退出登录</a-button>
            </div>
          </template>
        </a-dropdown>
      </a-layout-header>
      <a-layout-content class="chanops-content">
        <router-view />
      </a-layout-content>
    </a-layout>
  </a-layout>

  <!-- 生成 Token -->
  <a-modal v-model:open="tokenModalOpen" title="生成我的 Token" :confirm-loading="tokenSaving" @ok="saveToken">
    <a-form layout="vertical">
      <a-form-item label="名称" required>
        <a-input v-model:value="tokenForm.name" placeholder="例如：本地 Agent 接入" maxlength="64" />
      </a-form-item>
      <a-form-item label="权限（MCP 可调用的功能）">
        <a-select v-model:value="tokenForm.permissions" mode="multiple" :options="PERM_OPTIONS" />
      </a-form-item>
    </a-form>
  </a-modal>

  <a-modal v-model:open="generatedOpen" title="Token 已生成" :footer="null">
    <a-alert type="warning" show-icon message="Token 只完整显示这一次，请立即复制保存。" />
    <div style="margin-top: 12px" class="um-gen">
      <code class="um-gen-value">{{ generated?.token }}</code>
      <a-button size="small" @click="generated && copy(generated.token)">复制</a-button>
    </div>
  </a-modal>
</template>

<style scoped>
.brand.collapsed {
  justify-content: center;
  padding: 0;
}
:deep(.chanops-sider .ant-layout-sider-trigger) {
  background: var(--bg);
  border-top: 2px solid var(--ink);
  color: var(--ink);
  font-size: 16px;
}
.user-chip {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  cursor: pointer;
  padding: 5px 10px 5px 6px;
  border-radius: 999px;
  transition: background 0.2s ease;
}
.user-chip:hover {
  background: rgba(74, 157, 154, 0.08);
}
.user-ava {
  width: 30px;
  height: 30px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 10px;
  background: var(--primary);
  color: #fff;
  font-weight: 700;
  font-size: 14px;
}
.user-ava.lg {
  width: 42px;
  height: 42px;
  font-size: 18px;
  border-radius: 13px;
  flex-shrink: 0;
}
.user-name {
  color: var(--muted);
  font-weight: 500;
  font-size: 14px;
}

.user-menu {
  width: 336px;
  padding: 14px;
  background: #fff;
  border: 1px solid var(--line);
  border-radius: 16px;
  box-shadow: 0 24px 48px -20px rgba(17, 24, 39, 0.3);
}
.um-head {
  display: flex;
  align-items: center;
  gap: 12px;
}
.um-id { min-width: 0; }
.um-name { font-weight: 700; color: var(--ink); font-size: 15px; }
.um-sub { font-size: 12px; color: var(--faint); margin-top: 2px; }
.um-roles { margin-top: 10px; display: flex; flex-wrap: wrap; gap: 4px; }
.um-table {
  margin-top: 14px;
  border: 1px solid var(--line);
  border-radius: 12px;
  overflow: hidden;
}
.um-row {
  display: flex;
  align-items: center;
  padding: 9px 12px;
  border-bottom: 1px solid var(--line-soft);
  font-size: 13px;
}
.um-row:last-child { border-bottom: none; }
.um-row:nth-child(even) { background: #fafbfb; }
.um-k {
  flex-shrink: 0;
  width: 64px;
  color: var(--faint);
}
.um-v {
  color: var(--ink);
  font-weight: 500;
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.um-section {
  margin: 16px 0 8px;
  font-size: 12px;
  color: var(--faint);
  letter-spacing: 1px;
  font-weight: 600;
}
.um-tokens {
  max-height: 220px;
  overflow: auto;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.um-empty {
  padding: 14px;
  text-align: center;
  color: var(--faint);
  font-size: 13px;
}
.um-token {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 8px 10px;
  border: 1px solid var(--line);
  border-radius: 10px;
}
.ut-main { min-width: 0; }
.ut-name { font-size: 13px; font-weight: 600; color: var(--ink); }
.ut-value { font-size: 11px; color: var(--muted); font-family: var(--mono); }
.um-new { margin-top: 10px; }
.um-divider { height: 1px; background: var(--line); margin: 14px 0; }
.um-gen { display: flex; gap: 8px; align-items: center; }
.um-gen-value {
  flex: 1;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: #fafbfb;
  padding: 6px 10px;
  font-family: var(--mono);
  font-size: 12px;
  word-break: break-all;
}
</style>