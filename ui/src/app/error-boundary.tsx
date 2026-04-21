import { Component, type ErrorInfo, type ReactNode } from 'react'
import { Button } from '@/components/ui/button'

interface ErrorBoundaryProps {
  children: ReactNode
}

interface ErrorBoundaryState {
  error: Error | null
}

export class RootErrorBoundary extends Component<ErrorBoundaryProps, ErrorBoundaryState> {
  state: ErrorBoundaryState = { error: null }

  static getDerivedStateFromError(error: Error): ErrorBoundaryState {
    return { error }
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    if (import.meta.env.DEV) {
      console.error('[RootErrorBoundary]', error, info)
    }
  }

  private handleReset = () => {
    this.setState({ error: null })
  }

  private handleReload = () => {
    window.location.reload()
  }

  render() {
    const { error } = this.state
    if (!error) return this.props.children

    return (
      <div
        role="alert"
        className="flex min-h-dvh w-full flex-col items-center justify-center gap-4 bg-background px-6 py-12 text-center"
      >
        <div className="space-y-1">
          <h1 className="text-xl font-semibold">页面出了点问题</h1>
          <p className="text-sm text-muted-foreground">
            我们已经记录了这个错误，您可以尝试重试或刷新页面。
          </p>
        </div>
        {import.meta.env.DEV ? (
          <pre className="max-w-xl overflow-auto rounded-md border bg-muted p-3 text-left text-xs text-muted-foreground">
            {error.message}
            {error.stack ? `\n\n${error.stack}` : null}
          </pre>
        ) : null}
        <div className="flex gap-2">
          <Button variant="outline" onClick={this.handleReset}>
            重试
          </Button>
          <Button onClick={this.handleReload}>刷新页面</Button>
        </div>
      </div>
    )
  }
}
