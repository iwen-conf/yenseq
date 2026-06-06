import { AlertCircleIcon, KeyRoundIcon, Loader2Icon } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { getErrorMessage } from '@/lib/api/envelope'
import { cn } from '@/lib/utils'
import { useOnePassKeyLoginMutation } from '../hooks/use-login-mutation'

interface OnePassKeyButtonProps {
  onSuccess?: () => void
  disabled?: boolean
  className?: string
}

export function OnePassKeyButton({ onSuccess, disabled, className }: OnePassKeyButtonProps) {
  const loginMutation = useOnePassKeyLoginMutation()

  const handleClick = async () => {
    if (disabled || loginMutation.isPending) return
    try {
      await loginMutation.mutateAsync()
      onSuccess?.()
    } catch {
      // 错误显示统一交给下方的 banner
    }
  }

  const serverError =
    loginMutation.isError && !loginMutation.isPending
      ? getErrorMessage(loginMutation.error, 'OnePassKey 登录失败，请稍后再试')
      : null

  return (
    <div className="space-y-2">
      <Button
        type="button"
        size="lg"
        onClick={handleClick}
        disabled={disabled || loginMutation.isPending}
        className={cn('w-full gap-2', className)}
      >
        {loginMutation.isPending ? (
          <Loader2Icon className="size-4 animate-spin" aria-hidden="true" />
        ) : (
          <KeyRoundIcon className="size-4" aria-hidden="true" />
        )}
        使用 OnePassKey 登录
      </Button>
      {serverError ? (
        <div
          role="alert"
          className="flex items-start gap-2 rounded-md border border-danger-500/30 bg-danger-50/40 px-3 py-2 text-sm text-danger-700"
        >
          <AlertCircleIcon className="mt-0.5 size-4" aria-hidden="true" />
          <span>{serverError}</span>
        </div>
      ) : null}
    </div>
  )
}
