<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import dayjs, { type Dayjs } from 'dayjs'
import { systemApi, type SysUser } from '@/api/modules/system'
import { todoApi, type TodoField, type TodoFieldInput, type TodoFieldType, type TodoInput, type TodoItem, type TodoList, type TodoStats, type TodoStatus } from '@/api/modules/todo'

const route = useRoute()
const router = useRouter()
const views = [
  { key: 'all', label: '全部待办' }, { key: 'pending', label: '待完成' },
  { key: 'done', label: '已完成' }, { key: 'overdue', label: '已延期' },
  { key: 'assignee', label: '按人分组' }, { key: 'priority', label: '按优先级分组' },
  { key: 'calendar', label: '日历' },
]
const priorities = [0, 1, 2, 3].map(value => ({ value, label: `P${value}` }))
const statuses = { pending: '待办中', done: '已完成', overdue: '已延期' }
const statusOptions = Object.entries(statuses).map(([value, label]) => ({ value, label }))
const baseColumns = [
  { key: 'title', title: '待办事项', width: 240 },
  { key: 'assignee', title: '执行人', width: 130 },
  { key: 'status', title: '状态', width: 120 },
  { key: 'priority', title: '优先级', width: 78 },
  { key: 'due_date', title: '截止日期', width: 150 },
  { key: 'overdue_days', title: '延期', width: 72 },
  { key: 'is_done', title: '完成', width: 72 },
  { key: 'content', title: '工作内容', width: 240, ellipsis: { showTitle: false } },
  { key: 'action', title: '操作', width: 120, fixed: 'right' },
] as { key: string; title: string; width: number; ellipsis?: { showTitle: boolean }; fixed?: string }[]

const fields = ref<TodoField[]>([])
const fieldColumns = computed(() => fields.value.map((f) => ({ key: `f${f.id}`, title: f.name, width: 160 })))
const allColumns = computed(() => [...baseColumns, ...fieldColumns.value])
const visible = ref<string[]>(baseColumns.map((c) => c.key))
const visibleColumns = computed(() => allColumns.value.filter((column) => visible.value.includes(column.key)))
const compact = ref(false)
const users = ref<SysUser[]>([])
const people = computed(() => users.value.map(user => ({ value: user.username, label: user.real_name || user.username })))
const userOptions = computed(() => users.value.map(user => ({ value: user.id, label: user.real_name || user.username })))
const list = ref<TodoList>({ items: [], total: 0, page: 1, page_size: 20 })
const stats = ref<TodoStats>()
const loading = ref(true)
const busy = reactive(new Set<number>())
const query = (key: string) => typeof route.query[key] === 'string' ? String(route.query[key]) : ''
const view = computed(() => query('view') || 'all')
const groupBy = computed(() => query('group_by') || '')
const month = computed(() => /^\d{4}-(0[1-9]|1[0-2])$/.test(query('month')) ? dayjs(`${query('month')}-01`) : dayjs().startOf('month'))
const search = ref('')
const dates = computed<[string, string] | undefined>(() => query('due_from') && query('due_to') ? [query('due_from'), query('due_to')] : undefined)

function setQuery(values: Record<string, string | number | undefined>) {
  return router.replace({ query: { ...route.query, page: undefined, ...values } })
}

function selectView(key: string) {
  const grouped = key === 'assignee' || key === 'priority'
  return setQuery({
    view: key,
    status: key in statuses ? key : undefined,
    group_by: grouped ? key : undefined,
  })
}

let requestID = 0
const loadFailed = ref(false)
async function load() {
  const id = ++requestID
  loading.value = true
  loadFailed.value = false
  const params: Record<string, string | number> = { page: query('page') || 1, page_size: query('page_size') || 20 }
  for (const key of ['status', 'assignee', 'priority', 'due_from', 'due_to', 'keyword', 'sort']) {
    if (query(key)) params[key] = query(key)
  }
  if (view.value === 'calendar') {
    const start = month.value.startOf('month').format('YYYY-MM-DD')
    const end = month.value.endOf('month').format('YYYY-MM-DD')
    params.due_from = query('due_from') > start ? query('due_from') : start
    params.due_to = query('due_to') && query('due_to') < end ? query('due_to') : end
  } else if (groupBy.value) {
    params.group_by = groupBy.value
  }
  try {
    const data = view.value === 'calendar' && String(params.due_from) > String(params.due_to)
      ? { items: [], total: 0, page: 1, page_size: Number(params.page_size) }
      : await todoApi.list(params)
    if (id !== requestID) return
    list.value = data
    const lastPage = Math.max(1, Math.ceil(data.total / data.page_size))
    if (data.page > lastPage) await setQuery({ page: lastPage })
  } catch {
    if (id === requestID) loadFailed.value = true
  } finally {
    if (id === requestID) loading.value = false
  }
}

