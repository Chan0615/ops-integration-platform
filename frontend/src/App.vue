<script setup lang="ts">
import { theme } from 'ant-design-vue'
import zhCN from 'ant-design-vue/es/locale/zh_CN'

const themeConfig = {
  algorithm: theme.defaultAlgorithm,
  token: {
    colorPrimary: '#4a9d9a',
    colorInfo: '#4a9d9a',
    colorSuccess: '#6b8e8e',
    colorWarning: '#e8b86d',
    colorError: '#c17767',
    colorLink: '#4a9d9a',
    colorBgBase: '#faf8f5',
    colorTextBase: '#1f2937',
    colorBorder: '#1f2937',
    borderRadius: 12,
    fontSize: 14,
  },
}
</script>

<template>
  <a-config-provider :theme="themeConfig" :locale="zhCN">
    <router-view />
  </a-config-provider>
</template>