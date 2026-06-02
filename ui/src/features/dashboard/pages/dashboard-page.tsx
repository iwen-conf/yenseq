import * as React from 'react'
import { useState, useMemo, lazy, Suspense } from 'react'
import { 
  useBISales, 
  useBIPurchase, 
  useBIInventory, 
  useUserScope,
  useDashboardOverview,
  useDashboardAlerts
} from '../hooks/use-bi'
import { PageHeader } from '@/components/layout/page-header'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { ChartCard } from '../components/chart-card'
import { format, subDays, startOfDay, endOfDay } from 'date-fns'
import { 
  TrendingUpIcon, 
  ShoppingBagIcon, 
  PackageIcon, 
  AlertTriangleIcon,
} from 'lucide-react'
import type { BIDimension, BIBucket, DashboardAlert, DashboardHotProduct } from '../types'

// Lazy load charts to keep recharts out of main bundle
const BILineChart = lazy(() => import('../components/charts/bi-line-chart'))
const BIBarChart = lazy(() => import('../components/charts/bi-bar-chart'))
const BIPieChart = lazy(() => import('../components/charts/bi-pie-chart'))

export function DashboardPage() {
  const [dimension, setDimension] = useState<BIDimension>('time')
  const [bucket, setBucket] = useState<BIBucket>('day')
  const [dateRange, setDateRange] = useState<{ from: Date; to: Date }>({
    from: startOfDay(subDays(new Date(), 30)),
    to: endOfDay(new Date()),
  })

  const queryParams = useMemo(() => {
    const p: { group_by: BIDimension; from: string; to: string; bucket?: BIBucket } = {
      group_by: dimension,
      from: format(dateRange.from, 'yyyy-MM-dd'),
      to: format(dateRange.to, 'yyyy-MM-dd'),
    }
    if (dimension === 'time') {
      p.bucket = bucket
    }
    return p
  }, [dimension, bucket, dateRange])

  const salesQuery = useBISales(queryParams)
  const purchaseQuery = useBIPurchase(queryParams)
  const inventoryQuery = useBIInventory({
    group_by: dimension === 'time' ? 'category' : dimension,
    from: queryParams.from,
    to: queryParams.to
  })
  
  const overviewQuery = useDashboardOverview()
  const alertsQuery = useDashboardAlerts(5)
  const scopeQuery = useUserScope()

  const handleDrillDown = () => {
    if (dimension === 'region') {
      setDimension('store')
    } else if (dimension === 'category') {
      setDimension('product')
    }
  }

  const metrics = overviewQuery.data?.metrics

  return (
    <div className="flex flex-col gap-6 p-6">
      <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-4">
        <PageHeader 
          title="经营看板" 
          description="多维分析销售、采购与库存动态" 
        />
        
        <div className="flex flex-wrap items-center gap-2">
            <Button 
              variant={format(dateRange.from, 'yyyy-MM-dd') === format(startOfDay(subDays(new Date(), 7)), 'yyyy-MM-dd') ? 'default' : 'outline'}
              size="sm"
              onClick={() => setDateRange({ from: startOfDay(subDays(new Date(), 7)), to: endOfDay(new Date()) })}
            >
              近7天
            </Button>
            <Button 
              variant={format(dateRange.from, 'yyyy-MM-dd') === format(startOfDay(subDays(new Date(), 30)), 'yyyy-MM-dd') ? 'default' : 'outline'}
              size="sm"
              onClick={() => setDateRange({ from: startOfDay(subDays(new Date(), 30)), to: endOfDay(new Date()) })}
            >
              近30天
            </Button>
            <Button 
              variant={format(dateRange.from, 'yyyy-MM-dd') === format(startOfDay(subDays(new Date(), 90)), 'yyyy-MM-dd') ? 'default' : 'outline'}
              size="sm"
              onClick={() => setDateRange({ from: startOfDay(subDays(new Date(), 90)), to: endOfDay(new Date()) })}
            >
              近90天
            </Button>
        </div>
      </div>

      {/* Legacy Overview Metrics */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <MetricCard 
          title="近30天销售" 
          value={metrics ? `¥${(metrics.sales_amount_30d_cents / 100).toLocaleString()}` : '...'} 
          icon={<TrendingUpIcon className="size-4 text-emerald-500" />}
        />
        <MetricCard 
          title="近30天采购" 
          value={metrics ? `¥${(metrics.purchase_amount_30d_cents / 100).toLocaleString()}` : '...'} 
          icon={<ShoppingBagIcon className="size-4 text-blue-500" />}
        />
        <MetricCard 
          title="库存 SKU" 
          value={metrics ? metrics.inventory_sku_count : '...'} 
          icon={<PackageIcon className="size-4 text-orange-500" />}
        />
        <MetricCard 
          title="待审核单据" 
          value={metrics ? metrics.pending_review_count : '...'} 
          icon={<AlertTriangleIcon className="size-4 text-red-500" />}
        />
      </div>

      {/* BI Controls */}
      <div className="flex flex-wrap items-center gap-6 border-y py-4 bg-muted/20 px-4 rounded-xl">
        <div className="flex flex-col gap-1.5">
          <label className="text-xs text-muted-foreground font-medium uppercase tracking-wider">统计维度</label>
          <Select value={dimension} onValueChange={(v) => setDimension(v as BIDimension)}>
            <SelectTrigger className="w-[180px] h-10 bg-background">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="time">时间趋势</SelectItem>
              <SelectItem value="store">按门店</SelectItem>
              <SelectItem value="region">按区域</SelectItem>
              <SelectItem value="category">按类目</SelectItem>
              <SelectItem value="product">按商品</SelectItem>
              {dimension === 'customer' || dimension === 'supplier' ? (
                 <SelectItem value={dimension}>{dimension === 'customer' ? '按客户' : '按供应商'}</SelectItem>
              ) : null}
            </SelectContent>
          </Select>
        </div>

        {dimension === 'time' && (
          <div className="flex flex-col gap-1.5">
            <label className="text-xs text-muted-foreground font-medium uppercase tracking-wider">时间粒度</label>
            <Tabs value={bucket} onValueChange={(v) => setBucket(v as BIBucket)} className="h-10">
              <TabsList className="bg-background border">
                <TabsTrigger value="day">日</TabsTrigger>
                <TabsTrigger value="week">周</TabsTrigger>
                <TabsTrigger value="month">月</TabsTrigger>
              </TabsList>
            </Tabs>
          </div>
        )}

        <div className="ml-auto flex flex-col gap-1.5">
           <label className="text-xs text-muted-foreground font-medium uppercase tracking-wider">作用域范围</label>
           <div className="h-10 flex items-center px-3 rounded-md border bg-muted/40 text-sm font-medium">
             {scopeQuery.data?.mode === 'global' ? '全渠道 (Global)' : `受限范围 (${scopeQuery.data?.stores?.length || 0} 门店)`}
           </div>
        </div>
      </div>

      {/* BI Charts */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <ChartCard 
          title="销售分析" 
          loading={salesQuery.isLoading} 
          error={salesQuery.error as Error}
        >
          <Suspense fallback={<div className="h-full w-full animate-pulse bg-muted rounded-lg" />}>
            {dimension === 'time' ? (
              <BILineChart data={salesQuery.data?.series || []} />
            ) : (
              <BIBarChart data={salesQuery.data?.series || []} onPointClick={handleDrillDown} />
            )}
          </Suspense>
        </ChartCard>

        <ChartCard 
          title="采购分析" 
          loading={purchaseQuery.isLoading} 
          error={purchaseQuery.error as Error}
        >
          <Suspense fallback={<div className="h-full w-full animate-pulse bg-muted rounded-lg" />}>
            {dimension === 'time' ? (
              <BILineChart data={purchaseQuery.data?.series || []} />
            ) : (
              <BIPieChart data={purchaseQuery.data?.series || []} />
            )}
          </Suspense>
        </ChartCard>

        <ChartCard 
          title="库存分布" 
          loading={inventoryQuery.isLoading} 
          error={inventoryQuery.error as Error}
          className="lg:col-span-2"
        >
          <Suspense fallback={<div className="h-full w-full animate-pulse bg-muted rounded-lg" />}>
             <BIBarChart data={inventoryQuery.data?.series || []} />
          </Suspense>
        </ChartCard>
      </div>
      
      {/* Alerts & Recent Activity */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <Card className="lg:col-span-1">
              <CardHeader>
                  <CardTitle className="text-sm font-medium">异常预警</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                  {(alertsQuery.data?.items && alertsQuery.data.items.length > 0) ? alertsQuery.data.items.map((alert: DashboardAlert, i: number) => (
                      <div key={i} className="flex items-start gap-3 text-sm p-3 rounded-lg bg-muted/30">
                          <AlertTriangleIcon className={`size-4 mt-0.5 ${alert.severity === 'warning' ? 'text-orange-500' : 'text-blue-500'}`} />
                          <div className="flex flex-col">
                              <span className="font-medium text-xs">{alert.title}</span>
                              <span className="text-[10px] text-muted-foreground line-clamp-2">{alert.message}</span>
                          </div>
                      </div>
                  )) : <div className="text-xs text-muted-foreground text-center py-8">暂无预警</div>}
              </CardContent>
          </Card>

          <Card className="lg:col-span-2">
              <CardHeader>
                  <CardTitle className="text-sm font-medium">近 30 天热销商品 (Top 5)</CardTitle>
              </CardHeader>
              <CardContent>
                  <div className="space-y-4">
                      {(overviewQuery.data?.hot_products && overviewQuery.data.hot_products.length > 0) ? overviewQuery.data.hot_products.map((p: DashboardHotProduct, i: number) => (
                          <div key={i} className="flex items-center justify-between border-b pb-4 last:border-0 last:pb-0">
                              <div className="flex flex-col">
                                  <span className="text-sm font-medium">{p.product_name}</span>
                                  <span className="text-xs text-muted-foreground">销量: {p.sold_qty}</span>
                              </div>
                              <div className="text-right flex flex-col">
                                  <span className="text-sm font-bold">¥{(p.sales_amount_cents / 100).toLocaleString()}</span>
                                  <span className="text-xs text-emerald-600 font-medium">毛利 ¥{(p.gross_profit_cents / 100).toLocaleString()}</span>
                              </div>
                          </div>
                      )) : <div className="text-xs text-muted-foreground text-center py-8">暂无数据</div>}
                  </div>
              </CardContent>
          </Card>
      </div>
    </div>
  )
}

function MetricCard({ title, value, icon }: { title: string; value: string | number; icon: React.ReactNode }) {
    return (
        <Card>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                <CardTitle className="text-xs font-medium text-muted-foreground uppercase tracking-wider">{title}</CardTitle>
                {icon}
            </CardHeader>
            <CardContent>
                <div className="text-2xl font-bold tracking-tight">{value}</div>
            </CardContent>
        </Card>
    )
}

export default DashboardPage
