import * as React from 'react'
import { useState, useMemo, lazy, Suspense } from 'react'
import { 
  useBISales, 
  useBIPurchase, 
  useBIInventory, 
  useUserScope,
  useDashboardOverview,
  useDashboardAlerts,
  useDashboardFreightSummary,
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
import type { BIDimension, BIBucket, BISeriesPoint, DashboardAlert, DashboardHotProduct, FreightSummaryRow } from '../types'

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

  const purchaseDimension = dimension === 'customer' ? 'supplier' : dimension
  const inventoryDimension = dimension === 'time' || dimension === 'supplier' || dimension === 'customer' ? 'category' : dimension

  const salesQuery = useBISales(queryParams)
  const purchaseQuery = useBIPurchase({ ...queryParams, group_by: purchaseDimension })
  const inventoryQuery = useBIInventory({
    group_by: inventoryDimension,
    from: queryParams.from,
    to: queryParams.to
  })
  const productCategoryQuery = useBISales({ group_by: 'category', from: queryParams.from, to: queryParams.to })
  const operationsStoreQuery = useBISales({ group_by: 'store', from: queryParams.from, to: queryParams.to })
  const supplySupplierQuery = useBIPurchase({ group_by: 'supplier', from: queryParams.from, to: queryParams.to })
  const supplyFreightQuery = useDashboardFreightSummary()
  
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
              <SelectItem value="supplier">按供应商</SelectItem>
              <SelectItem value="customer">按客户</SelectItem>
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

      <RoleInsightPanels
        productItems={productCategoryQuery.data?.series ?? []}
        operationsItems={operationsStoreQuery.data?.series ?? []}
        supplyItems={supplySupplierQuery.data?.series ?? []}
        freightItems={supplyFreightQuery.data?.items ?? []}
      />

      {/* BI Charts */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <ChartCard 
          title="销售分析" 
          loading={salesQuery.isLoading} 
          error={salesQuery.error}
          onRetry={() => salesQuery.refetch()}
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
          error={purchaseQuery.error}
          onRetry={() => purchaseQuery.refetch()}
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
          error={inventoryQuery.error}
          onRetry={() => inventoryQuery.refetch()}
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

function RoleInsightPanels({
  productItems,
  operationsItems,
  supplyItems,
  freightItems,
}: {
  productItems: BISeriesPoint[]
  operationsItems: BISeriesPoint[]
  supplyItems: BISeriesPoint[]
  freightItems: FreightSummaryRow[]
}) {
  const freightTotal = freightItems.reduce((sum, item) => sum + (item.total_amount_cents ?? 0), 0)
  const freightUnpaid = freightItems.reduce((sum, item) => sum + (item.unpaid_amount_cents ?? 0), 0)
  return (
    <div className="grid grid-cols-1 gap-4 xl:grid-cols-3">
      <RoleInsightCard
        title="产品负责人看板"
        subtitle="品类贡献与商品结构"
        items={topSeries(productItems)}
        emptyText="暂无品类销售数据"
      />
      <RoleInsightCard
        title="运营负责人看板"
        subtitle="门店销售排行与运营异常"
        items={topSeries(operationsItems)}
        emptyText="暂无门店运营数据"
      />
      <RoleInsightCard
        title="供应链负责人看板"
        subtitle={`供应商采购与运费，未付运费 ${formatMoney(freightUnpaid)} / 总运费 ${formatMoney(freightTotal)}`}
        items={topSeries(supplyItems)}
        emptyText="暂无供应商采购数据"
      />
    </div>
  )
}

function RoleInsightCard({
  title,
  subtitle,
  items,
  emptyText,
}: {
  title: string
  subtitle: string
  items: BISeriesPoint[]
  emptyText: string
}) {
  return (
    <Card>
      <CardHeader className="pb-3">
        <CardTitle className="text-sm font-medium">{title}</CardTitle>
        <p className="text-xs text-muted-foreground">{subtitle}</p>
      </CardHeader>
      <CardContent className="space-y-3">
        {items.length > 0 ? items.map((item) => (
          <div key={item.key || item.label} className="flex items-center justify-between gap-3 border-b pb-3 last:border-0 last:pb-0">
            <div className="min-w-0">
              <div className="truncate text-sm font-medium">{item.label || item.key}</div>
              <div className="text-xs text-muted-foreground">数量 {item.qty ?? 0} · 单据 {item.count ?? 0}</div>
            </div>
            <div className="shrink-0 text-sm font-semibold">{formatMoney(item.value_cents ?? 0)}</div>
          </div>
        )) : <div className="py-6 text-center text-xs text-muted-foreground">{emptyText}</div>}
      </CardContent>
    </Card>
  )
}

function topSeries(items: BISeriesPoint[]): BISeriesPoint[] {
  return [...items]
    .sort((a, b) => (b.value_cents ?? 0) - (a.value_cents ?? 0))
    .slice(0, 4)
}

function formatMoney(cents: number): string {
  return `¥${(cents / 100).toLocaleString()}`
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
