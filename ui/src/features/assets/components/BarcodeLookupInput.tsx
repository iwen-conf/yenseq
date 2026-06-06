import { useCallback, useEffect, useRef, useState, type KeyboardEvent } from 'react'
import { BrowserMultiFormatReader, type IScannerControls } from '@zxing/browser'
import { ScanBarcodeIcon, SearchIcon } from 'lucide-react'
import { useNavigate } from '@/lib/router'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { assetsApi } from '@/lib/api/resources/assets'

export interface BarcodeLookupInputProps {
  onLookupSuccess?: (assetId: string) => void
}

export function BarcodeLookupInput({ onLookupSuccess }: BarcodeLookupInputProps) {
  const [code, setCode] = useState('')
  const [loading, setLoading] = useState(false)
  const [scanOpen, setScanOpen] = useState(false)
  const [scanError, setScanError] = useState('')
  const navigate = useNavigate()
  const inputRef = useRef<HTMLInputElement>(null)
  const videoRef = useRef<HTMLVideoElement>(null)
  const controlsRef = useRef<IScannerControls | null>(null)

  const lookupAsset = useCallback(async (rawCode: string) => {
    const trimmed = rawCode.trim()
    if (!trimmed) return

    setLoading(true)
    try {
      const res = await assetsApi.getAssetByCode(trimmed)
      if (res?.asset) {
        if (onLookupSuccess) {
          onLookupSuccess(res.asset.id)
        } else {
          navigate(`/assets/registry/${res.asset.id}`)
        }
        setCode('')
      }
    } catch (err: unknown) {
      if (isNotFoundError(err)) {
        toast.error('未找到对应资产', { description: `条码: ${trimmed}` })
      } else {
        toast.error('查询失败')
      }
    } finally {
      setLoading(false)
    }
  }, [navigate, onLookupSuccess])

  useEffect(() => {
    if (!scanOpen) {
      controlsRef.current?.stop()
      controlsRef.current = null
      return
    }

    let disposed = false
    setScanError('')

    const reader = new BrowserMultiFormatReader()
    reader
      .decodeFromVideoDevice(undefined, videoRef.current ?? undefined, (result) => {
        const scanned = result?.getText().trim()
        if (!scanned || disposed) return
        disposed = true
        controlsRef.current?.stop()
        controlsRef.current = null
        setScanOpen(false)
        setCode(scanned)
        lookupAsset(scanned)
      })
      .then((controls) => {
        if (disposed) {
          controls.stop()
        } else {
          controlsRef.current = controls
        }
      })
      .catch(() => {
        setScanError('无法打开摄像头，请检查浏览器权限。')
      })

    return () => {
      disposed = true
      controlsRef.current?.stop()
      controlsRef.current = null
    }
  }, [lookupAsset, scanOpen])

  const handleLookup = () => {
    lookupAsset(code)
  }

  const handleKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'Enter') {
      event.preventDefault()
      handleLookup()
    }
  }

  return (
    <>
      <div className="flex w-full max-w-sm items-center space-x-2">
        <div className="relative flex-1">
          <SearchIcon className="absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
          <Input
            ref={inputRef}
            type="text"
            placeholder="扫描或输入资产条码..."
            value={code}
            onChange={(event) => setCode(event.target.value)}
            onKeyDown={handleKeyDown}
            className="pl-9 pr-8"
            disabled={loading}
          />
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="absolute right-0 top-0 h-9 w-9 hover:bg-transparent"
            onClick={() => setScanOpen(true)}
            disabled={loading}
            aria-label="扫描资产条码"
          >
            <ScanBarcodeIcon className="h-4 w-4 text-muted-foreground" />
          </Button>
        </div>
      </div>

      <Dialog open={scanOpen} onOpenChange={setScanOpen}>
        <DialogContent className="sm:max-w-xl">
          <DialogHeader>
            <DialogTitle>扫描资产条码</DialogTitle>
            <DialogDescription>识别成功后会自动打开资产详情。</DialogDescription>
          </DialogHeader>
          <div className="overflow-hidden rounded-lg border bg-black">
            <video
              ref={videoRef}
              className="aspect-video w-full object-cover"
              muted
              playsInline
            />
          </div>
          {scanError ? (
            <p className="text-sm text-destructive">{scanError}</p>
          ) : (
            <p className="text-sm text-muted-foreground">正在等待条码进入取景框...</p>
          )}
        </DialogContent>
      </Dialog>
    </>
  )
}

function isNotFoundError(err: unknown): boolean {
  if (typeof err !== 'object' || err === null || !('response' in err)) return false
  const response = (err as { response?: { status?: unknown } }).response
  return response?.status === 404
}
