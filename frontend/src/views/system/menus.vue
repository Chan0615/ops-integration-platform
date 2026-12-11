<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import type { TableColumnsType } from 'ant-design-vue'
import { message } from 'ant-design-vue'
import { systemApi, type SysMenu, type SysProject, type MenuInput } from '@/api/modules/system'
import { iconOf, iconOptions } from '@/utils/icons'

interface MenuTreeNode extends SysMenu {
  children?: MenuTreeNode[]
}

const loading = ref(false)
const dataSource = ref<SysMenu[]>([])
const projects = ref<SysProject[]>([])
const expandedKeys = ref<number[]>([])

// 项目过滤：'all'=全部，'0'=平台内置，其余为项目 ID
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

const typeMap: Record<string, { text: string; color: string }> = {
  dir: { text: '目录', color: 'blue' },
  menu: { text: '菜单', color: 'green' },
  button: { text: '按钮', color: 'purple' },
}

const columns: TableColumnsType<MenuTreeNode> = [
  { title: '名称', dataIndex: 'name', key: 'name', width: 200 },
  { title: '类型', key: 'type', width: 90 },
  { title: '图标', key: 'icon', width: 170 },
  { title: '路径', dataIndex: 'path', key: 'path', width: 160 },
  { title: '权限标识', dataIndex: 'permission', key: 'permission', width: 180, ellipsis: true },
  { title: '排序', dataIndex: 'sort', key: 'sort', width: 70 },
  { title: '状态', key: 'status', width: 80 },
  { title: '操作', key: 'action', width: 190, fixed: 'right' },
]

const typeOptions = [
  { value: 'dir', label: '目录' },
  { value: 'menu', label: '菜单' },
  { value: 'button', label: '按钮' },
]

const modalOpen = ref(false)
const saving = ref(false)
const editingId = ref<number | null>(null)
const fixedParentName = ref('')

const form = reactive({
  project_id: 0,
  parent_id: 0,
  name: '',
  type: 'menu' as MenuInput['type'],
  path: '',
  icon: '',
  permission: '',
  sort: 0,
  status: true,
})

function buildTree(list: SysMenu[]): MenuTreeNode[] {
  const byParent = new Map<number, SysMenu[]>()
  list.forEach((m) => {
    const arr = byParent.get(m.parent_id) ?? []
    arr.push(m)
    byParent.set(m.parent_id, arr)
  })
  const build = (pid: number): MenuTreeNode[] =>
    (byParent.get(pid) ?? [])
      .sort((a, b) => a.sort - b.sort)
      .map((m) => ({ ...m, children: build(m.id) }))
  return build(0)
}

const treeData = computed(() => buildTree(dataSource.value))

const collectExpandable = (nodes: MenuTreeNode[]): number[] =>
  nodes.flatMap((n) =>
    n.children && n.children.length ? [n.id, ...collectExpandable(n.children)] : collectExpandable(n.children ?? []),
  )

const expandAll = () => {
  expandedKeys.value = collectExpandable(treeData.value)
}
const collapseAll = () => {
  expandedKeys.value = []
}
const onExpandedRowsChange = (keys: readonly (string | number)[]) => {
  expandedKeys.value = keys.map(Number)
}

const parentOptions = computed(() => [
  { value: 0, label: '顶级' },
  ...dataSource.value
    .filter((i) => i.id !== editingId.value && i.type !== 'button')
    .map((i) => ({ value: i.id, label: `${i.type === 'dir' ? '目录 · ' : '菜单 · '}${i.name}` })),
])

const fetchList = async () => {
  loading.value = true
  try {
    const pid = projectKey.value === 'all' ? undefined : Number(projectKey.value)
    dataSource.value = await systemApi.listMenus(pid)
  } finally {
    loading.value = false
  }
}

const fetchProjects = async () => {
  projects.value = await systemApi.listProjects()
}

watch(projectKey, fetchList)

const openCreate = () => {
  editingId.value = null
  fixedParentName.value = ''
  Object.assign(form, {
    project_id: currentProjectID.value,
    parent_id: 0,
    name: '',
    type: 'menu',
    path: '',
    icon: '',
    permission: '',
    sort: 0,
    status: true,
  })
  modalOpen.value = true
}

const openCreateChild = (record: MenuTreeNode) => {
  editingId.value = null
  fixedParentName.value = record.name
  Object.assign(form, {
    project_id: record.project_id,
    parent_id: record.id,
    name: '',
    type: record.type === 'dir' ? 'menu' : 'button',
    path: '',
    icon: '',
    permission: '',
    sort: 0,
    status: true,
  })
  modalOpen.value = true
}

const openEdit = (record: MenuTreeNode) => {
  editingId.value = record.id
  fixedParentName.value = ''
  Object.assign(form, {
    project_id: record.project_id,
    parent_id: record.parent_id,
    name: record.name,
    type: record.type,
    path: record.path,
    icon: record.icon,
    permission: record.permission,
    sort: record.sort,
    status: record.status,
  })
  modalOpen.value = true
}

