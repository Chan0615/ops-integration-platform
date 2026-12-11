<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import type { TableColumnsType } from 'ant-design-vue'
import { message } from 'ant-design-vue'
import { settingsApi, type AIProvider, type ProviderInput } from '@/api/modules/settings'
import { useAuthStore } from '@/stores/modules/auth'

const auth = useAuthStore()
const activeTab = ref('ai')

// ---------- AI 提供商 ----------
const providers = ref<AIProvider[]>([])
const providersLoading = ref(false)
const providerModalOpen = ref(false)
const providerSaving = ref(false)
const editingProviderId = ref<number | null>(null)

const providerForm = reactive({ name: '', base_url: '', model: '', api_key: '' })

const aiColumns: TableColumnsType<AIProvider> = [
  { title: '名称', dataIndex: 'name', key: 'name', width: 180 },
  { title: '模型', dataIndex: 'model', key: 'model', width: 240, ellipsis: true },
  { title: 'AI 地址', dataIndex: 'base_url', key: 'base_url', ellipsis: true },
  { title: '类型', key: 'builtin', width: 90, align: 'center' },
  { title: 'Key', key: 'key', width: 160 },
  { title: '状态', key: 'active', width: 110 },
  { title: '操作', key: 'action', width: 210, fixed: 'right' },
]

const aiRowClassName = (record: AIProvider) => (record.active ? 'provider-row-active' : '')

const hasActive = computed(() => providers.value.some((p) => p.active))

const loadProviders = async () => {
  providersLoading.value = true
  try {
    providers.value = await settingsApi.listProviders()
  } finally {
    providersLoading.value = false
  }
}

const providerModalTitle = computed(() => (editingProviderId.value ? '编辑 AI' : '添加我的 AI'))

const openProviderCreate = () => {
  editingProviderId.value = null
  Object.assign(providerForm, { name: '', base_url: '', model: '', api_key: '' })
  providerModalOpen.value = true
}

const openProviderEdit = (p: AIProvider) => {
  editingProviderId.value = p.id
  Object.assign(providerForm, {
    name: p.name,
    base_url: p.base_url,
    model: p.model,
    api_key: '',
  })
  providerModalOpen.value = true
}

const saveProvider = async () => {
  if (!providerForm.name.trim() || !providerForm.base_url.trim()) {
    message.warning('名称和 AI 地址不能为空')
    return
  }
  const payload: ProviderInput = {
    name: providerForm.name.trim(),
    base_url: providerForm.base_url.trim(),
    model: providerForm.model.trim(),
    api_key: providerForm.api_key.trim() || undefined,
  }
  providerSaving.value = true
  try {
    if (editingProviderId.value) {
      await settingsApi.updateProvider(editingProviderId.value, payload)
      message.success('AI 已更新')
    } else {
      await settingsApi.createProvider(payload)
      message.success('AI 已添加')
    }
    providerModalOpen.value = false
    loadProviders()
  } finally {
    providerSaving.value = false
  }
}

const activateProvider = async (p: AIProvider) => {
  await settingsApi.activateProvider(p.id)
  message.success(`已切换为「${p.name}」`)
  loadProviders()
}

const deleteProvider = async (p: AIProvider) => {
  await settingsApi.deleteProvider(p.id)
  message.success(`已删除「${p.name}」`)
  loadProviders()
}

// ---------- MCP 配置 ----------
const mcp = reactive({ enabled: false, default_author: '' })
const mcpLoading = ref(false)
const mcpSaving = ref(false)

const mcpEndpoint = computed(() => `${window.location.origin}/mcp`)

const loadMCP = async () => {
  mcpLoading.value = true
  try {
    const v = await settingsApi.getMCP()
    mcp.enabled = v.enabled
    // 默认作者留空时，自动取当前登录用户的姓名（无姓名则用登录名）。
    mcp.default_author = v.default_author || auth.user?.real_name || auth.user?.username || ''
  } finally {
    mcpLoading.value = false
  }
}

const onToggle = async (checked: boolean | string | number) => {
  const enabled = Boolean(checked)
  mcpSaving.value = true
  try {
    const v = await settingsApi.saveMCP({ enabled, default_author: mcp.default_author.trim() })
    mcp.enabled = v.enabled
    message.success(enabled ? 'MCP 已启用' : 'MCP 已停用')
  } finally {
    mcpSaving.value = false
  }
}

const saveDefaultAuthor = async () => {
  mcpSaving.value = true
  try {
    await settingsApi.saveMCP({ enabled: mcp.enabled, default_author: mcp.default_author.trim() })
    message.success('默认作者已保存')
  } finally {
    mcpSaving.value = false
  }
}

