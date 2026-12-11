<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { message } from 'ant-design-vue'
import dayjs from 'dayjs'
import { aiApi, type StructuredWorkItem } from '@/api/modules/ai'
import { dailyApi, type DailyEntry } from '@/api/modules/daily'
import { useAuthStore } from '@/stores/modules/auth'

const auth = useAuthStore()
const today = dayjs().format('YYYY-MM-DD')
const loading = ref(false)
const saving = ref(false)
const aiLoading = ref(false)
const content = ref('')
const entries = ref<DailyEntry[]>([])

const monday = computed(() => dayjs(today).subtract((dayjs(today).day() + 6) % 7, 'day').format('YYYY-MM-DD'))
const sunday = computed(() => dayjs(monday.value).add(6, 'day').format('YYYY-MM-DD'))

const typeOptions = ['开发', '优化', '修复', '配置', '调研', '部署', '沟通', '其他'].map(v => ({ value: v, label: v }))
const statusOptions = ['完成', '进行中', '阻塞', '计划'].map(v => ({ value: v, label: v }))

function newRow(): DailyEntry {
  return {
    entry_date: today,
    project: '',
    type: '其他',
    text: '',
    assignee: auth.user?.real_name || auth.user?.username || '',
    status: '完成',
  }
}

const load = async () => {
  loading.value = true
  try {
    entries.value = await dailyApi.list({ from: monday.value, to: sunday.value })
  } finally {
    loading.value = false
  }
}

const summarize = async () => {
  if (!content.value.trim()) {
    message.warning('先粘贴今天或多天的工作内容')
    return
  }
  aiLoading.value = true
  try {
    const result = await aiApi.summarizeStructured(content.value)
    const rows = result.items.map((it: StructuredWorkItem): DailyEntry => ({
      entry_date: it.date || today,
      project: it.project || '',
      type: it.type || '其他',
      text: it.text,
      assignee: it.assignee || auth.user?.real_name || auth.user?.username || '',
      status: it.status || '完成',
    }))
    entries.value = [...entries.value, ...rows]
    content.value = ''
    message.success(`AI 已生成 ${rows.length} 条，可在下方修改/删除后保存`)
  } finally {
    aiLoading.value = false
  }
}

const addRow = () => {
  entries.value.push(newRow())
}

const save = async () => {
  const clean = entries.value.map(r => ({
    ...r,
    text: (r.text ?? '').trim(),
  })).filter(r => r.text)
  if (!clean.length) {
    message.warning('还没有可保存的日报条目')
    return
  }
  saving.value = true
  try {
    const res = await dailyApi.replaceWeek({ from: monday.value, to: sunday.value, entries: clean })
    entries.value = res.items
    message.success(
      res.weekly_refreshed
        ? '本周日报已保存，本周周报草稿已更新（到「周报列表」查看）'
        : '本周日报已保存（本周周报已提交，未覆盖；可先在列表撤回再生成）',
    )
  } finally {
    saving.value = false
  }
}

const editableCount = computed(() => entries.value.filter(r => (r.text ?? '').trim()).length)

onMounted(load)
</script>

<template>
  <div class="today-panel">
    <div class="today-head">
      <div>
        <div class="chart-head">今天做了什么</div>
        <div class="empty-hint">{{ today }} · 本周 {{ monday }} ~ {{ sunday }} · 已记录 {{ editableCount }} 条日报</div>
      </div>
      <a-button type="primary" :loading="saving" @click="save">保存本周日报</a-button>
    </div>

    <a-spin :spinning="loading">
      <a-alert
        type="info"
        show-icon
        message="这里写/总结每天的日报，保存后会自动同步到「周报列表」的本周周报草稿；也可以到列表一键重新生成。"
        style="margin-bottom: 14px"
      />

      <div class="ai-box">
        <a-textarea
          v-model:value="content"
          :rows="5"
          placeholder="粘贴今天或多天的工作记录 / 与 AI 的对话，AI 会提取日期、项目、类型、内容和状态。也可以直接在下方手动加条目。"
          @keydown.ctrl.enter.prevent="summarize"
        />
        <div class="today-actions">
          <span class="empty-hint">支持多天内容 · Ctrl + Enter 生成结构化条目</span>
          <a-space><a-button :loading="aiLoading" @click="summarize">AI 结构化总结</a-button></a-space>
        </div>
      </div>

      <div class="entry-head">
        <span class="chart-head">本周日报条目</span>
        <a-button size="small" @click="addRow">+ 新增一行</a-button>
      </div>
      <div v-if="!entries.length" class="empty-hint" style="padding: 18px 0">本周还没有日报，粘贴内容让 AI 总结，或手动新增。</div>
      <div v-for="(row, i) in entries" :key="i" class="entry-row">
        <a-date-picker v-model:value="row.entry_date" value-format="YYYY-MM-DD" size="small" style="width: 126px" />
        <a-input v-model:value="row.project" size="small" placeholder="项目" />
        <a-select v-model:value="row.type" :options="typeOptions" size="small" style="width: 96px" />
        <a-textarea v-model:value="row.text" size="small" :auto-size="{ minRows: 1, maxRows: 6 }" placeholder="工作内容" />
        <a-select v-model:value="row.status" :options="statusOptions" size="small" style="width: 96px" />
        <a-button type="text" danger size="small" @click="entries.splice(i, 1)">删除</a-button>
      </div>
    </a-spin>
  </div>
</template>

<style scoped>
.today-panel { max-width: 1400px; margin: 0 auto; }
.today-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 14px; }
.today-actions { display: flex; justify-content: space-between; align-items: center; gap: 12px; margin-top: 12px; }
.ai-box { margin-bottom: 18px; }
.entry-head { display: flex; align-items: center; justify-content: space-between; margin: 4px 0 12px; }
.entry-row {
  display: grid;
  grid-template-columns: 140px 160px 110px 1fr 110px 44px;
  gap: 8px;
  align-items: start;
  margin-bottom: 8px;
}
@media (max-width: 900px) {
  .entry-row { grid-template-columns: 126px 1fr 96px 44px; }
  .entry-row > :nth-child(2), .entry-row > :nth-child(5) { grid-column: span 2; }
}
</style>