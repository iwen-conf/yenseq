/* eslint-disable @typescript-eslint/no-explicit-any */
import { useState, useMemo, useEffect } from 'react'
import { cn } from '@/lib/utils'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { assetsApi, type AssetCategory } from '@/lib/api/resources/assets'

export interface CategoryTreePickerProps {
  value?: string | undefined
  onChange?: (value: string) => void
  disabled?: boolean
  className?: string
  placeholder?: string
}

export function CategoryTreePicker({
  value,
  onChange,
  disabled,
  className,
  placeholder = '选择类目...',
}: CategoryTreePickerProps) {
  const [categories, setCategories] = useState<AssetCategory[]>([])
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    setLoading(true)
    assetsApi.listCategories()
      .then(res => setCategories(res.items || []))
      .catch(console.error)
      .finally(() => setLoading(false))
  }, [])

  const treeOptions = useMemo(() => {
    // Sort by path for hierarchical display
    const sorted = [...categories].sort((a, b) => a.path.localeCompare(b.path))
    return sorted.map(c => ({
      ...c,
      label: c.name,
      // prefix spaces based on depth for visual tree
      displayName: '\u00A0\u00A0\u00A0\u00A0'.repeat(c.depth) + c.name
    }))
  }, [categories])

  return (
    <Select {...(value !== undefined ? { value } : {})} {...(onChange ? { onValueChange: onChange } : {})} disabled={disabled || loading}>
      <SelectTrigger className={cn('w-full', className)}>
        <SelectValue placeholder={loading ? '加载中...' : placeholder} />
      </SelectTrigger>
      <SelectContent>
        {treeOptions.map(cat => (
          <SelectItem key={cat.id} value={cat.id}>
            {cat.displayName}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
