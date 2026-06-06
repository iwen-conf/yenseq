import { AlertCircleIcon, DownloadIcon, FileSpreadsheetIcon, Loader2Icon, UploadCloudIcon } from 'lucide-react'
import { useRef, useState, type ChangeEvent } from 'react'
import { toast } from 'sonner'

import { StatusPill } from '@/components/display/status-pill'
import { LazycatFilePickerButton } from '@/components/shared/LazycatFilePicker'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { ScrollArea } from '@/components/ui/scroll-area'
import { getErrorMessage } from '@/lib/api/envelope'
import { customersApi, suppliersApi } from '@/lib/api/resources/master-data'
import {
  useCustomerImportMutation,
  useSupplierImportMutation,
} from '@/lib/queries/master-data'
import type { ImportSummary } from '@/types/api'

import { PARTY_COPY, type PartyKind } from '../schemas/party-schema'

const IMPORT_STATUS_MAP = {
  created: { label: '新增', tone: 'success' as const },
  updated: { label: '更新', tone: 'info' as const },
  failed: { label: '失败', tone: 'danger' as const },
  skipped: { label: '跳过', tone: 'muted' as const },
}

const IMPORT_ACCEPT = '.csv,.xlsx,application/vnd.ms-excel,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
const IMPORT_EXTENSIONS = '.csv,.xlsx'

