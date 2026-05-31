import { useMemo } from 'react'
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from 'recharts'
import type { AIQueryResult } from '@/lib/api/resources/ai-query'

export function AIQueryChart({ result }: { result: AIQueryResult }) {
  const chartData = useMemo(() => {
    if (!result.rows || result.rows.length === 0 || result.columns.length !== 2) return null

    // Determine which column is numeric and which is categorical
    const col0 = result.columns[0] || ''
    const col1 = result.columns[1] || ''

    const val0Type = typeof result.rows[0]?.[col0]
    const val1Type = typeof result.rows[0]?.[col1]

    let catCol = ''
    let numCol = ''

    if (val0Type === 'number' && val1Type !== 'number') {
      numCol = col0
      catCol = col1
    } else if (val1Type === 'number' && val0Type !== 'number') {
      numCol = col1
      catCol = col0
    } else {
      // not exactly one numeric and one categorical
      return null
    }

    return {
      catCol,
      numCol,
      data: result.rows.map((row) => ({
        [catCol]: String(row[catCol] ?? ''),
        [numCol]: Number(row[numCol] ?? 0),
      })),
    }
  }, [result])

  if (!chartData) return null

  return (
    <div className="h-[300px] w-full rounded-xl border border-border bg-card p-4 shadow-sm mb-6">
      <ResponsiveContainer width="100%" height="100%">
        <BarChart data={chartData.data} margin={{ top: 10, right: 10, left: -20, bottom: 0 }}>
          <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="hsl(var(--border))" />
          <XAxis
            dataKey={chartData.catCol}
            tick={{ fontSize: 12, fill: 'hsl(var(--muted-foreground))' }}
            axisLine={false}
            tickLine={false}
          />
          <YAxis
            tick={{ fontSize: 12, fill: 'hsl(var(--muted-foreground))' }}
            axisLine={false}
            tickLine={false}
            tickFormatter={(val) => {
              if (val >= 1000000) return `${(val / 1000000).toFixed(1)}M`
              if (val >= 1000) return `${(val / 1000).toFixed(1)}k`
              return val
            }}
          />
          <Tooltip
            contentStyle={{
              backgroundColor: 'hsl(var(--popover))',
              borderColor: 'hsl(var(--border))',
              borderRadius: '0.5rem',
              color: 'hsl(var(--popover-foreground))',
              fontSize: '14px',
            }}
          />
          <Bar dataKey={chartData.numCol} fill="hsl(var(--primary))" radius={[4, 4, 0, 0]} maxBarSize={50} />
        </BarChart>
      </ResponsiveContainer>
    </div>
  )
}
