import { useEffect, useState } from 'react'
import { Link } from '@/lib/router'
import { StatusPill } from '@/components/display/status-pill'
import { PageHeader } from '@/components/layout/page-header'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { assetsApi, type AssetScrap } from '@/lib/api/resources/assets'

export function AssetScrapsPage() {
  const [scraps, setScraps] = useState<AssetScrap[]>([])
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    setLoading(true)
    assetsApi.listScraps()
      .then(res => setScraps(res.items || []))
      .catch(console.error)
      .finally(() => setLoading(false))
  }, [])

  return (
    <div className="flex flex-col gap-6 p-6">
      <PageHeader title="报废单" description="资产报废申请单管理" />

      <div className="rounded-md border bg-card">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>单号</TableHead>
              <TableHead>状态</TableHead>
              <TableHead>关联资产</TableHead>
              <TableHead>报废原因</TableHead>
              <TableHead>残值预期</TableHead>
              <TableHead>创建时间</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {loading ? (
              <TableRow><TableCell colSpan={6} className="h-24 text-center">加载中...</TableCell></TableRow>
            ) : scraps.length === 0 ? (
              <TableRow><TableCell colSpan={6} className="h-24 text-center">暂无报废申请</TableCell></TableRow>
            ) : (
              scraps.map(scrap => (
                <TableRow key={scrap.id}>
                  <TableCell>
                    <Link to={`/assets/scraps/${scrap.id}`} className="font-medium text-primary hover:underline">
                      {scrap.no}
                    </Link>
                  </TableCell>
                  <TableCell><StatusPill status={scrap.status} /></TableCell>
                  <TableCell>{scrap.asset?.code || '-'}</TableCell>
                  <TableCell>{scrap.reason || '-'}</TableCell>
                  <TableCell>{scrap.residual_value_cents ? `¥${(scrap.residual_value_cents/100).toFixed(2)}` : '-'}</TableCell>
                  <TableCell>{scrap.created_at ? new Date(scrap.created_at).toLocaleDateString() : '-'}</TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  )
}
