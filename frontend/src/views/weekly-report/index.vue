<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import type { FormInstance, TableColumnsType, TablePaginationConfig } from 'ant-design-vue'
import { message, Modal } from 'ant-design-vue'
import dayjs from 'dayjs'
import {
  weeklyReportApi,
  type ReportInput,
  type Section,
  type WeeklyReport,
  type WeeklyStats,
} from '@/api/modules/weeklyReport'
import { aiApi } from '@/api/modules/ai'
import { useAuthStore } from '@/stores/modules/auth'
import TodayView from '@/views/weekly-report/today.vue'

const authStore = useAuthStore()

const DEFAULT_SECTIONS: Section[] = [
  { key: 'done', title: '本周工作', items: [] },
  { key: 'plan', title: '下周计划', items: [] },
  { key: 'risk', title: '风险与问题', items: [] },
  { key: 'help', title: '需要协助', items: [] },
]

const statusMap: Record<string, { text: string; color: string }> = {
  draft: { text: '草稿', color: 'orange' },
  submitted: { text: '已提交', color: 'green' },
}

const statusTabs = [
  { key: 'all', label: '全部' },
  { key: 'draft', label: '草稿' },
  { key: 'submitted', label: '已提交' },
]

const activeTab = ref('today')
const statusTabKey = computed(() => (filters.status === '' ? 'all' : filters.status))

function defaultWeekRange(): [string, string] {
  const d = dayjs()
  const offset = (d.day() + 6) % 7
  const monday = d.subtract(offset, 'day')
  return [monday.format('YYYY-MM-DD'), monday.add(6, 'day').format('YYYY-MM-DD')]
}

// ---------- 统计 / 概览 ----------
const statsLoading = ref(false)
const stats = ref<WeeklyStats | null>(null)

const dailyMax = computed(() => Math.max(1, ...(stats.value?.daily.map((d) => Number(d.count)) ?? [0])))
const weeklyMax = computed(() => Math.max(1, ...(stats.value?.weekly.map((w) => Number(w.count)) ?? [0])))
const donutStyle = computed(() => {
  const s = stats.value
  if (!s) return {}
  const total = s.draft + s.submitted || 1
  const p = Math.round((s.submitted / total) * 100)
  return { background: `conic-gradient(#4a9d9a 0% ${p}%, #e8b86d ${p}% 100%)` }
})

const fetchStats = async () => {
  statsLoading.value = true
  try {
    stats.value = await weeklyReportApi.stats()
  } finally {
    statsLoading.value = false
  }
}

const generating = ref(false)
const generateWeekRange = ref<[string, string]>(defaultWeekRange())
const doGenerate = async (force: boolean) => {
  await weeklyReportApi.generate(generateWeekRange.value[0], force)
}

const generateNow = async () => {
  if (!generateWeekRange.value?.[0]) {
    message.warning('请选择要生成的周范围')
    return
  }
  generating.value = true
  try {
    await doGenerate(false)
    message.success('已生成/刷新本周周报草稿')
    fetchStats()
    fetchList()
  } catch (e) {
    const msg = (e as { response?: { data?: { message?: string } } })?.response?.data?.message || ''
    if (msg.includes('已提交')) {
      Modal.confirm({
        title: '本周周报已提交',
        content: msg + '。强制重新生成会先撤回周报，再用最新日报覆盖「本周工作」内容，确认继续？',
        okText: '强制重新生成',
        cancelText: '取消',
        onOk: async () => {
          await doGenerate(true)
          message.success('已用最新日报重新生成本周周报')
          fetchStats()
          fetchList()
        },
      })
    }
  } finally {
    generating.value = false
  }
}

// ---------- 列表 ----------
const loading = ref(false)
const dataSource = ref<WeeklyReport[]>([])
const authors = ref<string[]>([])

const filters = reactive<{
  author: string
  status: string
  weekRange: [string, string] | null
  keyword: string
}>({ author: '', status: '', weekRange: defaultWeekRange(), keyword: '' })

