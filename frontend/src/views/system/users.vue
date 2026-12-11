<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import type { TableColumnsType } from 'ant-design-vue'
import { message } from 'ant-design-vue'
import { systemApi, type SysUser, type SysRole, type UserInput } from '@/api/modules/system'
import { roleColor } from '@/utils/colors'

const loading = ref(false)
const dataSource = ref<SysUser[]>([])
const roleOptions = ref<SysRole[]>([])

const columns: TableColumnsType<SysUser> = [
  { title: '用户名', dataIndex: 'username', key: 'username', width: 140 },
  { title: '姓名', dataIndex: 'real_name', key: 'real_name', width: 110 },
  { title: '邮箱', dataIndex: 'email', key: 'email', ellipsis: true },
  { title: '角色', key: 'roles', width: 180 },
  { title: '状态', key: 'status', width: 90 },
  { title: '备注', dataIndex: 'remark', key: 'remark', ellipsis: true },
  { title: '操作', key: 'action', width: 210, fixed: 'right' },
]

const modalOpen = ref(false)
const saving = ref(false)
const editingId = ref<number | null>(null)

const form = reactive({ username: '', real_name: '', email: '', manager_id: 0, password: '', status: true, remark: '' })

// 角色分配
const roleModalOpen = ref(false)
const roleSaving = ref(false)
const roleTarget = ref<SysUser | null>(null)
const roleFormIds = ref<number[]>([])

const fetchList = async () => {
  loading.value = true
  try {
    dataSource.value = await systemApi.listUsers()
  } finally {
    loading.value = false
  }
}

const fetchRoles = async () => {
  roleOptions.value = await systemApi.listRoles()
}

const openCreate = () => {
  editingId.value = null
  Object.assign(form, { username: '', real_name: '', email: '', manager_id: 0, password: '', status: true, remark: '' })
  modalOpen.value = true
}

const openEdit = (record: SysUser) => {
  editingId.value = record.id
  Object.assign(form, {
    username: record.username,
    real_name: record.real_name,
    email: record.email,
    manager_id: record.manager_id,
    password: '',
    status: record.status,
    remark: record.remark,
  })
  modalOpen.value = true
}

const save = async () => {
  if (!form.username.trim()) {
    message.warning('请填写用户名')
    return
  }
  const payload: UserInput = {
    username: form.username.trim(),
    real_name: form.real_name.trim(),
    email: form.email.trim(),
    manager_id: form.manager_id,
    password: form.password || undefined,
    status: form.status,
    remark: form.remark.trim(),
  }
  saving.value = true
  try {
    if (editingId.value) {
      await systemApi.updateUser(editingId.value, payload)
      message.success('用户已更新')
    } else {
      await systemApi.createUser(payload)
      message.success('用户已创建')
    }
    modalOpen.value = false
    fetchList()
  } finally {
    saving.value = false
  }
}

const remove = async (record: SysUser) => {
  await systemApi.deleteUser(record.id)
  message.success(`已删除「${record.username}」`)
  fetchList()
}

const openRoleModal = async (record: SysUser) => {
  roleTarget.value = record
  const res = await systemApi.getUserRoles(record.id)
  roleFormIds.value = res.role_ids
  roleModalOpen.value = true
}

const saveRoles = async () => {
  if (!roleTarget.value) return
  roleSaving.value = true
  try {
    await systemApi.setUserRoles(roleTarget.value.id, roleFormIds.value)
    message.success('角色已保存')
    roleModalOpen.value = false
    fetchList()
  } finally {
    roleSaving.value = false
  }
}

onMounted(() => {
  fetchList()
  fetchRoles()
})
</script>

<template>
  <div>
    <div class="collage-card page-head">
      <h1 class="page-title">用户<span class="accent">管理</span></h1>
      <p class="page-sub">Users — 平台用户与角色分配。</p>
    </div>

    <div class="collage-card table-card">
      <div class="table-toolbar">
        <span class="toolbar-title">用户列表<span class="mono">/ users /</span></span>
        <a-button v-permission="'system:user:add'" type="primary" @click="openCreate">+ 新增用户</a-button>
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
          <template v-if="column.key === 'roles'">
            <a-tag v-for="r in record.roles" :key="r" :color="roleColor(r)">{{ r }}</a-tag>
            <span v-if="!record.roles?.length" style="color: var(--faint); font-size: 12px">未分配</span>
          </template>
          <template v-else-if="column.key === 'status'">
            <a-tag :color="record.status ? 'green' : 'default'">
              {{ record.status ? '启用' : '禁用' }}
            </a-tag>
          </template>
          <template v-else-if="column.key === 'action'">
            <a-space>
              <a-button v-permission="'system:user:role'" type="link" size="small" @click="openRoleModal(record)">角色</a-button>
              <a-button v-permission="'system:user:edit'" type="link" size="small" @click="openEdit(record)">编辑</a-button>
              <a-popconfirm title="确定删除该用户？" @confirm="remove(record)">
                <a-button v-permission="'system:user:delete'" type="link" size="small" danger>删除</a-button>
              </a-popconfirm>
            </a-space>
          </template>
        </template>
      </a-table>
    </div>

    <a-modal v-model:open="modalOpen" :title="editingId ? '编辑用户' : '新增用户'" :confirm-loading="saving" @ok="save">
      <a-form layout="vertical">
        <a-form-item label="用户名" required>
          <a-input v-model:value="form.username" placeholder="登录用户名" maxlength="64" />
        </a-form-item>
        <a-form-item label="姓名">
          <a-input v-model:value="form.real_name" placeholder="真实姓名" />
        </a-form-item>
        <a-form-item label="邮箱">
          <a-input v-model:value="form.email" placeholder="邮箱地址" />
        </a-form-item>
        <a-form-item label="上级">
          <a-select
            v-model:value="form.manager_id"
            allow-clear
            style="width: 100%"
            placeholder="选择直接上级"
            :options="[
              { value: 0, label: '无' },
              ...dataSource.filter((u) => u.id !== editingId).map((u) => ({ value: u.id, label: `${u.real_name || u.username}（${u.username}）` })),
            ]"
          />
        </a-form-item>
        <a-form-item :label="editingId ? '密码（留空保持不变）' : '密码'">
          <a-input-password v-model:value="form.password" placeholder="登录密码" />
        </a-form-item>
        <a-form-item label="状态">
          <a-switch v-model:checked="form.status" checked-children="启用" un-checked-children="禁用" />
        </a-form-item>
        <a-form-item label="备注">
          <a-textarea v-model:value="form.remark" :rows="2" placeholder="备注（可选）" />
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:open="roleModalOpen" :title="`分配角色 — ${roleTarget?.username ?? ''}`" :confirm-loading="roleSaving" @ok="saveRoles">
      <a-select
        v-model:value="roleFormIds"
        mode="multiple"
        style="width: 100%"
        placeholder="选择角色"
        :options="roleOptions.map((r) => ({ value: r.id, label: r.name }))"
      />
    </a-modal>
  </div>
</template>