const sampleJson = computed(() =>
  JSON.stringify(
    {
      mcpServers: {
        ywops_mcp: {
          type: 'http',
          url: mcpEndpoint,
          headers: { Authorization: 'Bearer <在 Token 管理里生成的 token>' },
        },
      },
    },
    null,
    2,
  ),
)

const copy = async (text: string, name = '内容') => {
  try {
    await navigator.clipboard.writeText(text)
    message.success(`${name}已复制`)
  } catch {
    message.error('复制失败，请手动复制')
  }
}

onMounted(() => {
  loadProviders()
  loadMCP()
})
</script>

<template>
  <div class="settings-page">
    <div class="collage-card page-head">
      <h1 class="page-title">系统<span class="accent">设置</span></h1>
      <p class="page-sub">Settings — AI / MCP 配置。</p>
    </div>

    <div class="collage-card table-card">
      <a-tabs v-model:active-key="activeTab">
        <!-- AI 配置 -->
        <a-tab-pane key="ai" tab="AI 配置">
          <div class="table-toolbar">
            <span class="toolbar-title">AI 提供商<span class="mono">/ providers /</span></span>
            <a-button type="primary" @click="openProviderCreate">+ 添加我的 AI</a-button>
          </div>

          <a-alert
            v-if="!hasActive"
            type="info"
            show-icon
            class="ai-tip"
            message="未设置「当前使用」的 AI 时，将使用 config.yaml 中 ai 段的 url / key 作为兜底。"
          />

          <a-table
            :columns="aiColumns"
            :data-source="providers"
            :loading="providersLoading"
            :row-class-name="aiRowClassName"
            row-key="id"
            size="middle"
            :pagination="false"
            :scroll="{ x: 1060 }"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'name'">
                <span class="provider-name">{{ record.name }}</span>
              </template>
              <template v-else-if="column.key === 'model'">
                <code class="mono-value">{{ record.model || '—' }}</code>
              </template>
              <template v-else-if="column.key === 'base_url'">
                <span class="mono-value url-value">{{ record.base_url }}</span>
              </template>
              <template v-else-if="column.key === 'builtin'">
                <a-tag :color="record.builtin ? 'blue' : 'purple'">{{ record.builtin ? '内置' : '我的' }}</a-tag>
              </template>
              <template v-else-if="column.key === 'key'">
                <template v-if="record.api_key_set">
                  <span class="key-mask">••••{{ record.api_key_tail }}</span>
                  <a-button type="link" size="small" @click="copy(record.api_key, 'Key')">复制</a-button>
                </template>
                <span v-else class="key-empty">未配置</span>
              </template>
              <template v-else-if="column.key === 'active'">
                <a-tag :color="record.active ? 'green' : 'default'">
                  {{ record.active ? '当前使用' : '未使用' }}
                </a-tag>
              </template>
              <template v-else-if="column.key === 'action'">
                <a-space>
                  <a-button v-if="!record.active" type="link" size="small" @click="activateProvider(record)">
                    设为当前
                  </a-button>
                  <a-button type="link" size="small" @click="openProviderEdit(record)">编辑</a-button>
                  <a-popconfirm
                    v-if="!record.builtin"
                    title="确定删除该 AI？"
                    @confirm="deleteProvider(record)"
                  >
                    <a-button type="link" size="small" danger>删除</a-button>
                  </a-popconfirm>
                </a-space>
              </template>
            </template>
          </a-table>
        </a-tab-pane>

        <!-- MCP 配置 -->
        <a-tab-pane key="mcp" tab="MCP 配置">
          <a-spin :spinning="mcpLoading">
            <div class="mcp-layout">
              <div class="mcp-card">
                <div class="mcp-card-head">
                  <span class="mcp-card-title">启用 MCP</span>
                  <a-switch :checked="mcp.enabled" :loading="mcpSaving" @change="onToggle" />
                </div>
                <p class="mcp-tip">
                  启用后，本地 Agent（Claude / Codex / Cursor / OpenCode 等）可接入本平台，把「与 AI 的对话」总结成日报并写入周报。MCP 服务名：<code>ywops_mcp</code>
                </p>
              </div>

              <template v-if="mcp.enabled">
                <div class="mcp-card">
                  <div class="mcp-card-head">
                    <span class="mcp-card-title">默认作者</span>
                  </div>
                  <p class="mcp-tip">Agent 未显式指定 author 时使用；留空则自动取当前登录用户的姓名。</p>
                  <a-space>
                    <a-input v-model:value="mcp.default_author" :placeholder="`留空则使用：${auth.user?.real_name || auth.user?.username || '当前用户'}`" style="width: 300px" />
                    <a-button :loading="mcpSaving" @click="saveDefaultAuthor">保存</a-button>
                  </a-space>
                </div>

                <div class="mcp-card">
                  <div class="mcp-card-head">
                    <span class="mcp-card-title">连接信息</span>
                  </div>

                  <div class="kv-row">
                    <span class="kv-label">MCP 端点</span>
                    <code class="kv-value font-mono">{{ mcpEndpoint }}</code>
                    <a-button size="small" @click="copy(mcpEndpoint, '端点')">复制</a-button>
                  </div>

                  <a-alert
                    type="info"
                    show-icon
                    class="ai-tip"
                    message="鉴权 Token 请在「系统设置 → Token 管理」里生成；MCP 会按该 Token 的权限开放可调用的功能。"
                  />

                  <div class="kv-row">
                    <span class="kv-label">客户端配置</span>
                    <a-button size="small" @click="copy(sampleJson, '配置')">复制 JSON</a-button>
                  </div>
                  <pre class="config-pre font-mono">{{ sampleJson }}</pre>
                </div>
              </template>
            </div>
          </a-spin>
        </a-tab-pane>
      </a-tabs>
    </div>

    <!-- 添加 / 编辑 AI -->
    <a-modal
      v-model:open="providerModalOpen"
      :title="providerModalTitle"
      :confirm-loading="providerSaving"
      width="560px"
      @ok="saveProvider"
    >
      <a-form layout="vertical">
        <a-form-item label="名称" required>
          <a-input v-model:value="providerForm.name" placeholder="例如：我的 DeepSeek" maxlength="64" />
        </a-form-item>
        <a-form-item label="AI 地址（OpenAI 兼容）" required>
          <a-input
            v-model:value="providerForm.base_url"
            placeholder="https://api.openai.com/v1"
            class="font-mono"
          />
        </a-form-item>
        <a-form-item label="模型">
          <a-input v-model:value="providerForm.model" placeholder="例如 deepseek-chat" class="font-mono" />
        </a-form-item>
        <a-form-item :label="editingProviderId ? 'API Key（留空保持不变）' : 'API Key'">
          <a-input-password v-model:value="providerForm.api_key" placeholder="请输入 API Key" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<style scoped>
