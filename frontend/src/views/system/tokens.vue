<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import type { TableColumnsType } from 'ant-design-vue'
import { message } from 'ant-design-vue'
import { systemApi, type SysToken, type TokenInput } from '@/api/modules/system'

const loading = ref(false)
const dataSource = ref<SysToken[]>([])

const PERM_OPTIONS = [
  { value: '*', label: '全部功能' },
  { value: 'weekly-report', label: '周报（查询 / 写入周报）' },
  { value: 'ai', label: 'AI 总结' },
]

// 权限树：功能分组下挂具体工具，勾选分组自动勾上其下所有工具。
const PERM_TREE = [
  { value: '*', title: '全部功能' },
  {
    value: 'weekly-report',
    title: '周报（查询 / 写入周报）',
    children: [
      { value: 'weekly-report:list', title: '查询周报' },
      { value: 'weekly-report:daily', title: '写日报 / 查日报' },
      { value: 'weekly-report:generate', title: '生成周报' },
    ],
  },
  {
    value: 'ai',
    title: 'AI 总结',
    children: [{ value: 'ai:summarize', title: '总结对话' }],
  },
]

const permLabel = (p: string) => PERM_OPTIONS.find((o) => o.value === p)?.label ?? p
const permShort = (p: string) => ({ '*': '全部功能', 'weekly-report': '周报', 'ai': 'AI 总结' } as Record<string, string>)[p] ?? p

function keysToPerms(keys: string[]): string[] {
  if (keys.includes('*')) return ['*']
  const out = new Set<string>()
  if (keys.some((k) => k === 'weekly-report' || k.startsWith('weekly-report:'))) out.add('weekly-report')
  if (keys.some((k) => k === 'ai' || k.startsWith('ai:'))) out.add('ai')
  return [...out]
}

function permsToKeys(perms: string[]): string[] {
  if (perms.includes('*')) return ['*']
  const keys: string[] = []
  if (perms.includes('weekly-report')) keys.push('weekly-report')
  if (perms.includes('ai')) keys.push('ai')
  return keys
}

const columns: TableColumnsType<SysToken> = [
  { title: '名称', dataIndex: 'name', key: 'name', width: 140 },
  { title: 'Token', dataIndex: 'token', key: 'token', width: 180 },
  { title: '权限', key: 'permissions', width: 200 },
  { title: '状态', key: 'status', width: 90 },
  { title: '过期时间', dataIndex: 'expires_at', key: 'expires_at', width: 170 },
  { title: '备注', dataIndex: 'remark', key: 'remark', ellipsis: true },
  { title: '操作', key: 'action', width: 260, fixed: 'right' },
]

const modalOpen = ref(false)
const saving = ref(false)
const form = reactive({ name: '', expires_at: '', remark: '' })
const formKeys = ref<string[]>(['*'])

const permModalOpen = ref(false)
const permSaving = ref(false)
const permEditing = ref<SysToken | null>(null)
const permKeys = ref<string[]>([])

const generatedOpen = ref(false)
const generated = ref<SysToken | null>(null)

const fetchList = async () => {
  loading.value = true
  try {
    dataSource.value = await systemApi.listTokens()
  } finally {
    loading.value = false
  }
}

const openCreate = () => {
  Object.assign(form, { name: '', expires_at: '', remark: '' })
  formKeys.value = ['*']
  modalOpen.value = true
}

const save = async () => {
  if (!form.name.trim()) {
    message.warning('请填写 Token 名称')
    return
  }
  const payload: TokenInput = {
    name: form.name.trim(),
    permissions: keysToPerms(formKeys.value),
    expires_at: form.expires_at || '',
    remark: form.remark.trim(),
  }
  saving.value = true
  try {
    const created = await systemApi.createToken(payload)
    modalOpen.value = false
    generated.value = created
    generatedOpen.value = true
    fetchList()
  } finally {
    saving.value = false
  }
}

const toggle = async (record: SysToken) => {
  await systemApi.updateToken(record.id, {
    name: record.name,
    permissions: record.permissions,
    expires_at: record.expires_at,
    remark: record.remark,
    status: !record.status,
  })
  message.success(record.status ? '已停用' : '已启用')
  fetchList()
}

const updatePermissions = async (record: SysToken, permissions: string[]) => {
  await systemApi.updateToken(record.id, {
    name: record.name,
    permissions,
    expires_at: record.expires_at,
    remark: record.remark,
  })
  message.success('权限已更新')
  fetchList()
}

const openPermModal = (record: SysToken) => {
  permEditing.value = record
  permKeys.value = permsToKeys(record.permissions)
  permModalOpen.value = true
}

const savePerms = async () => {
  if (!permEditing.value) return
  permSaving.value = true
  try {
    await updatePermissions(permEditing.value, keysToPerms(permKeys.value))
    permModalOpen.value = false
  } finally {
    permSaving.value = false
  }
}

const remove = async (record: SysToken) => {
  await systemApi.deleteToken(record.id)
  message.success(`已删除「${record.name}」`)
  fetchList()
}

