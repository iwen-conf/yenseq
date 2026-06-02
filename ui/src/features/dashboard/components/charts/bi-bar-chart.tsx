import { useMemo } from 'react'
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  Cell,
} from 'recharts'
import type { BISeriesPoint } from '../../types'

const COLORS = ['#8884d8', '#82ca9d', '#ffc658', '#ff7300', '#0088fe', '#00c49f', '#ffbb28', '#ff8042']

interface BIBarChartProps {
  data: BISeriesPoint[]
  onPointClick?: (point: BISeriesPoint) => void
}

export default function BIBarChart({ data, onPointClick }: BIBarChartProps) {
  const chartData = useMemo(() => {
    return data.map((p) => ({
      ...p,
      value: (p.value_cents ?? 0) / 100,
    }))
  }, [data])

  if (chartData.length === 0) {
    return (
      <div className="flex h-full items-center justify-center text-muted-foreground">
        暂无数据
      </div>
    )
  }

  return (
    <ResponsiveContainer width="100%" height="100%">
      <BarChart 
        data={chartData} 
        layout="vertical" 
        margin={{ top: 5, right: 30, left: 40, bottom: 5 }}
      >
        <CartesianGrid strokeDasharray="3 3" horizontal={true} vertical={false} stroke="hsl(var(--border))" />
        <XAxis type="number" hide />
        <YAxis
          dataKey="label"
          type="category"
          tick={{ fontSize: 12, fill: 'hsl(var(--muted-foreground))' }}
          width={100}
          axisLine={false}
          tickLine={false}
        />
        <Tooltip
          cursor={{ fill: 'hsl(var(--muted)/0.2)' }}
          contentStyle={{
            backgroundColor: 'hsl(var(--popover))',
            borderColor: 'hsl(var(--border))',
            borderRadius: '0.5rem',
            color: 'hsl(var(--popover-foreground))',
          }}
          formatter={(value: number) => [`¥${value.toLocaleString()}`, '金额']}
        />
        <Bar
          dataKey="value"
          fill="hsl(var(--primary))"
          radius={[0, 4, 4, 0]}
          onClick={(data: unknown) => {
             const d = data as { payload: BISeriesPoint }
             if (d && d.payload) {
               onPointClick?.(d.payload)
             }
          }}
          style={{ cursor: onPointClick ? 'pointer' : 'default' }}
        >
          {chartData.map((_, index) => (
            <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
          ))}
        </Bar>
      </BarChart>
    </ResponsiveContainer>
  )
}
