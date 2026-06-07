import { cn } from '@/lib/utils'

export const APP_LOGO_SRC = '/lzc-logo.png'

interface AppLogoProps {
  className?: string
  imageClassName?: string
}

export function AppLogo({ className, imageClassName }: AppLogoProps) {
  return (
    <span
      aria-hidden="true"
      className={cn('inline-flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-lg shadow-sm', className)}
    >
      <img
        src={APP_LOGO_SRC}
        alt=""
        className={cn('size-full object-cover', imageClassName)}
        draggable={false}
      />
    </span>
  )
}