const copy = async (text: string) => {
  try {
    await navigator.clipboard.writeText(text)
    message.success('已复制')
  } catch {
    message.error('复制失败，请手动复制')
  }
}

const mask = (token: string) => (token.length > 16 ? `${token.slice(0, 12)}…` : token)

onMounted(fetchList)
</script>

<template>
  <div>
    <div class="collage-card page-head">
      <h1 class="page-title">Token<span class="accent">管理</span></h1>
      <p class="page-sub">Tokens — 平台访问 Token，也用于 MCP 鉴权、按权限分配给 MCP。</p>
    </div>

    <div class="collage-card table-card">
      <div class="table-toolbar">
        <span class="toolbar-title">Token 列表<span class="mono">/ tokens /</span></span>
        <a-button v-permission="'system:token:add'" type="primary" @click="openCreate">+ 生成 Token</a-button>
      </div>

      <a-table
        :columns="columns"
        :data-source="dataSource"
        :loading="loading"
        row-key="id"
        size="middle"
        :pagination="false"
        :scroll="{ x: 1100 }"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'token'">
            <code class="font-mono">{{ mask(record.token) }}</code>
          </template>
          <template v-else-if="column.key === 'permissions'">
            <a-space :size="4" wrap>
              <a-tag v-for="p in record.permissions" :key="p" :color="p === '*' ? 'blue' : 'default'">{{ permShort(p) }}</a-tag>
            </a-space>
          </template>
          <template v-else-if="column.key === 'status'">
            <a-tag :color="record.status ? 'green' : 'default'">
              {{ record.status ? '启用' : '停用' }}
            </a-tag>
          </template>
          <template v-else-if="column.key === 'expires_at'">
            <span>{{ record.expires_at || '永不过期' }}</span>
          </template>
          <template v-else-if="column.key === 'action'">
            <a-space>
              <a-button type="link" size="small" @click="copy(record.token)">复制</a-button>
              <a-button type="link" size="small" @click="openPermModal(record)">权限</a-button>
              <a-button v-permission="'system:token:update'" type="link" size="small" @click="toggle(record)">
                {{ record.status ? '停用' : '启用' }}
              </a-button>
              <a-popconfirm title="确定删除该 Token？" @confirm="remove(record)">
                <a-button v-permission="'system:token:delete'" type="link" size="small" danger>删除</a-button>
              </a-popconfirm>
            </a-space>
          </template>
        </template>
      </a-table>
    </div>

    <a-modal v-model:open="modalOpen" title="生成 Token" :confirm-loading="saving" @ok="save">
      <a-form layout="vertical">
        <a-form-item label="名称" required>
          <a-input v-model:value="form.name" placeholder="例如：本地 Agent 接入" maxlength="64" />
        </a-form-item>
        <a-form-item label="权限（决定 MCP 可调用的功能）">
          <a-tree-select
            v-model:value="formKeys"
            multiple
            tree-checkable
            :tree-data="PERM_TREE"
            :tree-default-expand-all="true"
            style="width: 100%"
            placeholder="勾选功能，* 表示全部"
          />
        </a-form-item>
        <a-form-item label="过期时间（留空=永不过期）">
          <a-date-picker
            v-model:value="form.expires_at"
            show-time
            value-format="YYYY-MM-DD HH:mm:ss"
            style="width: 100%"
            placeholder="选择过期时间"
          />
        </a-form-item>
        <a-form-item label="备注">
          <a-textarea v-model:value="form.remark" :rows="2" placeholder="备注（可选）" />
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:open="generatedOpen" title="Token 已生成" :footer="null">
      <a-alert type="warning" show-icon message="Token 只完整显示这一次，请立即复制保存。" />
      <div style="margin-top: 12px" class="kvs">
        <div class="kv">
          <span class="kv-label">Token</span>
          <code class="kv-value font-mono">{{ generated?.token }}</code>
          <a-button size="small" @click="generated && copy(generated.token)">复制</a-button>
        </div>
        <div class="kv">
          <span class="kv-label">权限</span>
          <span>{{ generated?.permissions.map(permLabel).join('、') }}</span>
        </div>
      </div>
      <p class="empty-hint" style="margin-top: 12px">
        该 Token 可用于 MCP：在「系统设置 → MCP 配置」开启后，作为 Authorization: Bearer &lt;token&gt; 接入本地 Agent。
      </p>
    </a-modal>

    <a-modal v-model:open="permModalOpen" title="编辑权限" :confirm-loading="permSaving" @ok="savePerms">
      <a-tree-select
        v-model:value="permKeys"
        multiple
        tree-checkable
        :tree-data="PERM_TREE"
        :tree-default-expand-all="true"
        style="width: 100%"
        placeholder="勾选功能，* 表示全部"
      />
    </a-modal>
  </div>
</template>

<style scoped>
.kvs {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.kv {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.kv-label {
  font-family: var(--mono);
  font-size: 12px;
  letter-spacing: 1px;
  color: var(--faint);
  min-width: 48px;
}
.kv-value {
  border: 1px solid var(--line);
  border-radius: 8px;
  background: #fff;
  padding: 4px 8px;
  word-break: break-all;
  max-width: 360px;
}
</style>