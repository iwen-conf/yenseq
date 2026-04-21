import { Button } from '@/components/ui/button'
import { Loader2Icon } from 'lucide-react'
import { startOIDCLogin } from '@/lib/api/oidc'
import { cn } from '@/lib/utils'

interface OIDCButtonProps {
  redirect?: string
  disabled?: boolean
  className?: string
  loading?: boolean
}

export function OIDCButton({ redirect, disabled, className, loading }: OIDCButtonProps) {
  const handleClick = () => {
    if (disabled || loading) return
    startOIDCLogin(redirect)
  }
  return (
    <Button
      type="button"
      size="lg"
      onClick={handleClick}
      disabled={disabled || loading}
      className={cn('w-full gap-2', className)}
    >
      {loading ? (
        <Loader2Icon className="size-4 animate-spin" aria-hidden="true" />
      ) : (
        <svg
          aria-hidden="true"
          viewBox="0 0 24 24"
          fill="none"
          xmlns="http://www.w3.org/2000/svg"
          className="size-4"
        >
          <path
            d="M4 7.5a3.5 3.5 0 0 1 3.5-3.5h9A3.5 3.5 0 0 1 20 7.5v9a3.5 3.5 0 0 1-3.5 3.5h-9A3.5 3.5 0 0 1 4 16.5v-9Z"
            stroke="currentColor"
            strokeWidth="1.6"
          />
          <circle cx="9.25" cy="10.25" r="1.25" fill="currentColor" />
          <circle cx="14.75" cy="10.25" r="1.25" fill="currentColor" />
          <path
            d="M9 14.5c.8.8 1.9 1.3 3 1.3s2.2-.5 3-1.3"
            stroke="currentColor"
            strokeWidth="1.6"
            strokeLinecap="round"
          />
        </svg>
      )}
      使用懒猫账号登录
    </Button>
  )
}
