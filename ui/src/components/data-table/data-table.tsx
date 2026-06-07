import { useEffect, useMemo, useState, type ReactNode } from 'react'

import { EmptyState } from '@/components/feedback/empty-state'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { cn } from '@/lib/utils/cn'

export type DataTableAlign = 'left' | 'center' | 'right'

export interface DataTableColumn<T> {
  /** 列 ID，作为 React key，也是列宽持久化的键 */
  id: string
  /** 表头文案 */
  header: ReactNode
  /** 行渲染 */
  cell: (row: T, rowIndex: number) => ReactNode
  align?: DataTableAlign
  /** 表头 + 单元格 css */
  className?: string
  /** 单元格 css */
  cellClassName?: string
  /** 表头是否只在 md+ 显示（响应式简化） */
  hideOnMobile?: boolean
}

export type DataTableDensity = 'compact' | 'normal'

export interface DataTableProps<T> {
  columns: DataTableColumn<T>[]
  data: T[]
  /** 行唯一 key */
  rowKey: (row: T, index: number) => string
  /** 加载中显示骨架；优先级高于空态 */
  loading?: boolean
  /** 避免路由切换或快速请求时短暂露出空态 */
  emptyStateDelayMs?: number
  /** 自定义空态 */
  empty?: ReactNode
  /** 是否启用客户端分页，未传则为 false */
  paginated?: boolean
  /** 默认每页条数 */
  pageSize?: number
  /** 可选页大小 */
  pageSizeOptions?: number[]
  /** 默认密度 */
  density?: DataTableDensity
  /** 行点击 */
  onRowClick?: (row: T, index: number) => void
  /** 当前选中的行 key，配合 onRowClick 高亮 */
  selectedKey?: string
  className?: string
}

const DEFAULT_PAGE_SIZE_OPTIONS = [10, 20, 50]
const DENSITY_PADDING: Record<DataTableDensity, string> = {
  compact: 'py-1.5',
  normal: 'py-3',
}

const DEFAULT_EMPTY_STATE_DELAY_MS = 160

function alignToClass(align?: DataTableAlign): string | undefined {
  if (align === 'right') return 'text-right'
  if (align === 'center') return 'text-center'
  return undefined
}

