/* eslint-disable @typescript-eslint/no-explicit-any */
import React, { useState, useRef } from 'react'
import { ScanBarcodeIcon, SearchIcon } from 'lucide-react'
import { useNavigate } from 'react-router'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { assetsApi } from '@/lib/api/resources/assets'

export interface BarcodeLookupInputProps {
  onLookupSuccess?: (assetId: string) => void
}

export function BarcodeLookupInput({ onLookupSuccess }: BarcodeLookupInputProps) {
  const [code, setCode] = useState('')
  const [loading, setLoading] = useState(false)
  const navigate = useNavigate()
  const inputRef = useRef<HTMLInputElement>(null)

  const handleLookup = async () => {
    const trimmed = code.trim()
    if (!trimmed) return
    
    setLoading(true)
    try {
      const res = await assetsApi.getAssetByCode(trimmed)
      if (res && res.asset) {
        if (onLookupSuccess) {
          onLookupSuccess(res.asset.id)
        } else {
          navigate(`/assets/registry/${res.asset.id}`)
        }
        setCode('')
      }
    } // eslint-disable-next-line @typescript-eslint/no-explicit-any
    catch (err: any) {
      if (err.response?.status === 404) {
        toast.error('未找到对应资产', { description: `条码: ${trimmed}` })
      } else {
        toast.error('查询失败')
      }
    } finally {
      setLoading(false)
    }
  }

  const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'Enter') {
      e.preventDefault()
      handleLookup()
    }
  }

  return (
    <div className="flex w-full max-w-sm items-center space-x-2">
      <div className="relative flex-1">
        <SearchIcon className="absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
        <Input
          ref={inputRef}
          type="text"
          placeholder="扫描或输入资产条码..."
          value={code}
          onChange={(e) => setCode(e.target.value)}
          onKeyDown={handleKeyDown}
          className="pl-9 pr-8"
          disabled={loading}
        />
        {/* Scan trigger slot for Brief 05 */}
        <Button 
          type="button" 
          variant="ghost" 
          size="icon" 
          className="absolute right-0 top-0 h-9 w-9 hover:bg-transparent"
          onClick={() => {
            // Brief 05 will wire the actual scanner here.
            // For now, focus input so user can type.
            inputRef.current?.focus()
            toast.info('扫码功能即将在 M3 阶段上线，请手动输入。')
          }}
        >
          <ScanBarcodeIcon className="h-4 w-4 text-muted-foreground" />
        </Button>
      </div>
    </div>
  )
}
