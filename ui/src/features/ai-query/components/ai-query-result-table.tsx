import { useState, useMemo } from 'react'
import { ArrowDownIcon, ArrowUpIcon, ArrowUpDownIcon } from 'lucide-react'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import type { AIQueryResult } from '@/lib/api/resources/ai-query'

export function AIQueryResultTable({ result }: { result: AIQueryResult }) {
  const [sortCol, setSortCol] = useState<string | null>(null)
  const [sortDesc, setSortDesc] = useState(false)

  const sortedRows = useMemo(() => {
    if (!sortCol || !result.rows) return result.rows

    return [...result.rows].sort((a, b) => {
      const aVal = a[sortCol]
      const bVal = b[sortCol]

      if (aVal === bVal) return 0

      // Handle numbers
      if (typeof aVal === 'number' && typeof bVal === 'number') {
        return sortDesc ? bVal - aVal : aVal - bVal
      }

      // Handle strings and fallbacks
      const aStr = String(aVal ?? '')
      const bStr = String(bVal ?? '')
      
      return sortDesc ? bStr.localeCompare(aStr) : aStr.localeCompare(bStr)
    })
  }, [result.rows, sortCol, sortDesc])

  const handleSort = (col: string) => {
    if (sortCol === col) {
      if (sortDesc) {
        setSortCol(null)
        setSortDesc(false)
      } else {
        setSortDesc(true)
      }
    } else {
      setSortCol(col)
      setSortDesc(false)
    }
  }

  if (!result.rows || result.rows.length === 0) {
    return (
      <div className="rounded-xl border border-border bg-card py-12 text-center text-sm text-muted-foreground">
        未查询到任何数据
      </div>
    )
  }

  return (
    <div className="rounded-xl border border-border bg-card overflow-hidden shadow-sm">
      <div className="overflow-x-auto">
        <Table>
          <TableHeader className="bg-muted/50">
            <TableRow>
              {result.columns.map((col) => (
                <TableHead 
                  key={col}
                  className="cursor-pointer hover:bg-muted transition-colors whitespace-nowrap"
                  onClick={() => handleSort(col)}
                >
                  <div className="flex items-center gap-2">
                    {col}
                    {sortCol === col ? (
                      sortDesc ? <ArrowDownIcon className="size-3" /> : <ArrowUpIcon className="size-3" />
                    ) : (
                      <ArrowUpDownIcon className="size-3 text-muted-foreground/30" />
                    )}
                  </div>
                </TableHead>
              ))}
            </TableRow>
          </TableHeader>
          <TableBody>
            {sortedRows.map((row, idx) => (
              <TableRow key={idx}>
                {result.columns.map((col) => {
                  const val = row[col]
                  return (
                    <TableCell key={col} className="max-w-[300px] truncate" title={String(val ?? '')}>
                      {val !== null && val !== undefined ? String(val) : <span className="text-muted-foreground/50">-</span>}
                    </TableCell>
                  )
                })}
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
      <div className="border-t border-border px-4 py-2 text-xs text-muted-foreground bg-muted/20">
        共 {result.row_count} 条记录
      </div>
    </div>
  )
}
