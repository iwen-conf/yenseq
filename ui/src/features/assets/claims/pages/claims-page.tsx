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
import { assetsApi, type AssetClaim } from '@/lib/api/resources/assets'

export function AssetClaimsPage() {
  const [claims, setClaims] = useState<AssetClaim[]>([])
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    setLoading(true)
    assetsApi.listClaims()
      .then(res => setClaims(res.items || []))
      .catch(console.error)
      .finally(() => setLoading(false))
  }, [])

  return (
    <div className="flex flex-col gap-6 p-6">
      <PageHeader title="领用申请" description="资产领用申请单管理" />

      <div className="rounded-md border bg-card">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>单号</TableHead>
              <TableHead>状态</TableHead>
              <TableHead>关联资产条码</TableHead>
              <TableHead>申请用途</TableHead>
              <TableHead>预计归还日期</TableHead>
              <TableHead>创建时间</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {loading ? (
              <TableRow><TableCell colSpan={6} className="h-24 text-center">加载中...</TableCell></TableRow>
            ) : claims.length === 0 ? (
              <TableRow><TableCell colSpan={6} className="h-24 text-center">暂无领用申请</TableCell></TableRow>
            ) : (
              claims.map(claim => (
                <TableRow key={claim.id}>
                  <TableCell>
                    <Link to={`/assets/claims/${claim.id}`} className="font-medium text-primary hover:underline">
                      {claim.no}
                    </Link>
                  </TableCell>
                  <TableCell><StatusPill status={claim.status} /></TableCell>
                  <TableCell>{claim.asset?.code || '-'}</TableCell>
                  <TableCell>{claim.purpose || '-'}</TableCell>
                  <TableCell>{claim.expected_return_date || '-'}</TableCell>
                  <TableCell>{claim.created_at ? new Date(claim.created_at).toLocaleDateString() : '-'}</TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  )
}
