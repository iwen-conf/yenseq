import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { PlusIcon } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/layout/page-header'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { assetsApi, type Asset } from '@/lib/api/resources/assets'
import { AssetStatusBadge } from '../../components/AssetStatusBadge'
import { CategoryTreePicker } from '../../components/CategoryTreePicker'
import { BarcodeLookupInput } from '../../components/BarcodeLookupInput'
import { useAuthStore } from '@/lib/stores/auth-store'
import { canEditAssetBaseInfo } from '../../gating'

export function AssetRegistryPage() {
  const [assets, setAssets] = useState<Asset[]>([])
  const [loading, setLoading] = useState(false)
  const [categoryId, setCategoryId] = useState<string>()
  const me = useAuthStore(s => s.me)

  useEffect(() => {
    setLoading(true)
    assetsApi.listAssets({ category_id: categoryId })
      .then(res => setAssets(res.items || []))
      .catch(console.error)
      .finally(() => setLoading(false))
  }, [categoryId])

  return (
    <div className="flex flex-col gap-6 p-6">
      <PageHeader 
        title="资产台账" 
        description="管理固定资产"
      >
        <div className="flex gap-2">
          {canEditAssetBaseInfo(me) && (
            <Button asChild>
              <Link to="/assets/registry/new">
                <PlusIcon className="mr-2 h-4 w-4" />
                登记资产
              </Link>
            </Button>
          )}
        </div>
      </PageHeader>

      <div className="flex flex-col sm:flex-row gap-4">
        <div className="w-full sm:w-64">
          <CategoryTreePicker 
            value={categoryId}
            onChange={setCategoryId}
            placeholder="筛选类目..."
          />
        </div>
        <div className="flex-1">
          <BarcodeLookupInput />
        </div>
      </div>

      <div className="rounded-md border bg-card">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>资产条码</TableHead>
              <TableHead>名称</TableHead>
              <TableHead>类目</TableHead>
              <TableHead>状态</TableHead>
              <TableHead>当前持有人</TableHead>
              <TableHead>所在门店</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {loading ? (
              <TableRow>
                <TableCell colSpan={6} className="h-24 text-center">加载中...</TableCell>
              </TableRow>
            ) : assets.length === 0 ? (
              <TableRow>
                <TableCell colSpan={6} className="h-24 text-center">暂无资产记录</TableCell>
              </TableRow>
            ) : (
              assets.map((asset) => (
                <TableRow key={asset.id}>
                  <TableCell>
                    <Link to={`/assets/registry/${asset.id}`} className="font-medium text-primary hover:underline">
                      {asset.code}
                    </Link>
                  </TableCell>
                  <TableCell>{asset.name}</TableCell>
                  <TableCell>{asset.category?.path}</TableCell>
                  <TableCell>
                    <AssetStatusBadge status={asset.status} />
                  </TableCell>
                  <TableCell>{asset.holder?.name || '-'}</TableCell>
                  <TableCell>{asset.store?.name || '-'}</TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  )
}
