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

import { DataTable, type DataTableColumn } from '@/components/data-table/data-table'
import { DateTimeDisplay } from '@/components/display/datetime-display'
import { StatusPill } from '@/components/display/status-pill'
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
  useStoreDeleteMutation,
  useStoresQuery,
  useStoreSaveMutation,
  useWarehousesQuery,
} from '@/lib/queries/master-data'
import type { MasterDataStatus, Store, StoreWritePayload, Warehouse } from '@/types/api'

interface StoreFormState {
  code: string
  name: string
  warehouse_id: string
  contact: string
  address: string
  timezone: string
  status: MasterDataStatus
}

const EMPTY_FORM: StoreFormState = {
  code: '',
  name: '',
  warehouse_id: '',
  contact: '',
  address: '',
  timezone: 'Asia/Shanghai',
  status: 'active',
}

function storeToForm(store: Store | null, warehouses: Warehouse[]): StoreFormState {
  if (!store) {
    return {
      ...EMPTY_FORM,
      warehouse_id: warehouses[0]?.id ?? '',
    }
  }
  return {
    code: store.code,
    name: store.name,
    warehouse_id: store.warehouse_id,
    contact: store.contact ?? '',
    address: store.address ?? '',
    timezone: store.timezone || 'Asia/Shanghai',
    status: store.status === 'inactive' ? 'inactive' : 'active',
  }
}