async function loadStats() {
  try { stats.value = await todoApi.stats() }
  catch { stats.value = undefined }
}
watch(() => route.query, () => { search.value = query('keyword'); void load() }, { immediate: true })
void loadStats()
void systemApi.listUsers().then(data => { users.value = data }).catch(() => {})
void loadFields()

// ---------- 字段管理 ----------
const fieldsModalOpen = ref(false)
const fieldSaving = ref(false)
const fieldFormOpen = ref(false)
const editingFieldId = ref<number | null>(null)
const fieldForm = reactive<TodoFieldInput>({ name: '', type: 'text', options: '' })

const FIELD_TYPE_OPTIONS = [
  { value: 'text', label: '文本' },
  { value: 'url', label: '链接' },
  { value: 'image', label: '图片' },
  { value: 'select', label: '下拉选择' },
]
const fieldTypeLabel = (t: TodoFieldType) => FIELD_TYPE_OPTIONS.find((o) => o.value === t)?.label ?? t
const fieldByKey = (key: string) => fields.value.find((f) => `f${f.id}` === key)

async function loadFields() {
  try { fields.value = await todoApi.listFields() } catch { fields.value = [] }
}

function openFieldCreate() {
  editingFieldId.value = null
  Object.assign(fieldForm, { name: '', type: 'text' as TodoFieldType, options: '' })
  fieldFormOpen.value = true
}

function openFieldEdit(f: TodoField) {
  editingFieldId.value = f.id
  Object.assign(fieldForm, { name: f.name, type: f.type, options: f.options })
  fieldFormOpen.value = true
}

async function saveField() {
  if (!fieldForm.name.trim()) { message.warning('请填写字段名称'); return }
  fieldSaving.value = true
  try {
    const payload: TodoFieldInput = { name: fieldForm.name.trim(), type: fieldForm.type, options: (fieldForm.options || '').trim() }
    if (editingFieldId.value) {
      await todoApi.updateField(editingFieldId.value, payload)
    } else {
      const saved = await todoApi.createField(payload)
      visible.value.push(`f${saved.id}`)
    }
    fieldFormOpen.value = false
    await loadFields()
  } finally { fieldSaving.value = false }
}

async function removeField(f: TodoField) {
  await todoApi.deleteField(f.id)
  visible.value = visible.value.filter((k) => k !== `f${f.id}`)
  await loadFields()
}

function groupLabel(key: string) {
  if (groupBy.value === 'status') return statuses[key as TodoStatus] || key
  if (groupBy.value === 'priority') return `P${key}`
  return people.value.find(person => person.value === key)?.label || key || '未分配'
}

const groups = computed(() => {
  // 不分组：渲染成一张完整表格。
  if (!groupBy.value) return [{ key: 'all', items: list.value.items, count: list.value.total }]
  const rows = new Map<string, TodoItem[]>()
  for (const item of list.value.items) {
    const key = groupBy.value === 'assignee' ? item.assignee : groupBy.value === 'priority' ? String(item.priority) : item.status
    const items = rows.get(key) ?? []
    items.push(item)
    rows.set(key, items)
  }
  return Array.from(rows, ([key, items]) => ({ key, items, count: list.value.groups?.find(group => group.assignee === key)?.count ?? items.length }))
})
const calendarDays = computed(() => {
  const start = month.value.startOf('month')
  const offset = (start.day() + 6) % 7
  return Array.from({ length: Math.ceil((offset + start.daysInMonth()) / 7) * 7 }, (_, i) => start.add(i - offset, 'day'))
})
const calendarItems = computed(() => {
  const days = new Map<string, TodoItem[]>()
  for (const item of list.value.items) {
    if (!item.due_date) continue
    const items = days.get(item.due_date) ?? []
    items.push(item)
    days.set(item.due_date, items)
  }
  return days
})
const changeMonth = (delta: number) => setQuery({ month: month.value.add(delta, 'month').format('YYYY-MM') })
const setDates = (range: [string, string] | null) => setQuery({ due_from: range?.[0], due_to: range?.[1] })
const onViewClick = ({ key }: { key: string | number }) => selectView(String(key))
type CompletionChange = { target: { checked?: boolean } }

