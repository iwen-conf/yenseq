import {
  Loader2Icon,
  PencilIcon,
  PlusIcon,
  RefreshCwIcon,
  SaveIcon,
  Trash2Icon,
} from 'lucide-react'
import { useEffect, useMemo, useState, type FormEvent } from 'react'
import { toast } from 'sonner'

import { DateTimeDisplay } from '@/components/display/datetime-display'
import { StatusPill } from '@/components/display/status-pill'
import { DataTable, type DataTableColumn } from '@/components/data-table/data-table'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { getErrorMessage } from '@/lib/api/envelope'
import {
  useWarehouseDeleteMutation,
  useWarehousesQuery,
  useWarehouseSaveMutation,
} from '@/lib/queries/master-data'
import type { MasterDataStatus, Warehouse } from '@/types/api'

interface WarehouseFormState {
  name: string
  remark: string
  status: MasterDataStatus
}

const EMPTY_FORM: WarehouseFormState = {
  name: '',
  remark: '',
  status: 'active',
}

function warehouseToForm(warehouse: Warehouse | null): WarehouseFormState {
  if (!warehouse) return EMPTY_FORM
  return {
    name: warehouse.name,
    remark: warehouse.remark ?? '',
    status: warehouse.status === 'inactive' ? 'inactive' : 'active',
  }
}

export function WarehousesPage() {
  const list = useWarehousesQuery()
  const saveMutation = useWarehouseSaveMutation()
  const deleteMutation = useWarehouseDeleteMutation()
  const [editing, setEditing] = useState<Warehouse | null>(null)
  const [formOpen, setFormOpen] = useState(false)

  const columns = useMemo<DataTableColumn<Warehouse>[]>(
    () => [
      {
        id: 'name',
        header: '仓库名称',
        cell: (row) => <span className="font-medium text-foreground">{row.name}</span>,
      },
      {
        id: 'remark',
        header: '说明',
        cell: (row) =>
          row.remark ? (
            <span className="block max-w-[24rem] truncate" title={row.remark}>
              {row.remark}
            </span>
          ) : (
            <span className="text-muted-foreground">—</span>
          ),
      },
      {
        id: 'status',
        header: '状态',
        cell: (row) => <StatusPill status={row.status} />,
      },
      {
        id: 'updated_at',
        header: '更新时间',
        hideOnMobile: true,
        cell: (row) => <DateTimeDisplay value={row.updated_at} mode="datetime" />,
      },
      {
        id: 'actions',
        header: '操作',
        align: 'right',
        cell: (row) => (
          <div className="flex justify-end gap-1">
            <Button
              size="sm"
              variant="ghost"
              onClick={(event) => {
                event.stopPropagation()
                setEditing(row)
                setFormOpen(true)
              }}
            >
              <PencilIcon className="size-4" aria-hidden="true" />
              编辑
            </Button>
            <Button
              size="sm"
              variant="ghost"
              disabled={deleteMutation.isPending}
              onClick={async (event) => {
                event.stopPropagation()
                if (!window.confirm(`确认删除仓库「${row.name}」？已被业务引用的仓库会被系统拒绝删除。`)) {
                  return
                }
                try {
                  await deleteMutation.mutateAsync(row.id)
                  toast.success('仓库已删除')
                } catch (err) {
                  toast.error(getErrorMessage(err, '删除失败'))
                }
              }}
            >
              <Trash2Icon className="size-4" aria-hidden="true" />
              删除
            </Button>
          </div>
        ),
      },
    ],
    [deleteMutation],
  )

  return (
    <div className="mx-auto flex w-full max-w-screen-2xl flex-col gap-6">
      <PageHeader
        title="仓库设置"
        description="管理仓库信息，支持多仓库的库存隔离、单据与流水。"
        actions={
          <div className="flex flex-wrap gap-2">
            <Button
              variant="outline"
              onClick={() => list.refetch()}
              disabled={list.isFetching}
              aria-label="刷新仓库列表"
            >
              <RefreshCwIcon
                className={list.isFetching ? 'size-4 animate-spin' : 'size-4'}
                aria-hidden="true"
              />
              刷新
            </Button>
            <Button
              onClick={() => {
                setEditing(null)
                setFormOpen(true)
              }}
            >
              <PlusIcon className="size-4" aria-hidden="true" />
              新建仓库
            </Button>
          </div>
        }
      />

      {list.isError ? (
        <ErrorState title="加载失败" error={list.error} onRetry={() => list.refetch()} />
      ) : (
        <DataTable<Warehouse>
          columns={columns}
          data={list.data ?? []}
          rowKey={(row) => row.id}
          loading={list.isLoading}
          empty={<span>还没有仓库数据。</span>}
        />
      )}

      <WarehouseFormDialog
        open={formOpen}
        warehouse={editing}
        saving={saveMutation.isPending}
        onOpenChange={setFormOpen}
        onSubmit={async (values) => {
          try {
            await saveMutation.mutateAsync(editing ? { id: editing.id, payload: values } : { payload: values })
            toast.success(editing ? '仓库已更新' : '仓库已创建')
            setFormOpen(false)
          } catch (err) {
            toast.error(getErrorMessage(err, '保存失败'))
          }
        }}
      />
    </div>
  )
}

interface WarehouseFormDialogProps {
  open: boolean
  warehouse: Warehouse | null
  saving: boolean
  onOpenChange: (open: boolean) => void
  onSubmit: (values: WarehouseFormState) => Promise<void>
}

function WarehouseFormDialog({
  open,
  warehouse,
  saving,
  onOpenChange,
  onSubmit,
}: WarehouseFormDialogProps) {
  const [form, setForm] = useState<WarehouseFormState>(warehouseToForm(warehouse))
  const isEdit = Boolean(warehouse)

  useEffect(() => {
    if (!open) return
    setForm(warehouseToForm(warehouse))
  }, [open, warehouse])

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    await onSubmit({
      name: form.name.trim(),
      remark: form.remark.trim(),
      status: form.status,
    })
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-lg">
        <DialogHeader>
          <DialogTitle>{isEdit ? '编辑仓库' : '新建仓库'}</DialogTitle>
          <DialogDescription>仓库名称必填且唯一，已被业务引用的仓库不能直接删除。</DialogDescription>
        </DialogHeader>
        <form className="space-y-4" onSubmit={handleSubmit}>
          <div className="space-y-2">
            <Label htmlFor="warehouse-name">仓库名称</Label>
            <Input
              id="warehouse-name"
              autoFocus
              required
              value={form.name}
              onChange={(event) => setForm((prev) => ({ ...prev, name: event.target.value }))}
              placeholder="例如：总仓、门店 A 仓"
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="warehouse-status">状态</Label>
            <Select
              value={form.status}
              onValueChange={(value) =>
                setForm((prev) => ({
                  ...prev,
                  status: value === 'inactive' ? 'inactive' : 'active',
                }))
              }
            >
              <SelectTrigger id="warehouse-status">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="active">启用</SelectItem>
                <SelectItem value="inactive">停用</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="warehouse-remark">说明</Label>
            <Textarea
              id="warehouse-remark"
              rows={3}
              value={form.remark}
              onChange={(event) => setForm((prev) => ({ ...prev, remark: event.target.value }))}
              placeholder="可选"
            />
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              取消
            </Button>
            <Button type="submit" disabled={saving || form.name.trim() === ''}>
              {saving ? (
                <Loader2Icon className="size-4 animate-spin" aria-hidden="true" />
              ) : (
                <SaveIcon className="size-4" aria-hidden="true" />
              )}
              保存
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

export default WarehousesPage