export function StoresPage() {
  const list = useStoresQuery({ limit: 500 })
  const warehousesQuery = useWarehousesQuery()
  const saveMutation = useStoreSaveMutation()
  const deleteMutation = useStoreDeleteMutation()
  const warehouses = warehousesQuery.data ?? []
  const [editing, setEditing] = useState<Store | null>(null)
  const [formOpen, setFormOpen] = useState(false)

  const columns = useMemo<DataTableColumn<Store>[]>(
    () => [
      {
        id: 'name',
        header: '门店',
        cell: (row) => (
          <div className="min-w-0">
            <div className="font-medium text-foreground">{row.name}</div>
            <div className="text-xs text-muted-foreground">{row.code}</div>
          </div>
        ),
      },
      {
        id: 'warehouse',
        header: '绑定仓库',
        cell: (row) => row.warehouse_name || row.warehouse_id,
      },
      {
        id: 'contact',
        header: '联系人',
        hideOnMobile: true,
        cell: (row) => row.contact || <span className="text-muted-foreground">—</span>,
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
                if (!window.confirm(`确认删除门店「${row.name}」？已被业务引用的门店会被系统拒绝删除。`)) {
                  return
                }
                try {
                  await deleteMutation.mutateAsync(row.id)
                  toast.success('门店已删除')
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
        title="门店设置"
        description="维护经营门店与绑定仓库，供调货、库存、单据和权限范围引用。"
        actions={
          <div className="flex flex-wrap gap-2">
            <Button
              variant="outline"
              onClick={() => list.refetch()}
              disabled={list.isFetching}
              aria-label="刷新门店列表"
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
              新建门店
            </Button>
          </div>
        }
      />

      {list.isError ? (
        <ErrorState title="加载失败" error={list.error} onRetry={() => list.refetch()} />
      ) : (
        <DataTable<Store>
          columns={columns}
          data={list.data ?? []}
          rowKey={(row) => row.id}
          loading={list.isLoading}
          empty={<span>还没有门店数据。</span>}
        />
      )}

      <StoreFormDialog
        open={formOpen}
        store={editing}
        warehouses={warehouses}
        warehousesLoading={warehousesQuery.isLoading}
        saving={saveMutation.isPending}
        onOpenChange={setFormOpen}
        onSubmit={async (values) => {
          try {
            await saveMutation.mutateAsync(editing ? { id: editing.id, payload: values } : { payload: values })
            toast.success(editing ? '门店已更新' : '门店已创建')
            setFormOpen(false)
          } catch (err) {
            toast.error(getErrorMessage(err, '保存失败'))
          }
        }}
      />
    </div>
  )
}

interface StoreFormDialogProps {
  open: boolean
  store: Store | null
  warehouses: Warehouse[]
  warehousesLoading: boolean
  saving: boolean
  onOpenChange: (open: boolean) => void
  onSubmit: (values: StoreWritePayload) => Promise<void>
}

function StoreFormDialog({
  open,
  store,
  warehouses,
  warehousesLoading,
  saving,
  onOpenChange,
  onSubmit,
}: StoreFormDialogProps) {
  const [form, setForm] = useState<StoreFormState>(storeToForm(store, warehouses))
  const isEdit = Boolean(store)

  useEffect(() => {
    if (!open) return
    setForm(storeToForm(store, warehouses))
  }, [open, store, warehouses])

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    await onSubmit({
      code: form.code.trim(),
      name: form.name.trim(),
      warehouse_id: form.warehouse_id,
      contact: form.contact.trim(),
      address: form.address.trim(),
      timezone: form.timezone.trim() || 'Asia/Shanghai',
      status: form.status,
    })
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-2xl">
        <DialogHeader>
          <DialogTitle>{isEdit ? '编辑门店' : '新建门店'}</DialogTitle>
          <DialogDescription>门店编码必填且唯一，门店需要绑定一个仓库。</DialogDescription>
        </DialogHeader>
        <form className="grid gap-4 md:grid-cols-2" onSubmit={handleSubmit}>
          <div className="space-y-2">
            <Label htmlFor="store-code">门店编码</Label>
            <Input
              id="store-code"
              autoFocus
              required
              value={form.code}
              onChange={(event) => setForm((prev) => ({ ...prev, code: event.target.value }))}
              placeholder="例如：S001"
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="store-name">门店名称</Label>
            <Input
              id="store-name"
              required
              value={form.name}
              onChange={(event) => setForm((prev) => ({ ...prev, name: event.target.value }))}
              placeholder="例如：人民路店"
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="store-warehouse">绑定仓库</Label>
            <Select
              value={form.warehouse_id}
              onValueChange={(value) => setForm((prev) => ({ ...prev, warehouse_id: value }))}
              disabled={warehousesLoading || warehouses.length === 0}
            >
              <SelectTrigger id="store-warehouse">
                <SelectValue placeholder={warehousesLoading ? '加载中' : '选择仓库'} />
              </SelectTrigger>
              <SelectContent>
                {warehouses.map((warehouse) => (
                  <SelectItem key={warehouse.id} value={warehouse.id}>
                    {warehouse.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="store-status">状态</Label>
            <Select
              value={form.status}
              onValueChange={(value) =>
                setForm((prev) => ({
                  ...prev,
                  status: value === 'inactive' ? 'inactive' : 'active',
                }))
              }
            >
              <SelectTrigger id="store-status">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="active">启用</SelectItem>
                <SelectItem value="inactive">停用</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="store-contact">联系人</Label>
            <Input
              id="store-contact"
              value={form.contact}
              onChange={(event) => setForm((prev) => ({ ...prev, contact: event.target.value }))}
              placeholder="可选"
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="store-timezone">时区</Label>
            <Input
              id="store-timezone"
              value={form.timezone}
              onChange={(event) => setForm((prev) => ({ ...prev, timezone: event.target.value }))}
              placeholder="Asia/Shanghai"
            />
          </div>
          <div className="space-y-2 md:col-span-2">
            <Label htmlFor="store-address">地址</Label>
            <Textarea
              id="store-address"
              rows={3}
              value={form.address}
              onChange={(event) => setForm((prev) => ({ ...prev, address: event.target.value }))}
              placeholder="可选"
            />
          </div>
          <DialogFooter className="md:col-span-2">
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              取消
            </Button>
            <Button
              type="submit"
              disabled={saving || form.code.trim() === '' || form.name.trim() === '' || !form.warehouse_id}
            >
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

export default StoresPage
