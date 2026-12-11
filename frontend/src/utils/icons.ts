import { h } from 'vue'
import type { Component } from 'vue'
import {
  ApiOutlined,
  AppstoreOutlined,
  BellOutlined,
  BookOutlined,
  CalendarOutlined,
  ClockCircleOutlined,
  CloudOutlined,
  ClusterOutlined,
  DashboardOutlined,
  DatabaseOutlined,
  FileTextOutlined,
  FolderOutlined,
  KeyOutlined,
  MenuOutlined,
  ProfileOutlined,
  RocketOutlined,
  SafetyCertificateOutlined,
  SettingOutlined,
  SolutionOutlined,
  TeamOutlined,
  ThunderboltOutlined,
  ToolOutlined,
  UserOutlined,
} from '@ant-design/icons-vue'

// 平台支持的菜单图标集合（菜单管理里可选的图标）
export const ICON_MAP: Record<string, Component> = {
  DashboardOutlined,
  FileTextOutlined,
  CalendarOutlined,
  ProfileOutlined,
  ThunderboltOutlined,
  ClusterOutlined,
  ClockCircleOutlined,
  SettingOutlined,
  UserOutlined,
  TeamOutlined,
  MenuOutlined,
  KeyOutlined,
  ApiOutlined,
  AppstoreOutlined,
  BellOutlined,
  BookOutlined,
  CloudOutlined,
  DatabaseOutlined,
  FolderOutlined,
  RocketOutlined,
  SafetyCertificateOutlined,
  SolutionOutlined,
  ToolOutlined,
}

export const iconOf = (name: string) => ICON_MAP[name] ?? null

export const iconOptions = Object.keys(ICON_MAP).map((name) => ({
  value: name,
  label: h('span', { style: 'display:inline-flex;align-items:center;gap:8px' }, [h(ICON_MAP[name]), name]),
}))