import type { Directive } from 'vue'
import { useAuthStore } from '@/stores/modules/auth'

/**
 * 按钮级权限指令：v-permission="'system:user:add'"
 * 根据当前登录用户的有效权限集合（支持 * 与 x:* 通配）控制显隐。
 */
export const permission: Directive = {
  mounted(el: HTMLElement, binding) {
    const store = useAuthStore()
    const code = String(binding.value ?? '')
    if (code && !store.has(code)) {
      el.remove()
    }
  },
}

export default permission