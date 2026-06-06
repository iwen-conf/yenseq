import * as React from 'react'
import { ArrowUpToLineIcon, ImagePlusIcon, Trash2Icon } from 'lucide-react'

import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils/cn'
import { LazycatFilePickerButton } from './LazycatFilePicker'

const DEFAULT_MAX_FILE_SIZE_BYTES = 5 * 1024 * 1024

interface PhotoPreview {
  file: File
  previewUrl: string
}

export interface PhotoUploaderProps {
  value?: File[]
  defaultValue?: File[]
  onChange?: (files: File[]) => void
  maxFiles?: number
  maxFileSizeBytes?: number
  className?: string
  accept?: string
  disabled?: boolean
  buttonLabel?: string
}

function formatFileSize(bytes: number): string {
  if (bytes >= 1024 * 1024) {
    return `${Math.round((bytes / (1024 * 1024)) * 10) / 10} MB`
  }
  return `${Math.round(bytes / 1024)} KB`
}

function usePreviewUrls(files: readonly File[]): PhotoPreview[] {
  const objectUrlMapRef = React.useRef(new Map<File, string>())

  React.useEffect(() => {
    const nextMap = new Map<File, string>()

    for (const file of files) {
      const existingUrl = objectUrlMapRef.current.get(file)
      nextMap.set(file, existingUrl ?? URL.createObjectURL(file))
    }

    for (const [file, objectUrl] of objectUrlMapRef.current) {
      if (!nextMap.has(file)) {
        URL.revokeObjectURL(objectUrl)
      }
    }

    objectUrlMapRef.current = nextMap
  }, [files])

  React.useEffect(() => {
    return () => {
      for (const objectUrl of objectUrlMapRef.current.values()) {
        URL.revokeObjectURL(objectUrl)
      }
      objectUrlMapRef.current.clear()
    }
  }, [])

  return React.useMemo(
    () =>
      files.map((file) => ({
        file,
        previewUrl: objectUrlMapRef.current.get(file) ?? '',
      })),
    [files],
  )
}

