import { forwardRef, startTransition, useCallback, useMemo } from 'react'
import type { AnchorHTMLAttributes, ComponentType, MouseEvent, ReactNode } from 'react'
import {
  Navigate as TanStackNavigate,
  Outlet,
  useLocation as useTanStackLocation,
  useNavigate as useTanStackNavigate,
  useParams as useTanStackParams,
  useRouter,
} from '@tanstack/react-router'

const RouterNavigate = TanStackNavigate as ComponentType<Record<string, unknown>>

interface LinkProps extends Omit<AnchorHTMLAttributes<HTMLAnchorElement>, 'href'> {
  to: string
  replace?: boolean
  resetScroll?: boolean
  state?: unknown
  children?: ReactNode
}

interface NavigateProps {
  to: string
  replace?: boolean
  resetScroll?: boolean
  state?: unknown
}

interface NavigateOptions {
  replace?: boolean
  resetScroll?: boolean
  state?: unknown
}

type SearchParamsInit =
  | string
  | URLSearchParams
  | Record<string, string | number | boolean | null | undefined>
  | Iterable<readonly [string, string]>

export const Link = forwardRef<HTMLAnchorElement, LinkProps>(function Link(
  { to, replace, resetScroll, state, onClick, target, ...props },
  ref,
) {
  const navigate = useNavigate()
  const location = useTanStackLocation()
  const handleClick = useCallback((event: MouseEvent<HTMLAnchorElement>) => {
    onClick?.(event)

    if (
      event.defaultPrevented ||
      event.button !== 0 ||
      event.metaKey ||
      event.altKey ||
      event.ctrlKey ||
      event.shiftKey ||
      (target && target !== '_self') ||
      isExternalHref(to)
    ) {
      return
    }

    event.preventDefault()

    const targetLocation = toLocationString(to)
    const currentLocation = `${location.pathname}${location.searchStr || ''}${location.hash || ''}`
    if (targetLocation === currentLocation) return

    const options: NavigateOptions = {}
    if (replace !== undefined) options.replace = replace
    if (resetScroll !== undefined) options.resetScroll = resetScroll
    if (state !== undefined) options.state = state
    startTransition(() => {
      void navigate(to, options)
    })
  }, [location.hash, location.pathname, location.searchStr, navigate, onClick, replace, resetScroll, state, target, to])

  return (
    <a {...props} href={to} ref={ref} target={target} onClick={handleClick} />
  )
})

export function Navigate({ to, replace, resetScroll, state }: NavigateProps) {
  const location = useTanStackLocation()
  const target = toLocationString(to)
  const current = `${location.pathname}${location.searchStr || ''}${location.hash || ''}`

  if (target === current) return null

  const props: Record<string, unknown> = { to }
  if (replace !== undefined) props.replace = replace
  if (resetScroll !== undefined) props.resetScroll = resetScroll
  if (state !== undefined) props.state = state

  return (
    <RouterNavigate {...props} />
  )
}

export function useNavigate() {
  const navigate = useTanStackNavigate()
  const router = useRouter()

  return useCallback((to: string | number, options: NavigateOptions = {}) => {
    if (typeof to === 'number') {
      if (to === -1) {
        router.history.back()
      } else if (to === 1) {
        router.history.forward()
      } else {
        window.history.go(to)
      }
      return
    }

    const next: Record<string, unknown> = { to }
    if (options.replace !== undefined) next.replace = options.replace
    if (options.resetScroll !== undefined) next.resetScroll = options.resetScroll
    if (options.state !== undefined) next.state = options.state
    startTransition(() => {
      void navigate(next as never)
    })
  }, [navigate, router])
}

export function useParams<TParams extends Record<string, string | undefined> = Record<string, string>>() {
  return useTanStackParams({ strict: false } as never) as TParams
}

export function useLocation() {
  const location = useTanStackLocation()
  return {
    pathname: location.pathname,
    search: location.searchStr || '',
    hash: location.hash || '',
    state: location.state as unknown,
  }
}

export function useSearchParams(): [
  URLSearchParams,
  (nextInit: SearchParamsInit, options?: NavigateOptions) => void,
] {
  const location = useTanStackLocation()
  const navigate = useNavigate()
  const searchParams = useMemo(
    () => new URLSearchParams(location.searchStr || ''),
    [location.searchStr],
  )

  const setSearchParams = useCallback((nextInit: SearchParamsInit, options?: NavigateOptions) => {
    const next = toSearchParams(nextInit)
    const suffix = next.toString()
    navigate(`${location.pathname}${suffix ? `?${suffix}` : ''}`, options)
  }, [location.pathname, navigate])

  return [searchParams, setSearchParams]
}

function toLocationString(to: string): string {
  if (to.startsWith('http://') || to.startsWith('https://')) {
    const url = new URL(to)
    return `${url.pathname}${url.search}${url.hash}`
  }
  return to
}

function isExternalHref(to: string): boolean {
  return (
    to.startsWith('http://') ||
    to.startsWith('https://') ||
    to.startsWith('//') ||
    to.startsWith('mailto:') ||
    to.startsWith('tel:')
  )
}

function toSearchParams(init: SearchParamsInit): URLSearchParams {
  if (typeof init === 'string' || init instanceof URLSearchParams) {
    return new URLSearchParams(init)
  }

  if (Symbol.iterator in Object(init)) {
    return new URLSearchParams(
      Array.from(init as Iterable<readonly [string, string]>).map(([key, value]) => [key, value]),
    )
  }

  const params = new URLSearchParams()
  for (const [key, value] of Object.entries(init)) {
    if (value !== undefined && value !== null) params.set(key, String(value))
  }
  return params
}

export { Outlet }
