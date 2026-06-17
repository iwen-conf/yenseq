import { Outlet } from '@/lib/router'
import { AppLogo } from '@/components/brand/app-logo'

export function AuthShell() {
  return (
    <main className="relative min-h-dvh overflow-hidden bg-background">
      <div
        aria-hidden="true"
        className="absolute inset-0 -z-10 bg-[radial-gradient(ellipse_at_top,theme(colors.brand.100)/60%,transparent_60%),radial-gradient(ellipse_at_bottom_right,theme(colors.brand.50)/50%,transparent_55%)]"
      />
      <div className="mx-auto grid min-h-dvh w-full max-w-6xl grid-cols-1 items-center gap-10 px-6 py-10 lg:grid-cols-[1.1fr_1fr]">
        <aside className="hidden flex-col justify-between gap-10 lg:flex">
          <div className="inline-flex items-center gap-3">
            <AppLogo className="size-10 rounded-xl" />
            <div className="space-y-0.5">
              <p className="text-sm font-semibold tracking-tight">CloudPSI</p>
              <p className="text-xs text-muted-foreground">进销库存 · 快速录单</p>
            </div>
          </div>
          <div className="space-y-5">
            <p className="text-xs font-medium uppercase tracking-wider text-muted-foreground">
              面向小团队的进销库存平台
            </p>
            <h2 className="text-3xl font-semibold tracking-tight">
              把录单和盘货，变成一句话或表单就能完成的小事。
            </h2>
            <p className="max-w-md text-sm text-muted-foreground">
              登录后支持自然语言快速录单，也可通过结构化表单操作，像老板一样看完整看板——从采购入库到结算对账全覆盖。
            </p>
            <ul className="space-y-2 text-sm text-muted-foreground">
              <li className="inline-flex items-center gap-2">
                <span className="inline-flex size-1.5 rounded-full bg-brand-500" />
                快速录单与结构化工作流，5 分钟上手。
              </li>
              <li className="inline-flex items-center gap-2">
                <span className="inline-flex size-1.5 rounded-full bg-brand-500" />
                库存流水可追溯、可导出。
              </li>
              <li className="inline-flex items-center gap-2">
                <span className="inline-flex size-1.5 rounded-full bg-brand-500" />
                经营看板、审计日志、RBAC 全齐。
              </li>
            </ul>
          </div>
          <p className="text-xs text-muted-foreground">© {new Date().getFullYear()} CloudPSI · Lazycat 微服</p>
        </aside>
        <section className="w-full">
          <div className="mx-auto flex w-full max-w-md flex-col gap-6">
            <div className="inline-flex items-center gap-3 lg:hidden">
              <AppLogo className="size-10 rounded-xl" />
              <div className="space-y-0.5">
                <p className="text-sm font-semibold tracking-tight">CloudPSI</p>
                <p className="text-xs text-muted-foreground">进销库存 · 快速录单</p>
              </div>
            </div>
            <Outlet />
          </div>
        </section>
      </div>
    </main>
  )
}
