import { Link } from 'react-router'
import { Button } from '@/components/ui/button'
import { Compass } from 'lucide-react'

export function NotFoundPage() {
  return (
    <main className="flex min-h-[60vh] flex-col items-center justify-center gap-4 px-6 py-12 text-center">
      <Compass className="size-10 text-brand-500" aria-hidden="true" />
      <div className="space-y-1">
        <p className="text-xs font-medium uppercase tracking-wider text-muted-foreground">404</p>
        <h1 className="text-2xl font-semibold tracking-tight">找不到这个页面</h1>
        <p className="max-w-md text-sm text-muted-foreground">
          链接可能已经过期，或者路径输错了一个字符。回到看板，重新出发吧。
        </p>
      </div>
      <Button asChild>
        <Link to="/dashboard">回到看板</Link>
      </Button>
    </main>
  )
}

export default NotFoundPage
