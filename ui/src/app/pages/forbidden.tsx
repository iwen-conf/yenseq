import { Link } from 'react-router'
import { Button } from '@/components/ui/button'
import { LockKeyholeIcon } from 'lucide-react'

export function ForbiddenPage() {
  return (
    <main className="flex min-h-[60vh] flex-col items-center justify-center gap-4 px-6 py-12 text-center">
      <LockKeyholeIcon className="size-10 text-warning-500" aria-hidden="true" />
      <div className="space-y-1">
        <p className="text-xs font-medium uppercase tracking-wider text-muted-foreground">403</p>
        <h1 className="text-2xl font-semibold tracking-tight">这个功能需要更高权限</h1>
        <p className="max-w-md text-sm text-muted-foreground">
          你的账号暂时没有访问这里的权限。可以联系老板或管理员开通，或者先回到看板。
        </p>
      </div>
      <div className="flex gap-2">
        <Button asChild variant="outline">
          <Link to="/dashboard">回到看板</Link>
        </Button>
      </div>
    </main>
  )
}

export default ForbiddenPage