interface PartyImportDialogProps {
  kind: PartyKind
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function PartyImportDialog({ kind, open, onOpenChange }: PartyImportDialogProps) {
  const copy = PARTY_COPY[kind]
  const fileInputRef = useRef<HTMLInputElement | null>(null)
  const [fileName, setFileName] = useState<string>('')
  const [summary, setSummary] = useState<ImportSummary | null>(null)
  const supplierImport = useSupplierImportMutation()
  const customerImport = useCustomerImportMutation()
  const importMutation = kind === 'supplier' ? supplierImport : customerImport
  const downloadFn = kind === 'supplier' ? suppliersApi.downloadTemplate : customersApi.downloadTemplate
  const [templateLoading, setTemplateLoading] = useState(false)

  const reset = () => {
    setFileName('')
    setSummary(null)
    importMutation.reset()
    if (fileInputRef.current) fileInputRef.current.value = ''
  }

  const handleOpenChange = (next: boolean) => {
    if (!next) reset()
    onOpenChange(next)
  }

  const handlePick = () => fileInputRef.current?.click()

  const uploadFile = async (file: File | undefined) => {
    if (!file) return
    setFileName(file.name)
    try {
      const result = await importMutation.mutateAsync(file)
      setSummary(result)
      toast.success(`${copy.entity}导入完成：新增 ${result.created_count}，更新 ${result.updated_count}，失败 ${result.failed_count}`)
    } catch {
      setSummary(null)
    } finally {
      if (fileInputRef.current) fileInputRef.current.value = ''
    }
  }

  const handleFile = async (event: ChangeEvent<HTMLInputElement>) => {
    await uploadFile(event.target.files?.[0])
  }

  const handleLazycatFiles = (files: File[]) => {
    void uploadFile(files[0])
  }

  const downloadTemplate = async () => {
    setTemplateLoading(true)
    try {
      await downloadFn()
    } catch (err) {
      toast.error(getErrorMessage(err, '模板下载失败'))
    } finally {
      setTemplateLoading(false)
    }
  }

  const serverError =
    importMutation.isError && !importMutation.isPending
      ? getErrorMessage(importMutation.error, '导入失败，请检查文件')
      : null

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="max-w-2xl">
        <DialogHeader>
          <DialogTitle>批量导入{copy.entity}</DialogTitle>
          <DialogDescription>
            支持 .csv 与 .xlsx；以名称作为唯一性键，重名记录将更新而非新增。
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-3">
          <div className="flex flex-col items-stretch gap-3 rounded-md border border-dashed border-border px-4 py-6 text-center md:flex-row md:items-center md:justify-between md:text-left">
            <div className="space-y-1">
              <div className="flex items-center justify-center gap-2 text-sm font-medium md:justify-start">
                <UploadCloudIcon className="size-4" aria-hidden="true" />
                选择文件后立即上传
              </div>
              <p className="text-xs text-muted-foreground">
                {fileName ? `当前文件：${fileName}` : '尚未选择文件'}
              </p>
            </div>
            <div className="flex flex-wrap items-center justify-center gap-2 md:justify-end">
              <Button type="button" variant="outline" onClick={downloadTemplate} disabled={templateLoading}>
                {templateLoading ? (
                  <Loader2Icon className="size-4 animate-spin" aria-hidden="true" />
                ) : (
                  <DownloadIcon className="size-4" aria-hidden="true" />
                )}
                下载模板
              </Button>
              <LazycatFilePickerButton
                title={`从懒猫网盘选择${copy.entity}导入文件`}
                accept={IMPORT_ACCEPT}
                extname={IMPORT_EXTENSIONS}
                confirmButtonTitle="上传导入"
                onFilesSelected={handleLazycatFiles}
                disabled={importMutation.isPending}
                buttonLabel="懒猫网盘"
              />
              <Button type="button" onClick={handlePick} disabled={importMutation.isPending}>
                {importMutation.isPending ? (
                  <span className="inline-flex items-center gap-1">
                    <Loader2Icon className="size-4 animate-spin" aria-hidden="true" />
                    上传中
                  </span>
                ) : (
                  '本地文件'
                )}
              </Button>
              <input
                ref={fileInputRef}
                type="file"
                accept={IMPORT_ACCEPT}
                className="hidden"
                onChange={handleFile}
              />
            </div>
          </div>

          {serverError ? (
            <div
              role="alert"
              className="flex items-start gap-2 rounded-md border border-destructive/40 bg-destructive/5 px-3 py-2 text-sm text-destructive"
            >
              <AlertCircleIcon className="mt-0.5 size-4" aria-hidden="true" />
              <span>{serverError}</span>
            </div>
          ) : null}

          {summary ? (
            <div className="space-y-3 rounded-md border border-border bg-muted/30 p-3">
              <div className="grid grid-cols-2 gap-2 text-xs md:grid-cols-4">
                <SummaryStat label="总行数" value={summary.total_rows} tone="neutral" />
                <SummaryStat label="新增" value={summary.created_count} tone="success" />
                <SummaryStat label="更新" value={summary.updated_count} tone="info" />
                <SummaryStat label="失败" value={summary.failed_count} tone="danger" />
              </div>
              <ScrollArea className="max-h-60 rounded-md border border-border bg-background">
                <table className="w-full text-xs">
                  <thead className="sticky top-0 bg-muted/40">
                    <tr>
                      <th className="px-2 py-1 text-left">行号</th>
                      <th className="px-2 py-1 text-left">动作</th>
                      <th className="px-2 py-1 text-left">名称</th>
                      <th className="px-2 py-1 text-left">说明</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-border">
                    {summary.items.map((item) => (
                      <tr key={`${item.row_no}-${item.action}`}>
                        <td className="px-2 py-1 tabular-nums">{item.row_no}</td>
                        <td className="px-2 py-1">
                          <StatusPill
                            status={item.action}
                            map={{
                              created: IMPORT_STATUS_MAP.created,
                              updated: IMPORT_STATUS_MAP.updated,
                              failed: IMPORT_STATUS_MAP.failed,
                              skipped: IMPORT_STATUS_MAP.skipped,
                            }}
                          />
                        </td>
                        <td className="px-2 py-1">{item.name || '—'}</td>
                        <td className="px-2 py-1 text-muted-foreground">{item.message}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </ScrollArea>
            </div>
          ) : (
            <p className="flex items-center gap-2 text-xs text-muted-foreground">
              <FileSpreadsheetIcon className="size-4" aria-hidden="true" />
              上传后将展示每一行的执行结果，可据此修复失败项后再次导入。
            </p>
          )}
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => handleOpenChange(false)}>
            关闭
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

function SummaryStat({
  label,
  value,
  tone,
}: {
  label: string
  value: number
  tone: 'neutral' | 'success' | 'info' | 'danger'
}) {
  const toneClass = {
    neutral: 'text-foreground',
    success: 'text-emerald-600',
    info: 'text-sky-600',
    danger: 'text-destructive',
  }[tone]
  return (
    <div className="rounded-md border border-border bg-card px-3 py-2">
      <div className="text-muted-foreground">{label}</div>
      <div className={`text-lg font-semibold tabular-nums ${toneClass}`}>{value}</div>
    </div>
  )
}
