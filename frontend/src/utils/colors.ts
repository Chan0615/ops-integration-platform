// 根据字符串生成稳定颜色（同一角色始终同色）。
const ROLE_COLORS = [
  'blue',
  'green',
  'cyan',
  'purple',
  'magenta',
  'orange',
  'gold',
  'red',
  'geekblue',
  'volcano',
  'lime',
  'pink',
] as const

export function roleColor(name: string): string {
  let hash = 0
  for (let i = 0; i < name.length; i++) {
    hash = (hash * 31 + name.charCodeAt(i)) >>> 0
  }
  return ROLE_COLORS[hash % ROLE_COLORS.length]
}