const modalOpen = ref(false)
const saving = ref(false)
const editing = ref<TodoItem>()
const emptyForm: TodoInput = { title: '', content: '', user_id: null, priority: 2, due_date: null }
const form = reactive<TodoInput>({ ...emptyForm })
const extraValues = ref<Record<string, string>>({})

function open(item?: TodoItem) {
  editing.value = item
  Object.assign(form, item
    ? { title: item.title, content: item.content, user_id: item.user_id, priority: item.priority,
        due_date: item.due_date || null }
    : emptyForm)
  extraValues.value = { ...(item?.extra || {}) }
  modalOpen.value = true
}

async function save() {
  if (!form.title.trim()) { message.warning('请输入待办事项'); return }
  saving.value = true
  try {
    const payload: TodoInput = { ...form, extra: { ...extraValues.value } }
    if (editing.value) await todoApi.update(editing.value.id, payload)
    else await todoApi.create(payload)
    message.success('已保存')
    modalOpen.value = false
    await Promise.all([load(), loadStats()])
  } finally { saving.value = false }
}

async function toggle(item: TodoItem, done: boolean) {
  const previous = { ...item }
  busy.add(item.id)
  item.is_done = done
  item.status = done ? 'done' : (item.overdue_days ?? 0) > 0 ? 'overdue' : 'pending'
  try {
    Object.assign(item, await todoApi.done(item.id, done))
  } catch {
    Object.assign(item, previous)
    return
  } finally { busy.delete(item.id) }
  await Promise.all([load(), loadStats()])
}

async function editDate(item: TodoItem, date: string | null) {
  busy.add(item.id)
  try { await todoApi.update(item.id, { ...item, due_date: date }) }
  finally { busy.delete(item.id) }
  await Promise.all([load(), loadStats()])
}

async function remove(item: TodoItem) {
  await todoApi.remove(item.id)
  modalOpen.value = false
  message.success('已删除')
  await Promise.all([load(), loadStats()])
}

const statusText = (item: TodoItem) => item.status === 'overdue' ? `已延期 ${item.overdue_days} 天` : statuses[item.status]
const dateTitle = (date: Dayjs) => date.format('D')
</script>