const pagination = reactive({
  current: 1,
  pageSize: 20,
  total: 0,
  showSizeChanger: true,
  showTotal: (total: number) => `共 ${total} 条`,
})

const columns: TableColumnsType<WeeklyReport> = [
  { title: '周期', key: 'week', width: 200 },
  { title: '标题', dataIndex: 'title', key: 'title', ellipsis: true },
  { title: '作者', dataIndex: 'author', key: 'author', width: 120 },
  { title: '状态', key: 'status', width: 100 },
  { title: '更新时间', dataIndex: 'updated_at', key: 'updated_at', width: 180 },
  { title: '操作', key: 'action', width: 250, fixed: 'right' },
]

const fetchList = async () => {
  loading.value = true
  try {
    const res = await weeklyReportApi.list({
      page: pagination.current,
      page_size: pagination.pageSize,
      author: filters.author || undefined,
      status: filters.status || undefined,
      week_start_from: filters.weekRange?.[0] || undefined,
      week_start_to: filters.weekRange?.[1] || undefined,
      keyword: filters.keyword || undefined,
    })
    dataSource.value = res.list
    pagination.total = res.total
  } finally {
    loading.value = false
  }
}

const handleTableChange = (pag: TablePaginationConfig) => {
  pagination.current = pag.current ?? 1
  pagination.pageSize = pag.pageSize ?? pagination.pageSize
  fetchList()
}

const handleSearch = () => {
  pagination.current = 1
  fetchList()
}

const handleReset = () => {
  filters.author = ''
  filters.status = ''
  filters.weekRange = defaultWeekRange()
  filters.keyword = ''
  pagination.current = 1
  fetchList()
}

const onStatusTabChange = (key: string | number) => {
  filters.status = key === 'all' ? '' : String(key)
  pagination.current = 1
  fetchList()
}

const fetchAuthors = async () => {
  authors.value = await weeklyReportApi.authors()
}

// ---------- 编辑弹窗 ----------
interface EditForm {
  author: string
  week_start: string
  title: string
  summary: string
  content: Section[]
}

const formRef = ref<FormInstance>()
const modalOpen = ref(false)
const saving = ref(false)
const editingId = ref<number | null>(null)
const activeSection = ref('done')

const form = reactive<EditForm>({
  author: '',
  week_start: dayjs().format('YYYY-MM-DD'),
  title: '',
  summary: '',
  content: cloneSections(DEFAULT_SECTIONS),
})

const formRules = {
  author: [{ required: true, message: '请填写作者', trigger: 'blur' }],
  week_start: [{ required: true, message: '请选择周内日期', trigger: 'change' }],
}

// ---------- AI 总结助手 ----------
const aiText = ref('')
const aiTargetIndex = ref(0)
const aiItems = ref<string[]>([])
const aiChecked = ref<string[]>([])
const aiLoading = ref(false)

const sectionOptions = computed(() =>
  form.content.map((s, i) => ({ value: i, label: s.title })),
)
const aiItemOptions = computed(() =>
  aiItems.value.map((it) => ({ label: it, value: it })),
)

const runAI = async () => {
  if (!aiText.value.trim()) {
    message.warning('请先输入需要总结的内容')
    return
  }
  aiLoading.value = true
  try {
    const res = await aiApi.summarize(aiText.value.trim())
    aiItems.value = res.items
    aiChecked.value = [...res.items]
  } finally {
    aiLoading.value = false
  }
}

const insertAIItems = () => {
  const target = form.content[aiTargetIndex.value]
  if (!target) return
  const selected = aiItems.value.filter((it) => aiChecked.value.includes(it))
  let inserted = 0
  for (const it of selected) {
    if (!target.items.some(item => item.text === it)) {
      target.items.push({ date: dayjs().format('YYYY-MM-DD'), text: it })
      inserted++
    }
  }
  message.success(`已插入 ${inserted} 条到「${target.title}」`)
  activeSection.value = target.key
  aiItems.value = []
  aiChecked.value = []
  aiText.value = ''
}

