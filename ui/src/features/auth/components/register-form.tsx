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
import { useRegisterMutation } from '../hooks/use-login-mutation'

const schema = z.object({
  email: z.string().trim().email('请输入有效的邮箱地址'),
  nickname: z
    .string()
    .trim()
    .max(32, '昵称太长了，留 32 个字符就好')
    .optional()
    .transform((v) => (v === '' ? undefined : v)),
  password: z.string().min(8, '密码至少需要 8 位字符'),
})

type RegisterFormValues = z.infer<typeof schema>

interface RegisterFormProps {
  onSuccess?: () => void
}

export function RegisterForm({ onSuccess }: RegisterFormProps) {
  const form = useForm<RegisterFormValues>({
    resolver: zodResolver(schema),
    defaultValues: { email: '', nickname: '', password: '' },
    mode: 'onSubmit',
  })
  const registerMutation = useRegisterMutation()

  const onSubmit = form.handleSubmit(async (values) => {
    try {
      const payload: Parameters<typeof registerMutation.mutateAsync>[0] = {
        email: values.email,
        password: values.password,
      }
      if (values.nickname) payload.nickname = values.nickname
      await registerMutation.mutateAsync(payload)
      onSuccess?.()
    } catch {
      // 错误横幅承载
    }
  })

  const serverError =
    registerMutation.isError && !registerMutation.isPending
      ? getErrorMessage(registerMutation.error, '注册失败，请稍后再试')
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
                <Input type="email" autoComplete="email" placeholder="你的邮箱" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="nickname"
          render={({ field }) => (
            <FormItem>
              <FormLabel>昵称（可选）</FormLabel>
              <FormControl>
                <Input
                  autoComplete="nickname"
                  placeholder="显示在操作日志里"
                  {...field}
                  value={field.value ?? ''}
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
                  autoComplete="new-password"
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
          disabled={registerMutation.isPending}
        >
          {registerMutation.isPending ? (
            <Loader2Icon className="size-4 animate-spin" aria-hidden="true" />
          ) : null}
          注册并进入
        </Button>

        <p className="text-center text-sm text-muted-foreground">
          已经有账号？
          <Link to="/login" className="ml-1 font-medium text-brand-600 hover:underline">
            去登录
          </Link>
        </p>
      </form>
    </Form>
  )
}