.ai-tip {
  margin-bottom: 12px;
  border-radius: 0;
}
.provider-name {
  font-weight: 600;
  color: var(--ink);
}
.mono-value {
  font-family: var(--mono, ui-monospace, monospace);
  font-size: 12px;
  color: rgba(45, 45, 45, 0.75);
}
.url-value {
  word-break: break-all;
}
.key-mask {
  font-family: var(--mono, ui-monospace, monospace);
  font-size: 12px;
  letter-spacing: 1px;
  color: rgba(45, 45, 45, 0.6);
  margin-right: 4px;
}
.key-empty {
  color: rgba(45, 45, 45, 0.4);
  font-size: 12px;
}
:deep(.provider-row-active) {
  background: rgba(74, 157, 154, 0.07);
}
:deep(.provider-row-active:hover) > td {
  background: rgba(74, 157, 154, 0.1) !important;
}
.mcp-layout {
  max-width: 980px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.mcp-card {
  border: 1px solid var(--line, rgba(45, 45, 45, 0.12));
  border-radius: 16px;
  background: rgba(255, 255, 255, 0.45);
  padding: 20px 24px 22px;
  box-shadow: var(--shadow, 0 4px 16px rgba(0, 0, 0, 0.04));
}
.mcp-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 8px;
}
.mcp-card-title {
  font-size: 15px;
  font-weight: 700;
  color: var(--ink, #2d2d2d);
  letter-spacing: 0.5px;
}
.mcp-tip {
  color: rgba(45, 45, 45, 0.65);
  font-size: 13px;
  line-height: 1.8;
  margin: 0 0 14px;
}
.mcp-tip code {
  font-family: var(--mono, ui-monospace, monospace);
  border: 1px dashed rgba(45, 45, 45, 0.3);
  border-radius: 6px;
  padding: 1px 6px;
  background: rgba(255, 255, 255, 0.6);
  font-size: 12px;
}
.kv-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 14px;
}
.kv-label {
  font-family: var(--mono, ui-monospace, monospace);
  font-size: 12px;
  letter-spacing: 1px;
  color: rgba(45, 45, 45, 0.55);
  min-width: 88px;
}
.kv-value {
  border: 1px dashed rgba(45, 45, 45, 0.35);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.6);
  padding: 6px 10px;
  word-break: break-all;
  font-size: 13px;
  max-width: 560px;
}
.config-pre {
  margin-top: 2px;
  border: 1px solid var(--line, rgba(45, 45, 45, 0.12));
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.55);
  padding: 14px;
  font-size: 12px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>