function cloneSections(src: Section[]): Section[] {
  return JSON.parse(JSON.stringify(src)) as Section[]
}

const resetAIAssistant = () => {
  aiText.value = ''
  aiTargetIndex.value = 0
  aiItems.value = []
  aiChecked.value = []
}

const weekRange = computed(() => {
  const v = form.week_start
  if (!v) return ''
  const d = dayjs(v)
  if (!d.isValid()) return ''
  const offset = (d.day() + 6) % 7
  const monday = d.subtract(offset, 'day')
  const sunday = monday.add(6, 'day')
  return `本周期：${monday.format('YYYY-MM-DD')} ~ ${sunday.format('YYYY-MM-DD')}`
})

const modalTitle = computed(() => (editingId.value ? '编辑周报' : '写周报'))

const openCreate = () => {
  editingId.value = null
  activeSection.value = 'done'
  Object.assign(form, {
    author: authStore.user?.username || '',
    week_start: dayjs().format('YYYY-MM-DD'),
    title: '',
    summary: '',
    content: cloneSections(DEFAULT_SECTIONS),
  })
  resetAIAssistant()
  modalOpen.value = true
  formRef.value?.clearValidate()
}

const openEdit = (record: WeeklyReport) => {
  editingId.value = record.id
  activeSection.value = 'done'
  Object.assign(form, {
    author: record.author,
    week_start: record.week_start,
    title: record.title,
    summary: record.summary,
    content: cloneSections(record.content?.length ? record.content : DEFAULT_SECTIONS),
  })
  resetAIAssistant()
  modalOpen.value = true
  formRef.value?.clearValidate()
}

const addItem = (sec: Section) => {
  sec.items.push({ date: dayjs().format('YYYY-MM-DD'), text: '' })
}

const removeItem = (sec: Section, idx: number) => {
  sec.items.splice(idx, 1)
}

const save = async () => {
  try {
    await formRef.value?.validate()
  } catch {
    return
  }

  const payload: ReportInput = {
    author: form.author.trim(),
    week_start: form.week_start,
    title: form.title.trim(),
    summary: form.summary.trim(),
    content: form.content,
  }

  saving.value = true
  try {
    if (editingId.value) {
      await weeklyReportApi.update(editingId.value, payload)
      message.success('周报已更新')
    } else {
      await weeklyReportApi.create(payload)
      message.success('周报已创建')
    }
    modalOpen.value = false
    fetchList()
    fetchAuthors()
    fetchStats()
  } finally {
    saving.value = false
  }
}

// ---------- 提交 / 删除 ----------
const handleSubmit = async (record: WeeklyReport) => {
  await weeklyReportApi.submit(record.id)
  message.success('周报已提交')
  fetchList()
  fetchStats()
}

const handleDelete = async (record: WeeklyReport) => {
  await weeklyReportApi.remove(record.id)
  message.success('周报已删除')
  fetchList()
  fetchAuthors()
  fetchStats()
}

const handleWithdraw = async (record: WeeklyReport) => {
  await weeklyReportApi.withdraw(record.id)
  message.success('周报已撤回为草稿，可继续编辑')
  fetchList()
  fetchStats()
}

// ---------- 详情抽屉 ----------
const detailOpen = ref(false)
const detail = ref<WeeklyReport | null>(null)
const detailSection = ref('done')

const openDetail = (record: WeeklyReport) => {
  detail.value = record
  detailSection.value = record.content?.[0]?.key ?? 'done'
  detailOpen.value = true
}

onMounted(() => {
  fetchStats()
  fetchList()
  fetchAuthors()
})
</script>

