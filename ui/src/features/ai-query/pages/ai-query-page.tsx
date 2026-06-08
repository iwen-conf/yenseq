import type { KeyboardEvent } from "react"
import { useState, useRef, useEffect } from 'react'
import { SearchIcon, Loader2Icon, DatabaseIcon, AlertCircleIcon, HistoryIcon, ChevronRightIcon, ChevronDownIcon } from 'lucide-react'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useAIQuery } from '@/lib/queries/ai-query'
import { getErrorMessage, getErrorCode } from '@/lib/api/envelope'
import { AIQueryResultTable } from '../components/ai-query-result-table'
import { AIQueryChart } from '../components/ai-query-chart'

const SUGGESTIONS = [
  '上个月哪个门店报损最多',
  '库存总量最大的5个商品',
  '最近一周的调拨单',
]

const HISTORY_KEY = 'ai-query-history'

export function AIQueryPage() {
  const [question, setQuestion] = useState('')
  const [history, setHistory] = useState<string[]>([])
  const [sqlOpen, setSqlOpen] = useState(false)
  const abortControllerRef = useRef<AbortController | null>(null)

  const mutation = useAIQuery()

  useEffect(() => {
    try {
      const saved = localStorage.getItem(HISTORY_KEY)
      if (saved) setHistory(JSON.parse(saved))
    } catch {
      // ignore
    }
  }, [])

  const saveToHistory = (q: string) => {
    setHistory(prev => {
      const newHistory = [q, ...prev.filter(item => item !== q)].slice(0, 10)
      try {
        localStorage.setItem(HISTORY_KEY, JSON.stringify(newHistory))
      } catch {
        // ignore
      }
      return newHistory
    })
  }

  const handleSubmit = (q: string) => {
    const trimmed = q.trim()
    if (!trimmed) return

    setQuestion(trimmed)
    saveToHistory(trimmed)

    if (abortControllerRef.current) {
      abortControllerRef.current.abort()
    }
    abortControllerRef.current = new AbortController()

    mutation.mutate({ question: trimmed, signal: abortControllerRef.current.signal })
  }

  const handleKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      handleSubmit(question)
    }
  }

  const isCrossTableError = mutation.error && getErrorCode(mutation.error) === 'MULTI_TABLE_UNSUPPORTED'
  const isNotConfiguredError = mutation.error && getErrorCode(mutation.error) === 'LLM_NOT_CONFIGURED'
  const errorMessage = mutation.error ? getErrorMessage(mutation.error) : null
  const displayError = isNotConfiguredError
    ? 'AI 查询尚未配置，请管理员在管理控制台的 AI 配置中填写 BaseURL、API Key 和模型后再使用。'
    : isCrossTableError
      ? '暂不支持跨表查询，请换一个针对单个数据表的问题'
      : errorMessage

  return (
    <div className="flex h-full flex-col">
      <PageHeader 
        title="数据问答" 
        description="使用自然语言查询业务数据，由 AI 生成安全的数据分析结果" 
      />

      <div className="flex-1 overflow-auto p-4 md:p-6 flex flex-col gap-6">
        {/* Input Section */}
        <div className="flex flex-col gap-3 max-w-4xl mx-auto w-full">
          <div className="relative flex items-center">
            <SearchIcon className="absolute left-4 size-5 text-muted-foreground" />
            <Input
              value={question}
              onChange={(e) => setQuestion(e.target.value)}
              onKeyDown={handleKeyDown}
              placeholder="请输入您的业务查询问题，例如：上个月哪个门店报损最多？"
              className="pl-12 pr-24 h-14 text-base rounded-full shadow-sm"
              disabled={mutation.isPending}
            />
            <Button 
              size="sm" 
              className="absolute right-2 h-10 rounded-full px-6"
              onClick={() => handleSubmit(question)}
              disabled={mutation.isPending || !question.trim()}
            >
              {mutation.isPending ? <Loader2Icon className="size-4 animate-spin mr-2" /> : null}
              查询
            </Button>
          </div>
          
          <div className="flex flex-wrap items-center gap-2 px-2">
            <span className="text-xs text-muted-foreground font-medium">示例问题:</span>
            {SUGGESTIONS.map(s => (
              <button
                key={s}
                className="text-xs bg-muted hover:bg-muted/80 px-3 py-1.5 rounded-full transition-colors"
                onClick={() => {
                  setQuestion(s)
                  handleSubmit(s)
                }}
                disabled={mutation.isPending}
              >
                {s}
              </button>
            ))}
          </div>

          {history.length > 0 && (
            <div className="flex flex-wrap items-center gap-2 px-2 mt-1">
              <span className="text-xs text-muted-foreground flex items-center gap-1">
                <HistoryIcon className="size-3" /> 最近查询:
              </span>
              {history.slice(0, 3).map(h => (
                <button
                  key={h}
                  className="text-xs text-primary hover:underline max-w-[200px] truncate"
                  onClick={() => {
                    setQuestion(h)
                    handleSubmit(h)
                  }}
                  disabled={mutation.isPending}
                  title={h}
                >
                  {h}
                </button>
              ))}
            </div>
          )}
        </div>

        {/* Results Section */}
        <div className="max-w-6xl mx-auto w-full flex-1 flex flex-col">
          {mutation.isError && (
            <div className="bg-orange-50 border border-orange-200 text-orange-800 px-4 py-3 rounded-xl flex items-start gap-3 mb-6">
              <AlertCircleIcon className="size-5 mt-0.5 shrink-0" />
              <div>
                <h4 className="font-medium text-sm">查询未能执行</h4>
                <p className="text-xs mt-1 opacity-90">{displayError}</p>
              </div>
            </div>
          )}

          {mutation.isSuccess && mutation.data && (
            <div className="flex flex-col gap-4 animate-in fade-in slide-in-from-bottom-4 duration-500">
              <div className="flex items-center gap-2">
                <DatabaseIcon className="size-5 text-primary" />
                <h3 className="font-medium text-lg">AI 生成的查询结果</h3>
              </div>

              {/* SQL Transparency Panel */}
              <div className="border border-border rounded-xl overflow-hidden bg-muted/10">
                <button
                  className="flex items-center gap-2 w-full px-4 py-3 text-sm font-medium hover:bg-muted/30 transition-colors"
                  onClick={() => setSqlOpen(!sqlOpen)}
                >
                  {sqlOpen ? <ChevronDownIcon className="size-4" /> : <ChevronRightIcon className="size-4" />}
                  执行的 SQL 语句 <span className="text-xs text-muted-foreground font-normal ml-2">(已自动注入权限范围)</span>
                </button>
                {sqlOpen && (
                  <div className="p-4 border-t border-border bg-card">
                    <pre className="text-xs font-mono text-muted-foreground whitespace-pre-wrap overflow-auto">
                      {mutation.data.sql}
                    </pre>
                  </div>
                )}
              </div>

              {/* Chart & Table */}
              <AIQueryChart result={mutation.data} />
              <AIQueryResultTable result={mutation.data} />
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
