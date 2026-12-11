<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import type { TableColumnsType } from 'ant-design-vue'
import { message } from 'ant-design-vue'
import { systemApi, type SysRole, type SysMenu, type SysProject, type RoleInput } from '@/api/modules/system'

const loading = ref(false)
const dataSource = ref<SysRole[]>([])
const menuList = ref<SysMenu[]>([])
const projects = ref<SysProject[]>([])

const projectKey = ref('all')
const projectOptions = computed(() => [
  { value: 'all', label: '全部' },
  { value: '0', label: '平台内置' },
  ...projects.value.map((p) => ({ value: String(p.id), label: p.name })),
])
const currentProjectID = computed(() => {
  if (projectKey.value === 'all' || projectKey.value === '0') return 0
  const n = Number(projectKey.value)
  return Number.isFinite(n) ? n : 0
})
const projectName = (pid: number) =>
  pid === 0 ? '平台内置' : projects.value.find((p) => p.id === pid)?.name ?? `项目#${pid}`

const columns: TableColumnsType<SysRole> = [
  { title: '角色名称', dataIndex: 'name', key: 'name', width: 170 },
  { title: '角色编码', dataIndex: 'code', key: 'code', width: 190 },
  { title: '所属项目', key: 'project', width: 130 },
  { title: '描述', dataIndex: 'description', key: 'description', ellipsis: true },
  { title: '状态', key: 'status', width: 90 },
  { title: '操作', key: 'action', width: 200, fixed: 'right' },
]

const modalOpen = ref(false)
const saving = ref(false)
const editingId = ref<number | null>(null)

const form = reactive({ project_id: 0, name: '', code: '', description: '', status: true })

// 权限分配
const permModalOpen = ref(false)
const permSaving = ref(false)
const permTarget = ref<SysRole | null>(null)

interface PermNode {
  key: string
  title: string
  permission?: string
  children?: PermNode[]
}

// 把菜单（目录 → 页面 → 按钮）构造成权限树：勾选菜单会勾上它下面挂的按钮权限。
const menuTree = computed<PermNode[]>(() => {
  const byParent = new Map<number, SysMenu[]>()
  for (const m of menuList.value) {
    const arr = byParent.get(m.parent_id) ?? []
    arr.push(m)
    byParent.set(m.parent_id, arr)
  }
  const build = (pid: number): PermNode[] =>
    (byParent.get(pid) ?? []).map((m) => {
      const children = build(m.id)
      return {
        key: `m${m.id}`,
        title: `${m.name}${m.permission ? `（${m.permission}）` : ''}`,
        permission: m.permission || undefined,
        children: children.length ? children : undefined,
      }
    })
  return build(0)
})

const hasStar = ref(false)
const treeCheckedKeys = ref<string[]>([])

function keysForPermissions(perms: string[]): string[] {
  const keys: string[] = []
  const walk = (nodes: PermNode[]) => {
    for (const n of nodes) {
      if (n.permission && perms.includes(n.permission)) keys.push(n.key)
      if (n.children) walk(n.children)
    }
  }
  walk(menuTree.value)
  return keys
}

function permissionsForKeys(keys: string[]): string[] {
  const keySet = new Set(keys)
  const perms: string[] = []
  const walk = (nodes: PermNode[]) => {
    for (const n of nodes) {
      if (n.permission && keySet.has(n.key)) perms.push(n.permission)
      if (n.children) walk(n.children)
    }
  }
  walk(menuTree.value)
  return perms
}

const fetchList = async () => {
  loading.value = true
  try {
    const pid = projectKey.value === 'all' ? undefined : Number(projectKey.value)
    dataSource.value = await systemApi.listRoles(pid)
  } finally {
    loading.value = false
  }
}

const fetchProjects = async () => {
  projects.value = await systemApi.listProjects()
}

const fetchMenus = async () => {
  menuList.value = await systemApi.listMenus()
}

watch(projectKey, fetchList)

const openCreate = () => {
  editingId.value = null
  Object.assign(form, { project_id: currentProjectID.value, name: '', code: '', description: '', status: true })
  modalOpen.value = true
}

const openEdit = (record: SysRole) => {
  editingId.value = record.id
  Object.assign(form, {
    project_id: record.project_id,
    name: record.name,
    code: record.code,
    description: record.description,
    status: record.status,
  })
  modalOpen.value = true
}

const save = async () => {
  if (!form.name.trim() || !form.code.trim()) {
    message.warning('请填写角色名称和编码')
    return
  }
  const payload: RoleInput = {
    project_id: form.project_id,
    name: form.name.trim(),
    code: form.code.trim(),
    description: form.description.trim(),
    status: form.status,
  }
  saving.value = true
  try {
    if (editingId.value) {
      await systemApi.updateRole(editingId.value, payload)
      message.success('角色已更新')
    } else {
      await systemApi.createRole(payload)
      message.success('角色已创建')
    }
    modalOpen.value = false
    fetchList()
  } finally {
    saving.value = false
  }
}