<template>
  <div class="weekly-report-page">
    <div class="collage-card page-head">
      <h1 class="page-title">周报<span class="accent">管理</span></h1>
      <p class="page-sub">Weekly Report — 概览、报表与列表管理。</p>
      <p class="mcp-hint">
        已接入 MCP：直接对 Agent 说「把今天这段对话记成日报」，它会调用 <code>record_daily_work</code> 写入平台，在「今日」页就能看到。
      </p>
    </div>

    <a-tabs v-model:active-key="activeTab">
      <!-- 概览 / 报表 -->
      <a-tab-pane key="today" tab="今日">
        <TodayView />
      </a-tab-pane>

      <a-tab-pane key="list" tab="周报列表">
      <div class="collage-card filter-card">
          <a-form layout="inline" @submit.prevent="handleSearch">
            <a-form-item label="起止时间">
              <a-range-picker v-model:value="filters.weekRange" value-format="YYYY-MM-DD" :allow-clear="true" style="width: 260px" />
            </a-form-item>
            <a-form-item label="作者">
              <a-select
                v-model:value="filters.author"
                allow-clear
                show-search
                style="width: 160px"
                placeholder="全部作者"
                :options="authors.map((a) => ({ value: a, label: a }))"
              />
            </a-form-item>
            <a-form-item label="关键词">
              <a-input v-model:value="filters.keyword" allow-clear placeholder="标题 / 摘要 / 作者" style="width: 200px" @press-enter="handleSearch" />
            </a-form-item>
            <a-form-item>
              <a-space>
                <a-button type="primary" @click="handleSearch">查询</a-button>
                <a-button @click="handleReset">重置</a-button>
              </a-space>
            </a-form-item>
          </a-form>
        </div>

        <div class="collage-card table-card">
          <div class="table-toolbar">
            <span class="toolbar-title">周报列表<span class="mono">/ clippings /</span></span>
            <a-space>
              <a-range-picker v-model:value="generateWeekRange" value-format="YYYY-MM-DD" :placeholder="['周起始', '周结束']" style="width: 240px" />
              <a-button v-permission="'weeklyreport:generate'" :loading="generating" @click="generateNow">生成这周草稿</a-button>
              <a-button v-permission="'weekly-report:add'" type="primary" @click="openCreate">+ 写周报</a-button>
            </a-space>
          </div>

          <a-tabs :active-key="statusTabKey" size="small" @change="onStatusTabChange">
            <a-tab-pane v-for="tab in statusTabs" :key="tab.key" :tab="tab.label" />
          </a-tabs>

          <a-table
            :columns="columns"
            :data-source="dataSource"
            :loading="loading"
            :pagination="pagination"
            row-key="id"
            size="middle"
            :scroll="{ x: 1080 }"
            @change="handleTableChange"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'week'">
                <span class="week-chip">{{ record.week_start }} → {{ record.week_end }}</span>
              </template>
              <template v-else-if="column.key === 'status'">
                <a-tag :color="statusMap[record.status].color">{{ statusMap[record.status].text }}</a-tag>
              </template>
              <template v-else-if="column.key === 'action'">
                <a-space>
                  <a-button type="link" size="small" @click="openDetail(record)">查看</a-button>
                  <a-button v-permission="'weekly-report:edit'" type="link" size="small" :disabled="record.status !== 'draft'" @click="openEdit(record)">编辑</a-button>
                  <a-popconfirm v-if="record.status === 'draft'" title="确认提交？提交后需撤回才能继续编辑。" @confirm="handleSubmit(record)">
                    <a-button v-permission="'weekly-report:submit'" type="link" size="small">提交</a-button>
                  </a-popconfirm>
                  <a-popconfirm v-if="record.status === 'submitted'" title="确认撤回该周报？撤回后可继续编辑。" @confirm="handleWithdraw(record)">
                    <a-button v-permission="'weekly-report:submit'" type="link" size="small">撤回</a-button>
                  </a-popconfirm>
                  <a-popconfirm v-if="record.status === 'draft'" title="确定删除该周报？" @confirm="handleDelete(record)">
                    <a-button v-permission="'weekly-report:delete'" type="link" size="small" danger>删除</a-button>
                  </a-popconfirm>
                </a-space>
              </template>
            </template>
          </a-table>
        </div>
      </a-tab-pane>

      <!-- 报表（只做展示） -->
      <a-tab-pane key="report" tab="周报报表">
        <div class="stat-row">
          <div class="stat-card">
            <span class="stat-label">总周报</span>
            <b class="stat-num">{{ stats?.total ?? 0 }}</b>
          </div>
          <div class="stat-card">
            <span class="stat-label">已提交</span>
            <b class="stat-num" style="color: #4a9d9a">{{ stats?.submitted ?? 0 }}</b>
          </div>
          <div class="stat-card">
            <span class="stat-label">草稿</span>
            <b class="stat-num" style="color: #e2a13c">{{ stats?.draft ?? 0 }}</b>
          </div>
          <div class="stat-card">
            <span class="stat-label">参与作者</span>
            <b class="stat-num" style="color: #c17767">{{ stats?.authors ?? 0 }}</b>
          </div>
        </div>

        <div class="chart-grid">
          <div class="collage-card chart-card">
            <div class="chart-head">每日提交（近 7 天）</div>
            <div class="bars">
              <div v-for="d in stats?.daily ?? []" :key="d.date" class="bar-col">
                <div class="bar-zone">
                  <div class="bar" :style="{ height: `${(Number(d.count) / dailyMax) * 100}%` }">
                    <span v-if="d.count" class="bar-count">{{ d.count }}</span>
                  </div>
                </div>
                <span class="bar-lbl">{{ d.date.slice(5) }}</span>
              </div>
            </div>
          </div>

          <div class="collage-card chart-card">
            <div class="chart-head">每周数量（近 8 周）</div>
            <div class="bars">
              <div v-for="w in stats?.weekly ?? []" :key="w.week_start" class="bar-col">
                <div class="bar-zone">
                  <div class="bar alt" :style="{ height: `${(Number(w.count) / weeklyMax) * 100}%` }">
                    <span v-if="w.count" class="bar-count">{{ w.count }}</span>
                  </div>
                </div>
                <span class="bar-lbl">{{ w.week_start.slice(5) }}</span>
              </div>
            </div>
          </div>
        </div>

        <div class="overview-bottom">
          <div class="collage-card donut-card">
            <div class="chart-head">状态占比</div>
            <div class="donut" :style="donutStyle">
              <div class="donut-hole">
                <b>{{ stats?.total ?? 0 }}</b>
                <span>总数</span>
              </div>
            </div>
            <div class="legend">
              <span><i style="background: #4a9d9a"></i>已提交 {{ stats?.submitted ?? 0 }}</span>
              <span><i style="background: #e8b86d"></i>草稿 {{ stats?.draft ?? 0 }}</span>
            </div>
          </div>

          <div class="collage-card recent-card">
            <div class="chart-head">最近更新</div>
            <ul class="recent-list">
              <li v-for="r in stats?.recent ?? []" :key="r.id" @click="openDetail(r)">
                <div class="recent-main">
                  <div class="recent-title">{{ r.title || '未命名周报' }}</div>
                  <div class="recent-sub">{{ r.author }} · {{ r.week_start }} ~ {{ r.week_end }}</div>
                </div>
                <a-tag :color="statusMap[r.status].color">{{ statusMap[r.status].text }}</a-tag>
              </li>
              <li v-if="!(stats?.recent?.length)" class="recent-empty">暂无周报</li>
            </ul>
          </div>
        </div>
      </a-tab-pane>

      </a-tabs>

    <!-- 编辑弹窗 -->
    <a-modal v-model:open="modalOpen" :title="modalTitle" :confirm-loading="saving" width="960px" @ok="save">
      <div class="report-modal-body">
      <a-form ref="formRef" :model="form" :rules="formRules" layout="vertical">
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item label="作者" name="author">
              <a-input v-model:value="form.author" placeholder="当前登录用户" :disabled="true" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="周内日期（任选该周一天）" name="week_start">
              <a-date-picker v-model:value="form.week_start" value-format="YYYY-MM-DD" style="width: 100%" placeholder="选择日期" />
            </a-form-item>
          </a-col>
        </a-row>

        <div v-if="weekRange" class="empty-hint" style="margin: -8px 0 12px">{{ weekRange }}</div>

        <a-form-item label="标题（留空自动生成）" name="title">
          <a-input v-model:value="form.title" placeholder="例如：2026 年第 50 周工作周报" />
        </a-form-item>
        <a-form-item label="摘要" name="summary">
          <a-textarea v-model:value="form.summary" placeholder="一句话概括本周（可选）" :rows="2" />
        </a-form-item>

        <div class="ai-box">
          <div class="section-editor-head">
            <span class="section-editor-title"><em>AI</em>AI 总结助手</span>
            <a-select v-model:value="aiTargetIndex" :options="sectionOptions" size="small" style="width: 160px" />
          </div>
          <a-textarea v-model:value="aiText" :rows="3" placeholder="粘贴与 AI 的对话或工作记录，AI 总结成条目后插入到所选板块；也可以直接在下方各 tab 手动添加条目。" />
          <div class="ai-actions">
            <a-button :loading="aiLoading" @click="runAI">AI 总结</a-button>
            <a-button v-if="aiItems.length" type="primary" @click="insertAIItems">插入所选到「{{ form.content[aiTargetIndex]?.title }}」</a-button>
          </div>
          <div v-if="aiItems.length" class="ai-result">
            <a-checkbox-group v-model:value="aiChecked" :options="aiItemOptions" />
          </div>
        </div>

        <a-tabs v-model:active-key="activeSection">
          <a-tab-pane v-for="sec in form.content" :key="sec.key" :tab="sec.title">
            <div class="section-head-row">
              <span class="empty-hint">条目数：{{ sec.items.length }}</span>
              <a-button size="small" @click="addItem(sec)">+ 条目</a-button>
            </div>
            <div v-if="sec.items.length === 0" class="empty-hint" style="margin-top: 12px">暂无条目</div>
            <div v-else class="items-scroll">
              <div class="item-row" v-for="(item, ii) in sec.items" :key="ii">
                <a-date-picker v-model:value="item.date" value-format="YYYY-MM-DD" style="width: 122px" />
                <a-textarea v-model:value="item.text" :auto-size="{ minRows: 1, maxRows: 6 }" style="flex: 1" :placeholder="`${sec.title} · 条目 ${ii + 1}`" />
                <a-button type="text" danger @click="removeItem(sec, ii)">删除</a-button>
              </div>
            </div>
            <div style="height: 8px"></div>
          </a-tab-pane>
        </a-tabs>
      </a-form>
      </div>
    </a-modal>

    <!-- 详情抽屉 -->
    <a-drawer v-model:open="detailOpen" title="周报详情" :width="720">
      <template v-if="detail">
        <h2 class="font-serif" style="margin-top: 0">{{ detail.title }}</h2>
        <div class="detail-week">
          {{ detail.author }} · {{ detail.week_start }} ~ {{ detail.week_end }}
          · <a-tag :color="statusMap[detail.status].color">{{ statusMap[detail.status].text }}</a-tag>
        </div>
        <p v-if="detail.summary" style="white-space: pre-wrap">{{ detail.summary }}</p>

        <a-tabs v-model:active-key="detailSection">
          <a-tab-pane v-for="sec in detail.content" :key="sec.key" :tab="sec.title">
            <ul v-if="sec.items.length" style="margin: 0; padding-left: 20px">
              <li v-for="(item, ii) in sec.items" :key="ii">{{ item.date }} · {{ item.text }}</li>
            </ul>
            <div v-else class="empty-hint">暂无条目</div>
            <div style="height: 8px"></div>
          </a-tab-pane>
        </a-tabs>

        <div class="empty-hint" style="margin-top: 16px">
          创建：{{ detail.created_at }} · 更新：{{ detail.updated_at }}
        </div>
      </template>
    </a-drawer>
  </div>
