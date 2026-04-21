import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { Link } from 'react-router'
import { z } from 'zod'
import { AlertCircleIcon, Loader2Icon } from 'lucide-react'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { getErrorMessage } from '@/lib/api/envelope'
import { useLoginMutation } from '../hooks/use-login-mutation'

const schema = z.object({
  email: z.string().trim().email('请输入有效的邮箱地址'),
  password: z.string().min(8, '密码至少需要 8 位字符'),
})

type LoginFormValues = z.infer<typeof schema>

interface LoginFormProps {
  onSuccess?: () => void
}

export function LoginForm({ onSuccess }: LoginFormProps) {
  const form = useForm<LoginFormValues>({
    resolver: zodResolver(schema),
    defaultValues: { email: '', password: '' },
    mode: 'onSubmit',
  })
  const loginMutation = useLoginMutation()

  const onSubmit = form.handleSubmit(async (values) => {
    try {
      await loginMutation.mutateAsync(values)
      onSuccess?.()
    } catch {
      // 错误显示统一交给下方的 banner
    }
  })

  const serverError =
    loginMutation.isError && !loginMutation.isPending
      ? getErrorMessage(loginMutation.error, '登录失败，请稍后再试')
      : null

  return (
    <Form {...form}>
      <form noValidate onSubmit={onSubmit} className="space-y-4">
        {serverError ? (
          <div
            role="alert"
            className="flex items-start gap-2 rounded-md border border-danger-500/30 bg-danger-50/40 px-3 py-2 text-sm text-danger-700"
          >
            <AlertCircleIcon className="mt-0.5 size-4" aria-hidden="true" />
            <span>{serverError}</span>
          </div>
        ) : null}

        <FormField
          control={form.control}
          name="email"
          render={({ field }) => (
            <FormItem>
              <FormLabel>邮箱</FormLabel>
              <FormControl>
                <Input
                  type="email"
                  inputMode="email"
                  autoComplete="email"
                  placeholder="如 buyer@cloudpsi.cn"
                  {...field}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="password"
          render={({ field }) => (
            <FormItem>
              <FormLabel>密码</FormLabel>
              <FormControl>
                <Input
                  type="password"
                  autoComplete="current-password"
                  placeholder="至少 8 位"
                  {...field}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <Button
          type="submit"
          size="lg"
          className="w-full gap-2"
          disabled={loginMutation.isPending}
        >
          {loginMutation.isPending ? (
            <Loader2Icon className="size-4 animate-spin" aria-hidden="true" />
          ) : null}
          登录
        </Button>

        <p className="text-center text-sm text-muted-foreground">
          还没有账号？
          <Link to="/register" className="ml-1 font-medium text-brand-600 hover:underline">
            去注册
          </Link>
        </p>
      </form>
    </Form>
  )
}
