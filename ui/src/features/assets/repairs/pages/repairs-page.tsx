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
import { assetsApi, type AssetRepair } from '@/lib/api/resources/assets'

export function AssetRepairsPage() {
  const [repairs, setRepairs] = useState<AssetRepair[]>([])
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    setLoading(true)
    assetsApi.listRepairs()
      .then(res => setRepairs(res.items || []))
      .catch(console.error)
      .finally(() => setLoading(false))
  }, [])

  return (
    <div className="flex flex-col gap-6 p-6">
      <PageHeader title="维修单" description="资产维修申请单管理" />

      <div className="rounded-md border bg-card">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>单号</TableHead>
              <TableHead>状态</TableHead>
              <TableHead>关联资产</TableHead>
              <TableHead>维修商</TableHead>
              <TableHead>预计费用</TableHead>
              <TableHead>实际费用</TableHead>
              <TableHead>创建时间</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {loading ? (
              <TableRow><TableCell colSpan={7} className="h-24 text-center">加载中...</TableCell></TableRow>
            ) : repairs.length === 0 ? (
              <TableRow><TableCell colSpan={7} className="h-24 text-center">暂无维修申请</TableCell></TableRow>
            ) : (
              repairs.map(repair => (
                <TableRow key={repair.id}>
                  <TableCell>
                    <Link to={`/assets/repairs/${repair.id}`} className="font-medium text-primary hover:underline">
                      {repair.no}
                    </Link>
                  </TableCell>
                  <TableCell><StatusPill status={repair.status} /></TableCell>
                  <TableCell>{repair.asset?.code || '-'}</TableCell>
                  <TableCell>{repair.vendor || '-'}</TableCell>
                  <TableCell>{repair.estimated_cost_cents ? `¥${(repair.estimated_cost_cents/100).toFixed(2)}` : '-'}</TableCell>
                  <TableCell>{repair.actual_cost_cents ? `¥${(repair.actual_cost_cents/100).toFixed(2)}` : '-'}</TableCell>
                  <TableCell>{repair.created_at ? new Date(repair.created_at).toLocaleDateString() : '-'}</TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  )
}