<template>
  <section class="todo-page">
    <div class="collage-card page-head"><h1 class="page-title">待办跟进</h1></div>
    <div v-if="stats" class="todo-metrics">
      <div v-for="metric in [{ label: '总数', value: stats.total }, { label: '待完成', value: stats.pending + stats.overdue }, { label: '已完成', value: stats.done }, { label: '已延期', value: stats.overdue }, { label: '完成率', value: `${stats.done_rate.toFixed(1)}%` }]" :key="metric.label" class="collage-card todo-metric">
        <span>{{ metric.label }}</span><strong>{{ metric.value }}</strong>
      </div>
    </div>
    <div class="todo-layout">
      <aside class="collage-card todo-navigation">
        <a-menu mode="inline" :selected-keys="[view]" :items="views" @click="onViewClick" />
        <div v-if="stats" class="todo-distribution">
          <strong>按人分布</strong>
          <div v-for="person in stats.by_assignee" :key="person.assignee">
            <small>{{ people.find(option => option.value === person.assignee)?.label || person.assignee || '未分配' }} · {{ person.count }}</small>
            <a-progress :percent="person.count * 100 / Math.max(stats.total, 1)" :show-info="false" size="small" />
          </div>
        </div>
      </aside>
      <div class="collage-card table-card todo-main">
        <div class="todo-toolbar">
          <a-button type="primary" @click="open()">添加记录</a-button>
          <a-button @click="fieldsModalOpen = true">字段管理</a-button>
          <a-select v-if="view !== 'calendar'" :value="groupBy" aria-label="分组" style="min-width: 132px" :options="[{value:'',label:'不分组'},{value:'status',label:'按状态分组'},{value:'assignee',label:'按人分组'},{value:'priority',label:'按优先级分组'}]" @change="(value: string) => setQuery({ group_by: value || undefined })" />
          <a-select :value="query('sort') || 'due_date'" aria-label="排序" style="min-width: 224px" :options="[{value:'due_date',label:'未完成优先 · 截止日期升序'},{value:'created_at',label:'创建时间降序'},{value:'priority',label:'优先级升序'}]" @change="(value: string) => setQuery({ sort: value })" />
          <a-button @click="compact = !compact">{{ compact ? '舒展行高' : '紧凑行高' }}</a-button>
        </div>
        <a-form layout="inline" class="todo-toolbar">
          <a-select :value="query('assignee') || undefined" placeholder="执行人" allow-clear show-search option-filter-prop="label" style="min-width: 132px" :options="people" @change="(value: string | undefined) => setQuery({ assignee: value })" />
          <a-select :value="query('status') || undefined" placeholder="状态" allow-clear style="min-width: 116px" :options="statusOptions" @change="(value: string | undefined) => setQuery({ status: value })" />
          <a-select :value="query('priority') ? Number(query('priority')) : undefined" placeholder="优先级" allow-clear style="min-width: 108px" :options="priorities" @change="(value: number | undefined) => setQuery({ priority: value })" />
          <a-range-picker :value="dates" value-format="YYYY-MM-DD" style="width: 256px" @change="setDates" />
          <a-input-search v-model:value="search" placeholder="搜索待办" allow-clear @search="(value: string) => setQuery({ keyword: value.trim() || undefined })" />
        </a-form>
        <div v-if="view === 'calendar'" class="todo-toolbar">
          <a-button aria-label="上个月" @click="changeMonth(-1)">‹</a-button><strong>{{ month.format('YYYY 年 M 月') }}</strong><a-button aria-label="下个月" @click="changeMonth(1)">›</a-button>
        </div>
        <a-skeleton v-if="loading" active :paragraph="{ rows: 6 }" />
        <a-result v-else-if="loadFailed" status="error" title="待办加载失败"><template #extra><a-button @click="load">重试</a-button></template></a-result>
        <a-empty v-else-if="!list.total" description="暂无待办"><a-button type="primary" @click="open()">新建待办</a-button></a-empty>
        <div v-else-if="view === 'calendar'" class="todo-calendar">
          <strong v-for="day in '一二三四五六日'" :key="day">周{{ day }}</strong>
          <div v-for="date in calendarDays" :key="date.format('YYYY-MM-DD')" class="todo-day">
            <span>{{ dateTitle(date) }}</span>
            <a-button v-for="item in calendarItems.get(date.format('YYYY-MM-DD')) || []" :key="item.id" type="link" size="small" @click="open(item)">{{ item.title }}</a-button>
          </div>
        </div>
        <template v-else>
          <a-space v-if="groupBy" wrap aria-label="分组总计">
            <a-tag v-for="group in list.groups" :key="group.assignee">{{ groupLabel(group.assignee) }} · {{ group.count }}</a-tag>
          </a-space>
          <section v-for="group in groups" :key="group.key" class="todo-group">
            <h3 v-if="groupBy">{{ groupLabel(group.key) }} · {{ group.count }}</h3>
            <a-table :columns="visibleColumns" :data-source="group.items" row-key="id" :size="compact ? 'small' : 'middle'" :pagination="false" :scroll="{ x: visibleColumns.reduce((width, column) => width + column.width, 0) }">
              <template #bodyCell="{ column, record }">
                <a-button v-if="column.key === 'title'" type="link" class="todo-ellipsis" :title="record.title" @click="open(record)">{{ record.title }}</a-button>
                <a-space v-else-if="column.key === 'assignee' && record.assignee_name"><a-avatar size="small">{{ record.assignee_name[0] }}</a-avatar>{{ record.assignee_name }}</a-space>
                <span v-else-if="column.key === 'assignee'">—</span>
                <a-tag v-else-if="column.key === 'status'" :color="record.status === 'overdue' ? 'red' : record.status === 'done' ? 'green' : undefined">{{ statusText(record) }}</a-tag>
                <a-date-picker v-else-if="column.key === 'due_date'" :value="record.due_date || undefined" placeholder="—" value-format="YYYY-MM-DD" :disabled="busy.has(record.id)" @change="(value: string | null) => editDate(record, value)" />
                <span v-else-if="column.key === 'overdue_days'">{{ record.overdue_days != null && record.overdue_days > 0 ? record.overdue_days : '—' }}</span>
                <a-checkbox v-else-if="column.key === 'is_done'" :checked="record.is_done" :disabled="busy.has(record.id)" :aria-label="`完成 ${record.title}`" @change="(event: CompletionChange) => toggle(record, event.target.checked === true)" />
                <span v-else-if="column.key === 'priority'">P{{ record.priority }}</span>
                <a-tooltip v-else-if="column.key === 'content'" :title="record.content"><span class="todo-ellipsis">{{ record.content || '—' }}</span></a-tooltip>
                <template v-else-if="column.key.startsWith('f') && fieldByKey(column.key)">
                  <span v-if="fieldByKey(column.key)!.type === 'url' && record.extra?.[fieldByKey(column.key)!.id]">
                    <a :href="record.extra[fieldByKey(column.key)!.id]" target="_blank" rel="noopener">打开链接</a>
                  </span>
                  <a-image
                    v-else-if="fieldByKey(column.key)!.type === 'image' && record.extra?.[fieldByKey(column.key)!.id]"
                    :src="record.extra[fieldByKey(column.key)!.id]"
                    :width="40"
                    :height="40"
                    style="object-fit: cover; border-radius: 6px"
                  />
                  <span v-else>{{ record.extra?.[fieldByKey(column.key)!.id] || '—' }}</span>
                </template>
                <a-space v-else-if="column.key === 'action'">
                  <a-button type="link" size="small" @click="open(record)">编辑</a-button>
                  <a-popconfirm title="确定删除这条待办？" @confirm="remove(record)">
                    <a-button type="link" size="small" danger>删除</a-button>
                  </a-popconfirm>
                </a-space>
              </template>
            </a-table>
          </section>
        </template>
        <a-pagination v-if="list.total" class="todo-pagination" :current="list.page" :page-size="list.page_size" :total="list.total" show-size-changer :show-total="(total: number) => `共 ${total} 条`" @change="(page: number, size: number) => setQuery({ page: size === list.page_size ? page : 1, page_size: size })" />
      </div>
    </div>
    <a-modal v-model:open="modalOpen" :title="editing ? '编辑待办' : '添加记录'" :confirm-loading="saving" :width="560" @ok="save">
      <div class="todo-modal-body">
        <a-form layout="vertical" :model="form">
          <a-form-item label="待办事项" name="title" :rules="[{ required: true, whitespace: true, message: '请输入待办事项' }]"><a-input v-model:value="form.title" maxlength="200" placeholder="输入待办事项" /></a-form-item>
          <a-form-item label="执行人"><a-select v-model:value="form.user_id" allow-clear show-search option-filter-prop="label" :options="userOptions" placeholder="选择执行人" /></a-form-item>
          <a-form-item label="优先级"><a-radio-group v-model:value="form.priority" :options="priorities" /></a-form-item>
          <a-form-item label="截止日期"><a-date-picker v-model:value="form.due_date" value-format="YYYY-MM-DD" placeholder="选择截止日期" /></a-form-item>
          <a-form-item v-if="editing" label="延期天数">
            <span>{{ editing.overdue_days != null && editing.overdue_days > 0 ? `已延期 ${editing.overdue_days} 天` : '未延期' }}</span>
            <div class="empty-hint">由截止日期自动计算，如需调整请修改上方截止日期。</div>
          </a-form-item>
          <a-form-item label="工作内容"><a-textarea v-model:value="form.content" :rows="5" placeholder="补充工作内容" /></a-form-item>
          <a-form-item v-for="f in fields" :key="f.id" :label="`${f.name}（${fieldTypeLabel(f.type)}）`">
            <a-select
              v-if="f.type === 'select'"
              v-model:value="extraValues[String(f.id)]"
              allow-clear
              :options="(f.options || '').split(',').map((o) => o.trim()).filter(Boolean).map((o) => ({ value: o, label: o }))"
              placeholder="请选择"
            />
            <a-input
              v-else
              v-model:value="extraValues[String(f.id)]"
              :placeholder="f.type === 'url' ? '粘贴链接地址' : f.type === 'image' ? '粘贴图片 URL' : '请输入'"
            />
            <a-image
              v-if="f.type === 'image' && extraValues[String(f.id)]"
              :src="extraValues[String(f.id)]"
              :width="96"
              :height="96"
              style="display: block; margin-top: 8px"
            />
          </a-form-item>
        </a-form>
      </div>
    </a-modal>

    <a-modal v-model:open="fieldsModalOpen" title="字段管理" :footer="null" width="640px">
      <div class="fields-panel">
        <h4 class="fields-title">显示字段</h4>
        <a-checkbox-group
          v-model:value="visible"
          :options="allColumns.map((column) => ({ value: column.key, label: column.title, disabled: column.key === 'title' || column.key === 'action' }))"
        />

        <a-divider style="margin: 16px 0" />

        <div class="fields-head">
          <h4 class="fields-title">自定义字段</h4>
          <a-button size="small" type="primary" @click="openFieldCreate">+ 新增字段</a-button>
        </div>
        <a-empty v-if="!fields.length" description="还没有自定义字段" :image="false" />
        <div v-for="f in fields" :key="f.id" class="field-row">
          <span class="field-name">{{ f.name }}</span>
          <a-tag>{{ fieldTypeLabel(f.type) }}</a-tag>
          <span v-if="f.type === 'select'" class="field-options">选项：{{ f.options }}</span>
          <span class="field-spacer" />
          <a-button type="link" size="small" @click="openFieldEdit(f)">编辑</a-button>
          <a-popconfirm title="删除该字段？已有数据的值不会删除。" @confirm="removeField(f)">
            <a-button type="link" size="small" danger>删除</a-button>
          </a-popconfirm>
        </div>
      </div>
    </a-modal>

    <a-modal v-model:open="fieldFormOpen" :title="editingFieldId ? '编辑字段' : '新增字段'" :confirm-loading="fieldSaving" width="480px" @ok="saveField">
      <a-form layout="vertical">
        <a-form-item label="字段名称" required>
          <a-input v-model:value="fieldForm.name" maxlength="32" placeholder="例如：相关链接" />
        </a-form-item>
        <a-form-item label="字段类型" required>
          <a-select v-model:value="fieldForm.type" :options="FIELD_TYPE_OPTIONS" style="width: 100%" />
        </a-form-item>
        <a-form-item v-if="fieldForm.type === 'select'" label="选项（逗号分隔）" required>
          <a-input v-model:value="fieldForm.options" placeholder="例如：进行中, 已完成, 已阻塞" />
        </a-form-item>
      </a-form>
    </a-modal>
  </section>
