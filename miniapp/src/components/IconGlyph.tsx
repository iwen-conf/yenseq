import React from 'react'
import { Text } from '@tarojs/components'

const glyphs: Record<string, string> = {
  add: '+',
  cart: '订',
  chat: 'AI',
  'error-circle': '损',
  home: '首',
  list: '列',
  notification: '铃',
  scan: '扫',
  search: '查',
  shop: '仓',
  swap: '换',
  task: '办',
}

export function iconGlyph(name?: string) {
  const value = String(name || '')
  return glyphs[value] || value || '•'
}

export default function IconGlyph({ name, className = '' }: { name?: string; className?: string }) {
  return <Text className={'icon-glyph ' + className}>{iconGlyph(name)}</Text>
}
