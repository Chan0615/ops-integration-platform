<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import {
  ApiOutlined,
  BulbOutlined,
  LockOutlined,
  SafetyCertificateOutlined,
  UserOutlined,
} from '@ant-design/icons-vue'
import { authApi } from '@/api/modules/auth'
import { useAuthStore } from '@/stores/modules/auth'

const router = useRouter()
const authStore = useAuthStore()

const loading = ref(false)
const form = reactive({ username: '', password: '' })

const submit = async () => {
  if (!form.username.trim() || !form.password) {
    message.warning('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    const res = await authApi.login({ username: form.username.trim(), password: form.password })
    authStore.setAuth(res.token, res.user, res.permissions)
    message.success(`欢迎，${res.user.real_name || res.user.username}`)
    router.push('/')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login-page">
    <div class="glow g1"></div>
    <div class="glow g2"></div>
    <div class="grid-layer"></div>

    <div class="card">
      <!-- 左：产品预览 -->
      <section class="preview">
        <div class="preview-head">
          <div class="brand">
            <span class="brand-mark">C</span>
            <span class="brand-name">CHANOPS</span>
          </div>
        </div>

        <!-- 迷你工作台 mock -->
        <div class="mock">
          <div class="mock-side">
            <span class="side-dot"></span>
            <span class="side-line active"></span>
            <span class="side-line"></span>
            <span class="side-line"></span>
            <span class="side-line"></span>
            <span class="side-line"></span>
          </div>
          <div class="mock-main">
            <div class="mock-top">
              <span class="top-dots"><i></i><i></i><i></i></span>
              <span class="top-search">搜索…</span>
              <span class="top-ava"></span>
            </div>
            <div class="mock-stats">
              <div class="tile"><b>12</b><i>本周周报</i></div>
              <div class="tile"><b>8</b><i>AI 总结</i></div>
              <div class="tile"><b>5</b><i>接入项目</i></div>
            </div>
            <div class="mock-chart">
              <i style="height: 38%"></i>
              <i style="height: 62%"></i>
              <i style="height: 46%"></i>
              <i style="height: 78%"></i>
              <i style="height: 58%"></i>
              <i style="height: 88%"></i>
              <i style="height: 70%"></i>
            </div>
            <div class="mock-rows">
              <span><b></b><em></em></span>
              <span><b></b><em></em></span>
              <span><b></b><em></em></span>
            </div>
          </div>
        </div>

        <div class="preview-tags">
          <span><ApiOutlined /> MCP 已接入</span>
          <span><BulbOutlined /> AI 自动总结</span>
          <span><SafetyCertificateOutlined /> 按钮级权限</span>
        </div>
      </section>

      <!-- 右：登录表单 -->
      <section class="form">
        <div class="form-inner">
          <h2 class="form-title">欢迎回来</h2>
          <p class="form-sub">登录以进入运维工作台</p>

          <a-form layout="vertical" @submit.prevent="submit">
            <a-form-item label="用户名">
              <a-input
                v-model:value="form.username"
                size="large"
                placeholder="域账号 / 用户名"
                autocomplete="username"
                @press-enter="submit"
              >
                <template #prefix><UserOutlined class="prefix-icon" /></template>
              </a-input>
            </a-form-item>
            <a-form-item label="密码">
              <a-input-password
                v-model:value="form.password"
                size="large"
                placeholder="密码"
                autocomplete="current-password"
                @press-enter="submit"
              >
                <template #prefix><LockOutlined class="prefix-icon" /></template>
              </a-input-password>
            </a-form-item>
            <a-button type="primary" size="large" block :loading="loading" class="login-btn" @click="submit">
              登 录
            </a-button>
          </a-form>

          <div class="divider"><span>DEFAULT ACCOUNT</span></div>
          <p class="login-hint">内置管理员 admin / admin123 · 登录后请改密</p>
          <p class="login-foot">© 2026 CHANOPS · LDAP / 本地账号统一鉴权</p>
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.login-page {
  position: relative;
  overflow: hidden;
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px;
  background: linear-gradient(160deg, #faf8f5 0%, #f3f7f5 100%);
}

.glow {
  position: absolute;
  border-radius: 50%;
  filter: blur(90px);
  opacity: 0.55;
  pointer-events: none;
}
.g1 { width: 560px; height: 560px; top: -220px; right: -120px; background: #d6f2ee; }
.g2 { width: 520px; height: 520px; bottom: -240px; left: -140px; background: #fbead0; }

.grid-layer {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(74, 157, 154, 0.04) 1px, transparent 1px),
    linear-gradient(90deg, rgba(74, 157, 154, 0.04) 1px, transparent 1px);
  background-size: 52px 52px;
  mask-image: radial-gradient(circle at 50% 45%, #000 0%, transparent 80%);
}

.card {
  position: relative;
  z-index: 1;
  display: flex;
  width: 1120px;
  max-width: 96vw;
  min-height: 640px;
  background: #ffffff;
  border: 1px solid #eef0f0;
  border-radius: 26px;
  overflow: hidden;
  box-shadow:
    0 40px 90px -40px rgba(31, 41, 55, 0.35),
    0 8px 24px -16px rgba(31, 41, 55, 0.16);
  animation: rise 0.6s cubic-bezier(0.16, 1, 0.3, 1) both;
}

/* ---------- 左：预览 ---------- */
.preview {
  flex: 1.1;
  padding: 46px 50px;
  background: linear-gradient(170deg, #f7fbfa 0%, #fbf8f3 100%);
  border-right: 1px solid #eef0f0;
  display: flex;
  flex-direction: column;
}

.preview-head { display: flex; align-items: center; justify-content: space-between; }
.brand { display: flex; align-items: center; gap: 11px; }
.brand-mark {
  width: 38px; height: 38px; display: flex; align-items: center; justify-content: center;
  background: #4a9d9a; color: #fff; border-radius: 11px; font-size: 17px; font-weight: 700;
  box-shadow: 0 8px 18px -8px rgba(74, 157, 154, 0.7);
}
.brand-name { font-size: 16px; font-weight: 800; letter-spacing: 1.5px; color: #1f2937; }
.brand-badge {
  font-size: 12px; color: #4a9d9a; background: rgba(74, 157, 154, 0.1);
  padding: 5px 12px; border-radius: 999px; font-weight: 600;
}

.preview-title { margin: 34px 0 12px; font-size: 31px; font-weight: 800; line-height: 1.26; color: #1f2937; letter-spacing: 0.5px; }
.preview-sub { margin: 0 0 28px; font-size: 14px; color: #6b7280; }

.mock {
  flex: 1;
  display: flex;
  min-height: 300px;
  margin-top: 30px;
  background: #fff;
  border: 1px solid #e9ecec;
  border-radius: 18px;
  box-shadow: 0 24px 48px -26px rgba(31, 41, 55, 0.3);
  overflow: hidden;
}
.mock-side {
  width: 112px;
  background: linear-gradient(180deg, #4a9d9a, #3d8785);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
  padding: 22px 14px;
}
.side-dot { width: 26px; height: 26px; border-radius: 8px; background: rgba(255,255,255,0.22); margin-bottom: 10px; }
.side-line { width: 100%; height: 9px; border-radius: 5px; background: rgba(255,255,255,0.22); }
.side-line.active { background: #fff; }

.mock-main { flex: 1; display: flex; flex-direction: column; padding: 18px 20px; gap: 16px; }
.mock-top { display: flex; align-items: center; gap: 10px; }
.top-dots { display: flex; gap: 5px; }
.top-dots i { width: 8px; height: 8px; border-radius: 50%; background: #e5e7eb; }
.top-dots i:nth-child(1) { background: #c17767; }
.top-dots i:nth-child(2) { background: #e8b86d; }
.top-dots i:nth-child(3) { background: #4a9d9a; }
.top-search {
  flex: 1; height: 24px; border-radius: 8px; background: #f3f4f6; color: #9ca3af;
  font-size: 11px; padding: 5px 12px;
}
.top-ava { width: 24px; height: 24px; border-radius: 8px; background: #e8b86d; }

.mock-stats { display: grid; grid-template-columns: repeat(3, 1fr); gap: 12px; }
.tile { border: 1px solid #eef0f0; border-radius: 12px; padding: 12px 14px; background: #fff; }
.tile b { display: block; font-size: 20px; font-weight: 800; color: #1f2937; }
.tile i { font-style: normal; font-size: 11px; color: #9ca3af; }
.tile:nth-child(1) b { color: #4a9d9a; }
.tile:nth-child(2) b { color: #e2a13c; }
.tile:nth-child(3) b { color: #c17767; }

.mock-chart {
  flex: 1;
  display: flex;
  align-items: flex-end;
  gap: 10px;
  height: 90px;
  padding: 12px 14px;
  background: #fafbfb;
  border-radius: 12px;
}
.mock-chart i {
  flex: 1;
  border-radius: 5px 5px 0 0;
  background: linear-gradient(180deg, #4a9d9a, rgba(74,157,154,0.35));
}

.mock-rows { display: flex; flex-direction: column; gap: 10px; }
.mock-rows span { display: flex; align-items: center; gap: 10px; }
.mock-rows b { width: 22px; height: 22px; border-radius: 7px; background: #eef2f2; }
.mock-rows em { flex: 1; height: 8px; border-radius: 4px; background: #f0f2f2; }

.preview-tags { display: flex; flex-wrap: wrap; gap: 10px; margin-top: 22px; }
.preview-tags span {
  display: inline-flex; align-items: center; gap: 7px;
  font-size: 12.5px; color: #4b5563;
  background: #fff; border: 1px solid #e9ecec; border-radius: 999px; padding: 7px 14px;
}
.preview-tags span :deep(svg) { color: #4a9d9a; }

/* ---------- 右：表单 ---------- */
.form { flex: 1; display: flex; align-items: center; justify-content: center; }
.form-inner { width: 100%; max-width: 380px; padding: 40px; }
.form-title { margin: 0; font-size: 28px; font-weight: 800; color: #1f2937; }
.form-sub { margin: 8px 0 32px; font-size: 14px; color: #9ca3af; }
.prefix-icon { color: #9ca3af; }

.login-btn {
  height: 50px;
  margin-top: 6px;
  font-size: 15px;
  font-weight: 700;
  letter-spacing: 5px;
  background: linear-gradient(120deg, #4a9d9a, #3f8e8b) !important;
  border: none !important;
  border-radius: 13px !important;
  box-shadow: 0 14px 30px -14px rgba(74, 157, 154, 0.75) !important;
  transition: transform 0.18s ease, box-shadow 0.18s ease !important;
}
.login-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 20px 40px -16px rgba(74, 157, 154, 0.9) !important;
}

.divider {
  position: relative; margin: 28px 0 6px; text-align: center; font-size: 10.5px;
  color: #c3c9ce; letter-spacing: 2px;
}
.divider::before, .divider::after {
  content: ''; position: absolute; top: 50%; width: 32%; height: 1px; background: linear-gradient(90deg, transparent, #e5e7eb);
}
.divider::before { left: 0; }
.divider::after { right: 0; transform: scaleX(-1); }

.login-hint { margin: 12px 0 0; text-align: center; font-size: 12px; color: #b0b6bc; }
.login-foot { margin: 26px 0 0; text-align: center; font-size: 11px; color: #c3c9ce; }

@keyframes rise {
  from { opacity: 0; transform: translateY(28px) scale(0.985); }
  to { opacity: 1; transform: none; }
}

@media (max-width: 860px) {
  .preview { display: none; }
}
</style>