export function DataTable<T>({
  columns,
  data,
  rowKey,
  loading = false,
  emptyStateDelayMs = DEFAULT_EMPTY_STATE_DELAY_MS,
  empty,
  paginated = false,
  pageSize: pageSizeProp,
  pageSizeOptions = DEFAULT_PAGE_SIZE_OPTIONS,
  density = 'normal',
  onRowClick,
  selectedKey,
  className,
}: DataTableProps<T>) {
  const initialSize = pageSizeProp ?? pageSizeOptions[0] ?? 20
  const [pageSize, setPageSize] = useState<number>(initialSize)
  const [pageIndex, setPageIndex] = useState(0)
  const [internalDensity, setInternalDensity] = useState<DataTableDensity>(density)
  const [emptyStateReady, setEmptyStateReady] = useState(false)

  useEffect(() => {
    setPageIndex(0)
  }, [data.length, pageSize])

  useEffect(() => {
    if (loading || data.length > 0) {
      setEmptyStateReady(false)
      return
    }

    if (emptyStateDelayMs <= 0) {
      setEmptyStateReady(true)
      return
    }

    const timer = window.setTimeout(() => setEmptyStateReady(true), emptyStateDelayMs)
    return () => window.clearTimeout(timer)
  }, [data.length, emptyStateDelayMs, loading])

  const totalPages = paginated ? Math.max(1, Math.ceil(data.length / pageSize)) : 1
  const currentPage = Math.min(pageIndex, totalPages - 1)
  const pageData = useMemo(() => {
    if (!paginated) return data
    const start = currentPage * pageSize
    return data.slice(start, start + pageSize)
  }, [currentPage, data, pageSize, paginated])

  const padding = DENSITY_PADDING[internalDensity]
  const emptyStatePending = !loading && pageData.length === 0 && !emptyStateReady
  const showLoading = loading || emptyStatePending

  return (
    <div data-slot="data-table" className={cn('space-y-3', className)}>
      <div className="flex items-center justify-end gap-2 text-xs text-muted-foreground">
        <span>密度</span>
        <div className="inline-flex overflow-hidden rounded-md border border-border">
          {(['compact', 'normal'] as const).map((value) => (
            <button
              key={value}
              type="button"
              data-active={internalDensity === value || undefined}
              onClick={() => setInternalDensity(value)}
              className={cn(
                'px-2 py-1 text-xs transition-colors',
                internalDensity === value
                  ? 'bg-primary text-primary-foreground'
                  : 'bg-background hover:bg-muted',
              )}
            >
              {value === 'compact' ? '紧凑' : '舒适'}
            </button>
          ))}
        </div>
      </div>

      <div className="rounded-lg border border-border bg-card">
        <Table>
          <TableHeader className="bg-muted/40">
            <TableRow>
              {columns.map((column) => (
                <TableHead
                  key={column.id}
                  className={cn(
                    alignToClass(column.align),
                    column.hideOnMobile && 'hidden md:table-cell',
                    column.className,
                  )}
                >
                  {column.header}
                </TableHead>
              ))}
            </TableRow>
          </TableHeader>
          <TableBody>
            {showLoading ? (
              renderSkeleton(columns, padding, pageSize)
            ) : pageData.length === 0 ? (
              <TableRow>
                <TableCell
                  colSpan={columns.length}
                  className={cn(padding, 'text-center text-muted-foreground')}
                >
                  {empty ?? <EmptyState title="暂无数据" description="还没有记录，先去新建一条吧。" />}
                </TableCell>
              </TableRow>
            ) : (
              pageData.map((row, rowIndex) => {
                const key = rowKey(row, currentPage * pageSize + rowIndex)
                const isSelected = selectedKey && selectedKey === key
                return (
                  <TableRow
                    key={key}
                    data-state={isSelected ? 'selected' : undefined}
                    onClick={onRowClick ? () => onRowClick(row, currentPage * pageSize + rowIndex) : undefined}
                    className={cn(onRowClick && 'cursor-pointer')}
                  >
                    {columns.map((column) => (
                      <TableCell
                        key={column.id}
                        className={cn(
                          padding,
                          alignToClass(column.align),
                          column.hideOnMobile && 'hidden md:table-cell',
                          column.cellClassName ?? column.className,
                        )}
                      >
                        {column.cell(row, currentPage * pageSize + rowIndex)}
                      </TableCell>
                    ))}
                  </TableRow>
                )
              })
            )}
          </TableBody>
        </Table>
      </div>

      {paginated ? (
        <div className="flex flex-col items-stretch gap-2 text-xs text-muted-foreground md:flex-row md:items-center md:justify-between">
          <div>
            共 <span className="tabular-nums">{data.length}</span> 条
          </div>
          <div className="flex items-center gap-2">
            <span>每页</span>
            <Select value={String(pageSize)} onValueChange={(value) => setPageSize(Number(value))}>
              <SelectTrigger size="sm" className="w-[88px]">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {pageSizeOptions.map((option) => (
                  <SelectItem key={option} value={String(option)}>
                    {option}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={currentPage <= 0}
              onClick={() => setPageIndex((prev) => Math.max(0, prev - 1))}
            >
              上一页
            </Button>
            <span className="tabular-nums">
              {currentPage + 1} / {totalPages}
            </span>
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={currentPage >= totalPages - 1}
              onClick={() => setPageIndex((prev) => Math.min(totalPages - 1, prev + 1))}
            >
              下一页
            </Button>
          </div>
        </div>
      ) : null}
    </div>
  )
}

function renderSkeleton<T>(columns: DataTableColumn<T>[], padding: string, rows: number) {
  return Array.from({ length: rows }).map((_, rowIndex) => (
    <TableRow key={`skeleton-${rowIndex}`}>
      {columns.map((column) => (
        <TableCell
          key={column.id}
          className={cn(padding, column.hideOnMobile && 'hidden md:table-cell')}
        >
          <Skeleton className="h-4 w-full" />
        </TableCell>
      ))}
    </TableRow>
  ))
}
