<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import type { TableColumnsType } from 'ant-design-vue'
import { message } from 'ant-design-vue'
import { systemApi, type SysProject, type ProjectInput } from '@/api/modules/system'

const loading = ref(false)
const dataSource = ref<SysProject[]>([])

const columns: TableColumnsType<SysProject> = [
  { title: '项目名称', dataIndex: 'name', key: 'name', width: 180 },
  { title: '项目编码', dataIndex: 'code', key: 'code', width: 160 },
  { title: '描述', dataIndex: 'description', key: 'description', ellipsis: true },
  { title: '状态', key: 'status', width: 90 },
  { title: '操作', key: 'action', width: 150, fixed: 'right' },
]

const modalOpen = ref(false)
const saving = ref(false)
const editingId = ref<number | null>(null)

const form = reactive({ name: '', code: '', description: '', status: true })

const fetchList = async () => {
  loading.value = true
  try {
    dataSource.value = await systemApi.listProjects()
  } finally {
    loading.value = false
  }
}

const openCreate = () => {
  editingId.value = null
  Object.assign(form, { name: '', code: '', description: '', status: true })
  modalOpen.value = true
}

const openEdit = (record: SysProject) => {
  editingId.value = record.id
  Object.assign(form, {
    name: record.name,
    code: record.code,
    description: record.description,
    status: record.status,
  })
  modalOpen.value = true
}

const save = async () => {
  if (!form.name.trim() || !form.code.trim()) {
    message.warning('请填写项目名称和编码')
    return
  }
  const payload: ProjectInput = {
    name: form.name.trim(),
    code: form.code.trim(),
    description: form.description.trim(),
    status: form.status,
  }
  saving.value = true
  try {
    if (editingId.value) {
      await systemApi.updateProject(editingId.value, payload)
      message.success('项目已更新')
    } else {
      await systemApi.createProject(payload)
      message.success('项目已创建，并自动带上了默认角色与菜单')
    }
    modalOpen.value = false
    fetchList()
  } finally {
    saving.value = false
  }
}

const remove = async (record: SysProject) => {
  await systemApi.deleteProject(record.id)
  message.success(`已删除「${record.name}」`)
  fetchList()
}

onMounted(fetchList)
</script>

<template>
  <div>
    <div class="collage-card page-head">
      <h1 class="page-title">项目<span class="accent">管理</span></h1>
      <p class="page-sub">Projects — 其他平台接入时用于区分；新建项目自动自带默认角色（超级管理员/游客）与默认菜单。</p>
    </div>

    <div class="collage-card table-card">
      <div class="table-toolbar">
        <span class="toolbar-title">项目列表<span class="mono">/ projects /</span></span>
        <a-button v-permission="'system:project:add'" type="primary" @click="openCreate">+ 新增项目</a-button>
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
          <template v-if="column.key === 'status'">
            <a-tag :color="record.status ? 'green' : 'default'">
              {{ record.status ? '启用' : '停用' }}
            </a-tag>
          </template>
          <template v-else-if="column.key === 'action'">
            <a-space>
              <a-button v-permission="'system:project:edit'" type="link" size="small" @click="openEdit(record)">编辑</a-button>
              <a-popconfirm title="删除会同时删除该项目的角色与菜单，确定？" @confirm="remove(record)">
                <a-button v-permission="'system:project:delete'" type="link" size="small" danger>删除</a-button>
              </a-popconfirm>
            </a-space>
          </template>
        </template>
      </a-table>
    </div>

    <a-modal v-model:open="modalOpen" :title="editingId ? '编辑项目' : '新增项目'" :confirm-loading="saving" @ok="save">
      <a-form layout="vertical">
        <a-form-item label="项目名称" required>
          <a-input v-model:value="form.name" placeholder="例如：运维导航中心" maxlength="64" />
        </a-form-item>
        <a-form-item label="项目编码" required>
          <a-input v-model:value="form.code" placeholder="例如：ops-navigation（唯一）" maxlength="64" class="font-mono" />
        </a-form-item>
        <a-form-item label="描述">
          <a-textarea v-model:value="form.description" :rows="2" placeholder="项目描述（可选）" />
        </a-form-item>
        <a-form-item label="状态">
          <a-switch v-model:checked="form.status" checked-children="启用" un-checked-children="停用" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>