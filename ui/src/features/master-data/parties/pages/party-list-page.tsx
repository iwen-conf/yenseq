import { PlusIcon, RefreshCwIcon, SearchIcon, UploadIcon } from 'lucide-react'
import { useMemo, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'

import { DateTimeDisplay } from '@/components/display/datetime-display'
import { StatusPill } from '@/components/display/status-pill'
import { DataTable, type DataTableColumn } from '@/components/data-table/data-table'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { getErrorMessage } from '@/lib/api/envelope'
import { useDebouncedValue } from '@/lib/hooks/use-debounced-value'
import { queryKeys } from '@/lib/queries/keys'
import {
  useCustomersQuery,
  useSuppliersQuery,
} from '@/lib/queries/master-data'
import type { Customer, Supplier } from '@/types/api'

import { PartyFormDialog } from '../components/party-form-dialog'
import { PartyImportDialog } from '../components/party-import-dialog'
import { PARTY_COPY, type PartyKind } from '../schemas/party-schema'

type Party = Supplier | Customer

interface PartyListPageProps {
  kind: PartyKind
}

export function PartyListPage({ kind }: PartyListPageProps) {
  const copy = PARTY_COPY[kind]
  const queryClient = useQueryClient()
  const [keyword, setKeyword] = useState('')
  const debounced = useDebouncedValue(keyword.trim(), 300)
  const [formOpen, setFormOpen] = useState(false)
  const [importOpen, setImportOpen] = useState(false)
  const [editing, setEditing] = useState<Party | null>(null)

  const supplierList = useSuppliersQuery(debounced ? { keyword: debounced } : {}, {
    enabled: kind === 'supplier',
  })
  const customerList = useCustomersQuery(debounced ? { keyword: debounced } : {}, {
    enabled: kind === 'customer',
  })
  const list = kind === 'supplier' ? supplierList : customerList

  const columns = useMemo<DataTableColumn<Party>[]>(
    () => [
      {
        id: 'name',
        header: copy.nameLabel,
        cell: (row) => (
          <div className="space-y-0.5">
            <div className="font-medium text-foreground">{row.name}</div>
            {row.tax_no ? (
              <div className="text-xs text-muted-foreground">税号 {row.tax_no}</div>
            ) : null}
          </div>
        ),
      },
      {
        id: 'contact',
        header: '联系人',
        cell: (row) => (
          <div className="space-y-0.5">
            <div>{row.contact_name || <span className="text-muted-foreground">—</span>}</div>
            {row.phone ? <div className="text-xs text-muted-foreground">{row.phone}</div> : null}
          </div>
        ),
      },
      {
        id: 'email',
        header: '邮箱',
        hideOnMobile: true,
        cell: (row) => row.email || <span className="text-muted-foreground">—</span>,
      },
      {
        id: 'address',
        header: '地址',
        hideOnMobile: true,
        cell: (row) =>
          row.address ? (
            <span className="block max-w-[20rem] truncate" title={row.address}>
              {row.address}
            </span>
          ) : (
            <span className="text-muted-foreground">—</span>
          ),
      },
      {
        id: 'term',
        header: '账期',
        align: 'right',
        hideOnMobile: true,
        cell: (row) => (
          <span className="tabular-nums">
            {row.payment_term_days || 0}
            <span className="ml-1 text-xs text-muted-foreground">天</span>
          </span>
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
          <Button
            size="sm"
            variant="ghost"
            onClick={(event) => {
              event.stopPropagation()
              setEditing(row)
              setFormOpen(true)
            }}
          >
            编辑
          </Button>
        ),
      },
    ],
    [copy.nameLabel],
  )

  const errorMessage = list.isError ? getErrorMessage(list.error, `${copy.entity}列表加载失败`) : null
  const invalidateKey =
    kind === 'supplier' ? queryKeys.suppliers.all : queryKeys.customers.all

  return (
    <div className="mx-auto flex w-full max-w-screen-2xl flex-col gap-6">
      <PageHeader
        title={`${copy.entity}档案`}
        description={`维护${copy.entity}基础信息、联系人、账期与税务字段。`}
        actions={
          <>
            <Button
              variant="outline"
              onClick={() => list.refetch()}
              disabled={list.isFetching}
              aria-label={`刷新${copy.entity}列表`}
            >
              <RefreshCwIcon className={list.isFetching ? 'size-4 animate-spin' : 'size-4'} aria-hidden="true" />
              刷新
            </Button>
            <Button variant="outline" onClick={() => setImportOpen(true)}>
              <UploadIcon className="size-4" aria-hidden="true" />
              批量导入
            </Button>
            <Button
              onClick={() => {
                setEditing(null)
                setFormOpen(true)
              }}
            >
              <PlusIcon className="size-4" aria-hidden="true" />
              {copy.create}
            </Button>
          </>
        }
      />

      <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
        <div className="relative md:w-80">
          <SearchIcon
            className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
            aria-hidden="true"
          />
          <Input
            value={keyword}
            onChange={(event) => setKeyword(event.target.value)}
            placeholder={`搜索${copy.entity}名称 / 联系人`}
            className="pl-9"
          />
        </div>
        <p className="text-xs text-muted-foreground">
          共 <span className="tabular-nums">{list.data?.length ?? 0}</span> 个{copy.entity}
        </p>
      </div>

      {errorMessage ? (
        <ErrorState title="加载失败" error={list.error} onRetry={() => list.refetch()} />
      ) : (
        <DataTable<Party>
          columns={columns}
          data={(list.data as Party[] | undefined) ?? []}
          rowKey={(row) => row.id}
          loading={list.isLoading}
          paginated
          pageSizeOptions={[10, 20, 50]}
          empty={
            <span>
              暂无{copy.entity}。可以点击「{copy.create}」或「批量导入」开始填充。
            </span>
          }
        />
      )}

      <PartyFormDialog
        kind={kind}
        open={formOpen}
        onOpenChange={(open) => {
          setFormOpen(open)
          if (!open) setEditing(null)
        }}
        party={editing}
        onSaved={() => {
          queryClient.invalidateQueries({ queryKey: invalidateKey })
        }}
      />
      <PartyImportDialog kind={kind} open={importOpen} onOpenChange={setImportOpen} />
    </div>
  )
}