</template>

<style scoped>
.mcp-hint {
  margin: 10px 0 0;
  font-size: 12px;
  color: var(--muted);
  line-height: 1.6;
}
.report-modal-body {
  max-height: 72vh;
  overflow-y: auto;
  padding-right: 6px;
}
.items-scroll {
  max-height: 48vh;
  overflow-y: auto;
  padding-right: 4px;
}
.mcp-hint code {
  font-family: var(--mono);
  border: 1px dashed rgba(45, 45, 45, 0.4);
  border-radius: 6px;
  padding: 0 5px;
  background: rgba(255, 255, 255, 0.6);
  font-size: 11px;
}
.stat-row {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 16px;
}
.stat-card {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 18px 20px;
  box-shadow: var(--shadow);
}
.stat-label { display: block; font-size: 13px; color: var(--faint); }
.stat-num { display: block; margin-top: 6px; font-size: 30px; font-weight: 800; color: var(--ink); }

.chart-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
  margin-bottom: 16px;
}
.chart-card { padding: 18px 20px; }
.chart-head { font-size: 14px; font-weight: 600; color: var(--ink); margin-bottom: 14px; }

.bars { display: flex; gap: 10px; align-items: stretch; }
.bar-col { flex: 1; display: flex; flex-direction: column; align-items: center; gap: 6px; }
.bar-zone { height: 150px; width: 100%; display: flex; align-items: flex-end; }
.bar {
  width: 100%;
  border-radius: 6px 6px 0 0;
  background: linear-gradient(180deg, #4a9d9a, rgba(74, 157, 154, 0.4));
  min-height: 2px;
  position: relative;
  transition: height 0.4s ease;
}
.bar.alt { background: linear-gradient(180deg, #e8b86d, rgba(232, 184, 109, 0.45)); }
.bar-count { position: absolute; top: -18px; left: 50%; transform: translateX(-50%); font-size: 11px; color: var(--muted); }
.bar-lbl { font-size: 11px; color: var(--faint); }

.overview-bottom { display: grid; grid-template-columns: 300px 1fr; gap: 16px; }
.donut-card { padding: 18px 20px; }
.donut {
  width: 150px; height: 150px; border-radius: 50%;
  margin: 6px auto 16px;
  display: flex; align-items: center; justify-content: center;
}
.donut-hole {
  width: 104px; height: 104px; border-radius: 50%; background: #fff;
  display: flex; flex-direction: column; align-items: center; justify-content: center;
}
.donut-hole b { font-size: 24px; font-weight: 800; color: var(--ink); }
.donut-hole span { font-size: 12px; color: var(--faint); }
.legend { display: flex; justify-content: center; gap: 16px; font-size: 12px; color: var(--muted); }
.legend i { display: inline-block; width: 10px; height: 10px; border-radius: 3px; margin-right: 5px; }

.recent-card { padding: 18px 20px; }
.recent-list { list-style: none; margin: 0; padding: 0; }
.recent-list li {
  display: flex; align-items: center; justify-content: space-between; gap: 10px;
  padding: 10px 6px; border-bottom: 1px solid var(--line-soft); cursor: pointer;
}
.recent-list li:hover { background: var(--bg); }
.recent-main { min-width: 0; }
.recent-title { font-size: 13px; font-weight: 600; color: var(--ink); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.recent-sub { font-size: 12px; color: var(--faint); margin-top: 2px; }
.recent-empty { color: var(--faint); font-size: 13px; padding: 20px 0; text-align: center; }

@media (max-width: 900px) {
  .stat-row { grid-template-columns: repeat(2, 1fr); }
  .chart-grid { grid-template-columns: 1fr; }
  .overview-bottom { grid-template-columns: 1fr; }
}
</style>