const remove = async (record: SysRole) => {
  await systemApi.deleteRole(record.id)
  message.success(`已删除「${record.name}」`)
  fetchList()
}

const openPermModal = async (record: SysRole) => {
  permTarget.value = record
  const res = await systemApi.getRolePermissions(record.id)
  hasStar.value = res.permissions.includes('*')
  treeCheckedKeys.value = keysForPermissions(res.permissions)
  permModalOpen.value = true
}

const savePerms = async () => {
  if (!permTarget.value) return
  const perms = permissionsForKeys(treeCheckedKeys.value)
  if (hasStar.value) perms.push('*')
  permSaving.value = true
  try {
    await systemApi.setRolePermissions(permTarget.value.id, perms)
    message.success('权限已保存')
    permModalOpen.value = false
  } finally {
    permSaving.value = false
  }
}

onMounted(() => {
  fetchProjects()
  fetchMenus()
  fetchList()
})
</script>

<template>
  <div>
    <div class="collage-card page-head">
      <h1 class="page-title">角色<span class="accent">管理</span></h1>
      <p class="page-sub">Roles — 角色与权限分配。</p>
    </div>

    <div class="collage-card table-card">
      <div class="table-toolbar">
        <span class="toolbar-title">角色列表<span class="mono">/ roles /</span></span>
        <a-space>
          <a-select v-model:value="projectKey" :options="projectOptions" style="width: 160px" />
          <a-button v-permission="'system:role:add'" type="primary" @click="openCreate">+ 新增角色</a-button>
        </a-space>
      </div>

      <a-table
        :columns="columns"
        :data-source="dataSource"
        :loading="loading"
        row-key="id"
        size="middle"
        :pagination="false"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'project'">
            <span>{{ projectName(record.project_id) }}</span>
          </template>
          <template v-else-if="column.key === 'status'">
            <a-tag :color="record.status ? 'green' : 'default'">
              {{ record.status ? '启用' : '禁用' }}
            </a-tag>
          </template>
          <template v-else-if="column.key === 'action'">
            <a-space>
              <a-button v-permission="'system:role:perm'" type="link" size="small" @click="openPermModal(record)">权限</a-button>
              <a-button v-permission="'system:role:edit'" type="link" size="small" @click="openEdit(record)">编辑</a-button>
              <a-popconfirm title="确定删除该角色？" @confirm="remove(record)">
                <a-button v-permission="'system:role:delete'" type="link" size="small" danger>删除</a-button>
              </a-popconfirm>
            </a-space>
          </template>
        </template>
      </a-table>
    </div>

    <a-modal v-model:open="modalOpen" :title="editingId ? '编辑角色' : '新增角色'" :confirm-loading="saving" @ok="save">
      <a-form layout="vertical">
        <a-form-item v-if="form.project_id" label="所属项目">
          <span style="color: var(--muted)">{{ projectName(form.project_id) }}</span>
        </a-form-item>
        <a-form-item label="角色名称" required>
          <a-input v-model:value="form.name" placeholder="例如：运维工程师" maxlength="64" />
        </a-form-item>
        <a-form-item label="角色编码" required>
          <a-input v-model:value="form.code" placeholder="例如：ops" maxlength="64" class="font-mono" />
        </a-form-item>
        <a-form-item label="描述">
          <a-textarea v-model:value="form.description" :rows="2" placeholder="角色描述（可选）" />
        </a-form-item>
        <a-form-item label="状态">
          <a-switch v-model:checked="form.status" checked-children="启用" un-checked-children="禁用" />
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:open="permModalOpen" :title="`角色权限 — ${permTarget?.name ?? ''}`" :confirm-loading="permSaving" @ok="savePerms" width="560px">
      <a-checkbox v-model:checked="hasStar">
        拥有全部权限（<code>*</code>）
      </a-checkbox>
      <a-divider style="margin: 12px 0" />
      <p class="empty-hint" style="margin-bottom: 8px">勾选菜单会勾上其下挂的按钮权限；展开可勾选单个按钮权限。</p>
      <div class="perm-tree">
        <a-tree
          v-model:checked-keys="treeCheckedKeys"
          :tree-data="menuTree"
          checkable
          default-expand-all
          :selectable="false"
        />
      </div>
    </a-modal>
  </div>
</template>

<style scoped>
.perm-tree {
  max-height: 420px;
  overflow: auto;
  border: 1px solid var(--line, rgba(45, 45, 45, 0.12));
  border-radius: 10px;
  padding: 8px 12px;
  background: rgba(255, 255, 255, 0.4);
}
</style>