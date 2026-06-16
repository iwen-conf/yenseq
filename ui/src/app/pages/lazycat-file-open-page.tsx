import { ArchiveRestoreIcon, FileSpreadsheetIcon, FolderOpenIcon } from 'lucide-react'

import { Button } from '@/components/ui/button'
import { Link, useSearchParams } from '@/lib/router'

export default function LazycatFileOpenPage() {
  const [searchParams] = useSearchParams()
  const file = searchParams.get('file') || ''
  const lower = file.toLowerCase()
  const isBackup = lower.endsWith('.zip') || lower.endsWith('.cloudpsi')
  const isWorkbook = lower.endsWith('.csv') || lower.endsWith('.xlsx') || lower.endsWith('.xls')

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-5 p-6">
      <div className="flex items-center gap-3">
        <FolderOpenIcon className="size-6 text-primary" aria-hidden="true" />
        <div>
          <h1 className="text-xl font-semibold">打开懒猫文件</h1>
          <p className="text-sm text-muted-foreground break-all">{file || '未收到文件路径'}</p>
        </div>
      </div>

      <div className="grid gap-3 md:grid-cols-2">
        <div className="rounded-md border border-border p-4">
          <FileSpreadsheetIcon className="mb-3 size-5 text-primary" aria-hidden="true" />
          <h2 className="text-sm font-medium">导入业务表格</h2>
          <p className="mt-1 text-sm text-muted-foreground">商品、供应商和客户导入继续走现有模板校验。</p>
          <Button asChild className="mt-4" variant={isWorkbook ? 'default' : 'outline'}>
            <Link to="/master-data/products">进入主数据</Link>
          </Button>
        </div>

        <div className="rounded-md border border-border p-4">
          <ArchiveRestoreIcon className="mb-3 size-5 text-primary" aria-hidden="true" />
          <h2 className="text-sm font-medium">备份包预检</h2>
          <p className="mt-1 text-sm text-muted-foreground">恢复前先校验归档结构和清单，不会直接覆盖数据。</p>
          <Button asChild className="mt-4" variant={isBackup ? 'default' : 'outline'}>
            <Link to="/settings">进入设置</Link>
          </Button>
        </div>
      </div>
    </div>
  )
}

