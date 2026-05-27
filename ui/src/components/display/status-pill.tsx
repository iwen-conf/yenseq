import type { ComponentProps } from 'react'

import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils/cn'

type Tone = 'neutral' | 'info' | 'success' | 'warning' | 'danger' | 'muted'

export interface StatusPillProps extends Omit<ComponentProps<'span'>, 'children'> {
  /** 后端原始状态字符串。大小写不敏感。 */
  status: string | null | undefined
  /** 显式覆盖：使用业务领域映射时传入对应表 */
  map?: Record<string, { label: string; tone?: Tone }>
  /** 当 status 不在映射表内时使用的回退文案，默认展示 raw */
  fallback?: string
}

const DEFAULT_TONE: Tone = 'neutral'

const TONE_CLASS: Record<Tone, string> = {
  neutral: 'bg-secondary text-secondary-foreground',
  info: 'bg-sky-100 text-sky-700 dark:bg-sky-500/15 dark:text-sky-300',
  success: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300',
  warning: 'bg-amber-100 text-amber-800 dark:bg-amber-500/15 dark:text-amber-300',
  danger: 'bg-red-100 text-red-700 dark:bg-red-500/15 dark:text-red-300',
  muted: 'bg-muted text-muted-foreground',
}

const COMMON_STATUS_MAP: Record<string, { label: string; tone: Tone }> = {
  active: { label: '启用', tone: 'success' },
  inactive: { label: '停用', tone: 'muted' },
  draft: { label: '草稿', tone: 'neutral' },
  submitted: { label: '待审核', tone: 'info' },
  approved: { label: '已审核', tone: 'success' },
  fulfilled: { label: '已执行', tone: 'success' },
  completed: { label: '已完成', tone: 'success' },
  canceled: { label: '已作废', tone: 'danger' },
  cancelled: { label: '已作废', tone: 'danger' },
  rejected: { label: '已驳回', tone: 'danger' },
  running: { label: '进行中', tone: 'info' },
  pending: { label: '待处理', tone: 'warning' },
  done: { label: '已处理', tone: 'success' },
  superseded: { label: '已替代', tone: 'muted' },
  failed: { label: '失败', tone: 'danger' },
}

export function StatusPill({ status, map, fallback, className, ...rest }: StatusPillProps) {
  const raw = (status ?? '').toString().trim()
  const lowered = raw.toLowerCase()
  const entry = (map && map[lowered]) || COMMON_STATUS_MAP[lowered]
  const label = entry?.label ?? (fallback ?? raw) ?? '—'
  const tone: Tone = entry?.tone ?? DEFAULT_TONE

  return (
    <Badge
      variant="ghost"
      data-slot="status-pill"
      data-tone={tone}
      className={cn(TONE_CLASS[tone], 'border border-transparent px-2 py-0.5', className)}
      {...rest}
    >
      {label || '—'}
    </Badge>
  )
}