export function PhotoUploader({
  value,
  defaultValue = [],
  onChange,
  maxFiles = 10,
  maxFileSizeBytes = DEFAULT_MAX_FILE_SIZE_BYTES,
  className,
  accept = 'image/*',
  disabled = false,
  buttonLabel = 'Add photos',
}: PhotoUploaderProps) {
  const isControlled = value !== undefined
  const [internalFiles, setInternalFiles] = React.useState<File[]>(defaultValue)
  const [message, setMessage] = React.useState<string | null>(null)
  const inputId = React.useId()
  const inputRef = React.useRef<HTMLInputElement>(null)

  const files = isControlled ? value : internalFiles
  const previews = usePreviewUrls(files)

  const updateFiles = React.useCallback(
    (nextFiles: File[]) => {
      if (!isControlled) {
        setInternalFiles(nextFiles)
      }
      onChange?.(nextFiles)
    },
    [isControlled, onChange],
  )

  const addFiles = React.useCallback(
    (selectedFiles: File[]) => {
      if (selectedFiles.length === 0) return

      const acceptedFiles: File[] = []
      const errors: string[] = []
      const remainingSlots = Math.max(0, maxFiles - files.length)

      if (remainingSlots === 0) {
        setMessage(`You can upload up to ${maxFiles} photos.`)
        return
      }

      for (const file of selectedFiles) {
        if (acceptedFiles.length >= remainingSlots) {
          errors.push(`Only ${remainingSlots} more photo${remainingSlots === 1 ? '' : 's'} can be added.`)
          break
        }

        if (file.size > maxFileSizeBytes) {
          errors.push(`${file.name} exceeds the ${formatFileSize(maxFileSizeBytes)} limit.`)
          continue
        }

        acceptedFiles.push(file)
      }

      if (acceptedFiles.length > 0) {
        updateFiles([...files, ...acceptedFiles])
      }

      setMessage(errors[0] ?? null)
    },
    [files, maxFileSizeBytes, maxFiles, updateFiles],
  )

  const handleFileSelection = React.useCallback(
    (event: React.ChangeEvent<HTMLInputElement>) => {
      const selectedFiles = Array.from(event.target.files ?? [])
      addFiles(selectedFiles)
      event.target.value = ''
    },
    [addFiles],
  )

  const handleRemove = React.useCallback(
    (index: number) => {
      updateFiles(files.filter((_, currentIndex) => currentIndex !== index))
      setMessage(null)
    },
    [files, updateFiles],
  )

  const handlePromote = React.useCallback(
    (index: number) => {
      if (index === 0) return

      const nextFiles = [...files]
      const [selectedFile] = nextFiles.splice(index, 1)
      if (!selectedFile) return
      nextFiles.unshift(selectedFile)
      updateFiles(nextFiles)
      setMessage(null)
    },
    [files, updateFiles],
  )

  return (
    <div className={cn('flex flex-col gap-4', className)}>
      <div className="flex items-center justify-between gap-3">
        <div className="space-y-1">
          <p className="text-sm font-medium text-foreground">
            {files.length} / {maxFiles} selected
          </p>
          <p className="text-xs text-muted-foreground">
            JPG, PNG, or HEIC up to {formatFileSize(maxFileSizeBytes)} each.
          </p>
        </div>
        <input
          id={inputId}
          ref={inputRef}
          type="file"
          accept={accept}
          multiple
          className="sr-only"
          onChange={handleFileSelection}
          disabled={disabled || files.length >= maxFiles}
          data-testid="photo-upload-input"
        />
        <div className="flex flex-wrap items-center justify-end gap-2">
          <LazycatFilePickerButton
            title="从懒猫网盘选择图片"
            accept={accept}
            multiple
            filterSelectVisible
            onFilesSelected={addFiles}
            disabled={disabled || files.length >= maxFiles}
            buttonLabel="懒猫网盘"
          />
          <Button
            type="button"
            variant="outline"
            className="border-dashed"
            onClick={() => inputRef.current?.click()}
            disabled={disabled || files.length >= maxFiles}
          >
            <ImagePlusIcon className="size-4" />
            {buttonLabel}
          </Button>
        </div>
      </div>

      {message ? (
        <p role="alert" className="rounded-md border border-destructive/30 bg-destructive/5 px-3 py-2 text-sm text-destructive">
          {message}
        </p>
      ) : null}

      {previews.length > 0 ? (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
          {previews.map((preview, index) => (
            <figure
              key={`${preview.file.name}-${preview.file.lastModified}-${preview.file.size}`}
              className="group relative overflow-hidden rounded-xl border bg-muted/40"
            >
              <div className="aspect-square">
                <img
                  src={preview.previewUrl || undefined}
                  alt={`Preview ${index + 1}: ${preview.file.name}`}
                  className="h-full w-full object-cover"
                />
              </div>
              <figcaption className="space-y-1 border-t bg-background/90 px-3 py-2">
                <div className="flex items-center justify-between gap-2">
                  <span className="truncate text-sm font-medium text-foreground">{preview.file.name}</span>
                  {index === 0 ? (
                    <span className="rounded-full bg-primary/10 px-2 py-0.5 text-[11px] font-semibold uppercase tracking-wide text-primary">
                      Primary
                    </span>
                  ) : null}
                </div>
                <p className="text-xs text-muted-foreground">{formatFileSize(preview.file.size)}</p>
              </figcaption>
              <div className="absolute inset-x-3 top-3 flex justify-end gap-2 opacity-0 transition-opacity group-hover:opacity-100 group-focus-within:opacity-100">
                {index > 0 ? (
                  <Button
                    type="button"
                    size="icon-sm"
                    variant="secondary"
                    className="rounded-full shadow-sm"
                    onClick={() => handlePromote(index)}
                    aria-label={`Make ${preview.file.name} the primary photo`}
                  >
                    <ArrowUpToLineIcon className="size-4" />
                  </Button>
                ) : null}
                <Button
                  type="button"
                  size="icon-sm"
                  variant="destructive"
                  className="rounded-full shadow-sm"
                  onClick={() => handleRemove(index)}
                  aria-label={`Remove ${preview.file.name}`}
                >
                  <Trash2Icon className="size-4" />
                </Button>
              </div>
            </figure>
          ))}
        </div>
      ) : (
        <label
          htmlFor={inputId}
          className={cn(
            'flex min-h-44 cursor-pointer flex-col items-center justify-center gap-3 rounded-2xl border border-dashed border-border bg-muted/30 px-6 text-center transition-colors',
            disabled ? 'cursor-not-allowed opacity-60' : 'hover:border-primary/50 hover:bg-muted/50',
          )}
        >
          <ImagePlusIcon className="size-10 text-muted-foreground" aria-hidden="true" />
          <div className="space-y-1">
            <p className="text-sm font-medium text-foreground">Upload photos for this form</p>
            <p className="text-sm text-muted-foreground">
              Choose one or more images, then promote the best shot to the first slot.
            </p>
          </div>
        </label>
      )}
    </div>
  )
}
