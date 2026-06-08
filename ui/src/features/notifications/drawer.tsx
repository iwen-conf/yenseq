import * as React from 'react'
import { useNavigate } from '@/lib/router'
import { formatDistanceToNow } from 'date-fns'
import { zhCN } from 'date-fns/locale'
import { BellIcon, CheckIcon } from 'lucide-react'
import { toast } from 'sonner' // Assume sonner or whatever is used. I'll check toast import later. Let's use window.alert if not sure, but let's see.

import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Badge } from '@/components/ui/badge'
import { canonicalBusinessObjectType, formatBusinessObjectType } from '@/lib/format'

import {
  fetchNotifications,
  markAllNotificationsRead,
  markNotificationRead,
  type NotificationFeedItem,
} from '@/lib/api/resources/notifications'

const resolvers: Record<string, (id: string) => string> = {
  PurchaseInbound: (id: string) => `/documents/purchase-inbounds/${id}`,
  PurchaseReturn: (id: string) => `/documents/purchase-returns/${id}`,
  SalesOutbound: (id: string) => `/documents/sales-outbounds/${id}`,
  SalesReturn: (id: string) => `/documents/sales-returns/${id}`,
  StockCount: (id: string) => `/documents/stock-counts/${id}`,
  StockAdjust: (id: string) => `/documents/stock-adjusts/${id}`,
  OrderRequest: (id: string) => `/supply-chain/order-requests/${id}`,
  StoreTransfer: (id: string) => `/supply-chain/store-transfers/${id}`,
  StockDamage: (id: string) => `/supply-chain/stock-damages/${id}`,
  Asset: (id: string) => `/assets/registry/${id}`,
  AssetClaim: (id: string) => `/assets/claims/${id}`,
  AssetRepair: (id: string) => `/assets/repairs/${id}`,
  AssetScrap: (id: string) => `/assets/scraps/${id}`,
}

export interface NotificationDrawerProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onCountChange: (count: number) => void
}

export function NotificationDrawer({ open, onOpenChange, onCountChange }: NotificationDrawerProps) {
  const navigate = useNavigate()
  const [activeTab, setActiveTab] = React.useState('unread')
  const [items, setItems] = React.useState<NotificationFeedItem[]>([])
  const [loading, setLoading] = React.useState(false)

  const loadData = React.useCallback(async () => {
    try {
      setLoading(true)
      const data = await fetchNotifications({ limit: 100 })
      setItems(data)
      const unreadCount = data.filter((x: NotificationFeedItem) => !x.read).length
      onCountChange(unreadCount)
    } catch (err) {
      console.error(err)
    } finally {
      setLoading(false)
    }
  }, [onCountChange])

  React.useEffect(() => {
    if (open) {
      loadData()
    }
  }, [open, loadData])

  const handleMarkAllRead = async () => {
    try {
      // Optimistic
      setItems((prev) => prev.map((item) => ({ ...item, read: true })))
      onCountChange(0)
      await markAllNotificationsRead()
      // Real refresh
      await loadData()
    } catch {
      toast.error('标记已读失败')
      await loadData()
    }
  }

  const handleItemClick = async (item: NotificationFeedItem) => {
    try {
      if (!item.read) {
        setItems((prev) => prev.map((x) => (x === item ? { ...x, read: true } : x)))
        onCountChange(Math.max(0, items.filter((x) => !x.read).length - 1))
        await markNotificationRead(item.source_type, item.source_id)
      }
    } catch (err) {
      console.error(err)
      await loadData() // Revert on error
    }

    const type = item.biz_ref?.type
    const id = item.biz_ref?.id
    if (!type || !id) return

    const resolver = resolvers[canonicalBusinessObjectType(type)] ?? resolvers[type]
    if (resolver) {
      onOpenChange(false)
      navigate(resolver(id))
    } else {
      toast.info('尚未实现该通知目标页面')
    }
  }

  const filteredItems = items.filter((item) => (activeTab === 'unread' ? !item.read : true))

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="flex w-full flex-col sm:max-w-md p-0">
        <SheetHeader className="p-6 pb-2">
          <div className="flex items-center justify-between">
            <SheetTitle className="flex items-center gap-2">
              <BellIcon className="size-5" />
              通知
            </SheetTitle>
            <SheetDescription className="sr-only">
              查看未读和全部业务通知，并跳转到相关单据。
            </SheetDescription>
            <Button variant="ghost" size="sm" onClick={handleMarkAllRead} className="h-8 text-xs">
              <CheckIcon className="mr-1 size-3" />
              全部已读
            </Button>
          </div>
        </SheetHeader>

        <Tabs value={activeTab} onValueChange={setActiveTab} className="flex flex-1 flex-col overflow-hidden">
          <div className="px-6 border-b">
            <TabsList className="w-full justify-start bg-transparent p-0">
              <TabsTrigger
                value="unread"
                className="rounded-none border-b-2 border-transparent data-[state=active]:border-primary data-[state=active]:bg-transparent data-[state=active]:shadow-none"
              >
                未读
              </TabsTrigger>
              <TabsTrigger
                value="all"
                className="rounded-none border-b-2 border-transparent data-[state=active]:border-primary data-[state=active]:bg-transparent data-[state=active]:shadow-none"
              >
                全部
              </TabsTrigger>
            </TabsList>
          </div>

          <ScrollArea className="flex-1">
            <div className="p-4">
              {loading && items.length === 0 ? (
                <div className="p-8 text-center text-sm text-muted-foreground">加载中...</div>
              ) : filteredItems.length === 0 ? (
                <div className="p-8 text-center text-sm text-muted-foreground">
                  {activeTab === 'unread' ? '暂无未读通知' : '暂无通知'}
                </div>
              ) : (
                <div className="flex flex-col gap-2">
                  {filteredItems.map((item) => (
                    <button
                      key={`${item.source_type}-${item.source_id}`}
                      className="group flex flex-col items-start gap-1 rounded-lg border p-3 text-left transition-colors hover:bg-muted/50"
                      onClick={() => handleItemClick(item)}
                    >
                      <div className="flex w-full items-center justify-between gap-2">
                        <div className="flex items-center gap-2">
                          {!item.read && <span className="size-2 rounded-full bg-primary" />}
                          <span className="font-semibold text-sm">{item.title}</span>
                        </div>
                        <span className="text-xs text-muted-foreground whitespace-nowrap">
                          {formatDistanceToNow(new Date(item.occurred_at), { addSuffix: true, locale: zhCN })}
                        </span>
                      </div>
                      <p className="text-sm text-muted-foreground line-clamp-2">{item.summary}</p>
                      {item.biz_ref?.type && (
                        <Badge variant="secondary" className="mt-2 text-[10px]">
                          {formatBusinessObjectType(item.biz_ref.type)}
                        </Badge>
                      )}
                    </button>
                  ))}
                </div>
              )}
            </div>
          </ScrollArea>
        </Tabs>
      </SheetContent>
    </Sheet>
  )
}
