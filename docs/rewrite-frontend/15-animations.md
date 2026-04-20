# 15 · 动效（Framer Motion）

> 动效不是装饰，是反馈。每条动效都必须有明确用途，且能在 `prefers-reduced-motion` 下关闭。

## 1. 基础设定

```ts
// src/components/motion/defaults.ts
import type { Transition, Variants } from 'motion/react'

export const ease = [0.22, 1, 0.36, 1] as const   // 自然 out

export const transitionBase: Transition = { duration: 0.24, ease }

export const fadeUp: Variants = {
  initial: { opacity: 0, y: 8 },
  animate: { opacity: 1, y: 0, transition: transitionBase },
  exit:    { opacity: 0, y: -4, transition: { duration: 0.15, ease } },
}

export const staggerParent: Variants = {
  animate: { transition: { staggerChildren: 0.06, delayChildren: 0.04 } },
}
```

## 2. `prefers-reduced-motion`

全局 hook：

```ts
export function usePrefersReducedMotion() {
  const [reduced, setReduced] = useState(
    () => typeof window !== 'undefined' && matchMedia('(prefers-reduced-motion: reduce)').matches,
  )
  useEffect(() => {
    const m = matchMedia('(prefers-reduced-motion: reduce)')
    const handler = () => setReduced(m.matches)
    m.addEventListener('change', handler)
    return () => m.removeEventListener('change', handler)
  }, [])
  return reduced
}
```

写在所有 motion 组件顶层：`reduced ? children : <motion.div …>`。

## 3. 具体用法

### 3.1 路由过渡

```tsx
<AnimatePresence mode="wait">
  <motion.main
    key={pathname}
    variants={fadeUp}
    initial="initial"
    animate="animate"
    exit="exit"
  >
    <Outlet />
  </motion.main>
</AnimatePresence>
```

仅页面容器变化；表格数据内部用 staggerChildren。

### 3.2 Dialog / Drawer / Sheet

shadcn 自带动画已足够；**禁止在 dialog 内部再加一层 motion**。

### 3.3 列表进入

```tsx
<motion.ul variants={staggerParent} initial="initial" animate="animate">
  {items.map((x) => (
    <motion.li key={x.id} variants={fadeUp}>{...}</motion.li>
  ))}
</motion.ul>
```

限制：列表长度 ≤ 20 才做 stagger；超过就直接 no-op，避免 500ms 延迟。

### 3.4 KPI 数字 count-up

```tsx
export function CountUp({ value, duration = 0.6 }: { value: number; duration?: number }) {
  const reduced = usePrefersReducedMotion()
  const mv = useMotionValue(0)
  const [display, setDisplay] = useState(0)

  useEffect(() => {
    if (reduced) { setDisplay(value); return }
    const ctrl = animate(mv, value, { duration, ease })
    return ctrl.stop
  }, [value, reduced])

  useEffect(() => mv.on('change', (v) => setDisplay(Math.round(v))), [mv])
  return <>{new Intl.NumberFormat('zh-CN').format(display)}</>
}
```

### 3.5 表格行变化

当 mutation 更新状态（如审核通过）时，行背景闪一下绿色（0.4s）作为反馈：

```tsx
<motion.tr
  animate={flash ? { backgroundColor: ['transparent', 'rgba(34,197,94,0.12)', 'transparent'] } : {}}
  transition={{ duration: 0.6 }}
>
```

不滥用：只在 mutation `onSuccess` 中针对被改行触发一次。

### 3.6 对话气泡

用户消息出现：`fadeUp`
系统消息出现：`fadeUp` + `y: 12`
选项按钮组：父容器 stagger 40ms

Commit 确认摘要：右侧 DraftPanel 顶部"确认摘要"展开（`initial={{ height: 0 }} animate={{ height: 'auto' }}`）。

### 3.7 侧栏折叠

用 `layout` prop 让 Radix Collapsible 平滑：

```tsx
<motion.aside
  initial={false}
  animate={{ width: collapsed ? 64 : 240 }}
  transition={transitionBase}
>
```

### 3.8 顶部进度条（全局请求活动）

- 看 `useIsFetching()` 和 `useIsMutating()` 有没有在工作
- 用一条 2px brand-500 的顶部条 `<motion.div>`，宽度 0→70→100 渐进

## 4. 忌讳

- 不做无限 loop 装饰动画（除了 Skeleton 的 shimmer，1s/周期）
- 不做 spring 弹簧（老年/商业场景会觉得"飘"）
- 不做透视/3D 变换
- 不超过 600ms 的过渡

## 5. 性能

- 大列表外层 motion 避免触发子树重渲染：使用 `motion.<element>` 直接绑定。
- 对关键页面（dashboard、chat）用 `<LazyMotion features={domAnimation} strict>` 减少包体。
- 使用 `will-change: transform, opacity` 仅在 active 时；结束后移除。

## 6. 可访问性

- 焦点：动画进行中焦点不可转移（使用 `onAnimationStart`/`onAnimationComplete` 把 focus 移入弹窗后再动）。
- ARIA Live：toast 与错误横幅用 `role="status"` / `role="alert"`，screen reader 会读出。

## 7. 动效清单与优先级

| 位置 | 效果 | 优先级 |
|------|------|--------|
| 路由切换 | fade + 8px y | P0 |
| KPI count-up | 0 → value（600ms） | P0 |
| 趋势图首次 reveal | 曲线自左至右 clip | P1 |
| Dialog / Drawer | shadcn 自带 | P0 |
| 列表行 stagger | ≤ 20 行做，多就不做 | P1 |
| Mutation 成功闪烁 | 0.6s 绿色 | P2 |
| 侧栏折叠 | width 过渡 | P0 |
| 顶部加载条 | 请求活跃时 | P0 |
| 对话气泡入场 | fadeUp | P0 |

## 8. 维护

- 所有 motion 组件放 `src/components/motion/`，复用高。
- 不要在 features 里直接 `import 'motion/react'`；用统一封装（`<FadeIn>`、`<PageTransition>`、`<CountUp>`）。