const save = async () => {
  if (!form.name.trim()) {
    message.warning('请填写菜单名称')
    return
  }
  const payload: MenuInput = {
    project_id: form.project_id,
    parent_id: form.parent_id,
    name: form.name.trim(),
    type: form.type,
    path: form.path.trim(),
    icon: form.icon,
    permission: form.permission.trim(),
    sort: form.sort,
    status: form.status,
  }
  saving.value = true
  try {
    if (editingId.value) {
      await systemApi.updateMenu(editingId.value, payload)
      message.success('菜单已更新')
    } else {
      await systemApi.createMenu(payload)
      message.success('菜单已创建')
    }
    modalOpen.value = false
    fetchList()
  } finally {
    saving.value = false
  }
}

const remove = async (record: MenuTreeNode) => {
  await systemApi.deleteMenu(record.id)
  message.success(`已删除「${record.name}」`)
  fetchList()
}

onMounted(() => {
  fetchProjects()
  fetchList()
})
</script>

<template>
  <div>
    <div class="collage-card page-head">
      <h1 class="page-title">菜单<span class="accent">管理</span></h1>
      <p class="page-sub">Menus — 折叠的目录 / 菜单 / 按钮层级。</p>
    </div>

    <div class="collage-card table-card">
      <div class="table-toolbar">
        <span class="toolbar-title">菜单树<span class="mono">/ menus /</span></span>
        <a-space>
          <a-select v-model:value="projectKey" :options="projectOptions" style="width: 160px" />
          <a-button size="small" @click="expandAll">展开全部</a-button>
          <a-button size="small" @click="collapseAll">收起全部</a-button>
          <a-button v-permission="'system:menu:add'" type="primary" @click="openCreate">+ 新增菜单</a-button>
        </a-space>
      </div>

      <a-table
        :columns="columns"
        :data-source="treeData"
        :loading="loading"
        row-key="id"
        size="middle"
        :pagination="false"
        :expanded-row-keys="expandedKeys"
        :scroll="{ x: 1180 }"
        @expanded-rows-change="onExpandedRowsChange"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'type'">
            <a-tag :color="typeMap[record.type]?.color">
              {{ typeMap[record.type]?.text ?? record.type }}
            </a-tag>
          </template>
          <template v-else-if="column.key === 'icon'">
            <span class="menu-icon">
              <component :is="iconOf(record.icon)" v-if="iconOf(record.icon)" />
              <span v-else class="mono" style="color: var(--faint)">—</span>
              <span v-if="record.icon" class="mono" style="font-size: 12px; color: var(--muted)">
                {{ record.icon }}
              </span>
            </span>
          </template>
          <template v-else-if="column.key === 'permission'">
            <code class="font-mono">{{ record.permission || '—' }}</code>
          </template>
          <template v-else-if="column.key === 'status'">
            <a-tag :color="record.status ? 'green' : 'default'">
              {{ record.status ? '启用' : '禁用' }}
            </a-tag>
          </template>
          <template v-else-if="column.key === 'action'">
            <a-space>
              <a-button v-if="record.type !== 'button'" v-permission="'system:menu:add'" type="link" size="small" @click="openCreateChild(record)">
                新增子级
              </a-button>
              <a-button v-permission="'system:menu:edit'" type="link" size="small" @click="openEdit(record)">编辑</a-button>
              <a-popconfirm title="删除会同时删除其子级，确定？" @confirm="remove(record)">
                <a-button v-permission="'system:menu:delete'" type="link" size="small" danger>删除</a-button>
              </a-popconfirm>
            </a-space>
          </template>
        </template>
      </a-table>
    </div>

    <a-modal v-model:open="modalOpen" :title="editingId ? '编辑菜单' : '新增菜单'" :confirm-loading="saving" @ok="save">
      <a-form layout="vertical">
        <a-form-item v-if="form.project_id" label="所属项目">
          <span style="color: var(--muted)">{{ projectName(form.project_id) }}</span>
        </a-form-item>
        <a-form-item label="类型" required>
          <a-radio-group v-model:value="form.type" :options="typeOptions" option-type="button" button-style="solid" />
        </a-form-item>
        <a-form-item label="菜单名称" required>
          <a-input v-model:value="form.name" placeholder="例如：用户管理" maxlength="64" />
        </a-form-item>
        <a-form-item v-if="fixedParentName" label="父级">
          <span style="color: var(--muted)">{{ fixedParentName }}</span>
          <span class="mono" style="margin-left: 8px; color: var(--faint); font-size: 12px">（已固定）</span>
        </a-form-item>
        <a-form-item v-else label="父级">
          <a-select v-model:value="form.parent_id" :options="parentOptions" />
        </a-form-item>
        <a-form-item v-if="form.type !== 'button'" label="图标">
          <a-select v-model:value="form.icon" :options="iconOptions" allow-clear show-search option-filter-prop="label" placeholder="选择图标" />
        </a-form-item>
        <a-form-item v-if="form.type !== 'button'" label="路由路径">
          <a-input v-model:value="form.path" placeholder="/system/users" class="font-mono" />
        </a-form-item>
        <a-form-item label="权限标识（按钮级校验用）">
          <a-input v-model:value="form.permission" placeholder="例如 system:user:add" class="font-mono" />
        </a-form-item>
        <a-form-item label="排序">
          <a-input-number v-model:value="form.sort" :min="0" style="width: 160px" />
        </a-form-item>
        <a-form-item label="状态">
          <a-switch v-model:checked="form.status" checked-children="启用" un-checked-children="禁用" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<style scoped>
.menu-icon {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--primary);
}
</style>