</template>

<style scoped>
.todo-layout { display: grid; grid-template-columns: 172px minmax(0, 1fr); gap: 16px; align-items: start; }
.todo-metrics { display: grid; grid-template-columns: repeat(auto-fit, minmax(124px, 1fr)); gap: 12px; margin-bottom: 16px; }
.todo-metric { padding: 14px 18px; display: grid; gap: 6px; color: var(--muted); }
.todo-metric strong { font-size: 24px; color: var(--ink); }
.todo-navigation { overflow: hidden; }
.todo-distribution { padding: 14px; overflow-wrap: anywhere; }
.todo-main { min-width: 0; }
.todo-toolbar { display: flex; flex-wrap: wrap; align-items: center; gap: 14px; margin-bottom: 16px; }
.todo-toolbar :deep(.ant-input-search) { width: min(100%, 220px); }
.todo-group { margin-top: 16px; }
.todo-group h3 { color: var(--primary-dark); font-size: 14px; }
.todo-ellipsis { display: block; max-width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.todo-pagination { margin-top: 16px; text-align: right; }
.todo-calendar { display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); gap: 4px; }
.todo-day { min-height: 74px; padding: 4px; border: 1px solid var(--line); }
.todo-day :deep(.ant-btn) { display: block; max-width: 100%; overflow: hidden; text-overflow: ellipsis; }
.todo-modal-body { max-height: min(65vh, 520px); overflow-y: auto; padding-right: 6px; }
.fields-panel { max-height: 65vh; overflow-y: auto; }
.fields-title { margin: 0 0 10px; font-size: 14px; }
.fields-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 10px; }
.field-row { display: flex; align-items: center; gap: 10px; padding: 8px 4px; border-bottom: 1px solid rgba(45, 45, 45, 0.08); }
.field-name { font-weight: 600; }
.field-options { color: var(--muted); font-size: 12px; }
.field-spacer { flex: 1; }
@media (max-width: 960px) { .todo-layout { grid-template-columns: minmax(0, 1fr); } }
</style>
