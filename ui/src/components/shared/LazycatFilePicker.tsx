import * as React from 'react'
import { FolderOpenIcon } from 'lucide-react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'

type LazycatFilePickerMode = 'file' | 'directory' | 'saveAs'
type LazycatFilePickerTable =
  | 'collect'
  | 'networkDir'
  | 'externalHardDrive'
  | 'appData'
  | 'fileMount'
  | 'localSync'

type LazycatFilePickerElement = HTMLElement & {
  type?: LazycatFilePickerMode
  title?: string | undefined
  rootpath?: string | undefined
  rootname?: string | undefined
  source?: string[] | undefined
  accept?: string | undefined
  extname?: string | undefined
  filterSelectVisible?: boolean
  confirmButtonTitle?: string | undefined
  saveNames?: string[] | undefined
  tableList?: LazycatFilePickerTable[] | undefined
  multiple?: boolean
  isModal?: boolean
  choiceFileOnly?: boolean
  choiceDirOnly?: boolean
  ignorePath?: string[]
}

interface LazycatFilePickerDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onFilesSelected: (files: File[], source?: string[]) => void
  type?: LazycatFilePickerMode
  title?: string | undefined
  accept?: string | undefined
  extname?: string | undefined
  multiple?: boolean | undefined
  filterSelectVisible?: boolean | undefined
  confirmButtonTitle?: string | undefined
  choiceFileOnly?: boolean | undefined
  choiceDirOnly?: boolean | undefined
  tableList?: LazycatFilePickerTable[] | undefined
}

interface LazycatFilePickerButtonProps
  extends Omit<React.ComponentProps<typeof Button>, 'onSelect' | 'onClick' | 'type'> {
  onFilesSelected: (files: File[], source?: string[]) => void
  title?: string | undefined
  accept?: string | undefined
  extname?: string | undefined
  multiple?: boolean | undefined
  filterSelectVisible?: boolean | undefined
  confirmButtonTitle?: string | undefined
  buttonLabel?: string | undefined
}

let pickerLoadPromise: Promise<unknown> | null = null

function ensureLazycatFilePickerLoaded() {
  pickerLoadPromise ??= import('@lazycatcloud/lzc-file-pickers')
  return pickerLoadPromise
}

function isLocalBrowserHost() {
  const host = window.location.hostname
  return host === 'localhost' || host === '127.0.0.1' || host === '::1'
}

function extractPickerFiles(event: Event): { files: File[]; source?: string[] | undefined } {
  const detail = (event as CustomEvent<unknown>).detail
  if (!Array.isArray(detail)) return { files: [] }

  const files = Array.isArray(detail[0])
    ? detail[0].filter((item): item is File => item instanceof File)
    : []
  const source = Array.isArray(detail[1])
    ? detail[1].filter((item): item is string => typeof item === 'string')
    : undefined

  return { files, source }
}

export function LazycatFilePickerDialog({
  open,
  onOpenChange,
  onFilesSelected,
  type = 'file',
  title = '从懒猫网盘选择文件',
  accept,
  extname,
  multiple = false,
  filterSelectVisible = false,
  confirmButtonTitle = '确认选择',
  choiceFileOnly = true,
  choiceDirOnly = false,
  tableList,
}: LazycatFilePickerDialogProps) {
  const elementRef = React.useRef<LazycatFilePickerElement | null>(null)
  const [ready, setReady] = React.useState(false)

  React.useEffect(() => {
    if (!open) {
      setReady(false)
      return
    }

    let active = true
    ensureLazycatFilePickerLoaded()
      .then(() => {
        if (active) setReady(true)
      })
      .catch((error) => {
        console.error(error)
        toast.error('懒猫网盘选择器加载失败')
        if (active) onOpenChange(false)
      })

    return () => {
      active = false
    }
  }, [onOpenChange, open])

  React.useEffect(() => {
    const element = elementRef.current
    if (!open || !ready || !element) return

    element.type = type
    element.title = title
    element.accept = accept
    element.extname = extname
    element.multiple = multiple
    element.isModal = true
    element.choiceFileOnly = choiceFileOnly
    element.choiceDirOnly = choiceDirOnly
    element.filterSelectVisible = filterSelectVisible
    element.confirmButtonTitle = confirmButtonTitle
    element.tableList = tableList
  }, [
    accept,
    choiceDirOnly,
    choiceFileOnly,
    confirmButtonTitle,
    extname,
    filterSelectVisible,
    multiple,
    open,
    ready,
    tableList,
    title,
    type,
  ])

  React.useEffect(() => {
    const element = elementRef.current
    if (!open || !ready || !element) return

    const handleSubmit = (event: Event) => {
      const { files, source } = extractPickerFiles(event)
      if (files.length > 0) {
        onFilesSelected(files, source)
      }
      onOpenChange(false)
    }
    const handleClose = () => onOpenChange(false)

    element.addEventListener('submit', handleSubmit)
    element.addEventListener('close', handleClose)
    return () => {
      element.removeEventListener('submit', handleSubmit)
      element.removeEventListener('close', handleClose)
    }
  }, [onFilesSelected, onOpenChange, open, ready])

  if (!open || !ready) return null

  return React.createElement('lzc-file-picker', { ref: elementRef })
}

export function LazycatFilePickerButton({
  onFilesSelected,
  title,
  accept,
  extname,
  multiple,
  filterSelectVisible,
  confirmButtonTitle,
  buttonLabel = '懒猫网盘',
  disabled,
  variant = 'outline',
  children,
  ...buttonProps
}: LazycatFilePickerButtonProps) {
  const [open, setOpen] = React.useState(false)

  const handleClick = () => {
    if (isLocalBrowserHost()) {
      toast.info('请在懒猫微服环境中使用懒猫网盘选择文件')
      return
    }
    setOpen(true)
  }

  return (
    <>
      <Button
        {...buttonProps}
        type="button"
        variant={variant}
        disabled={disabled}
        onClick={handleClick}
      >
        <FolderOpenIcon className="size-4" aria-hidden="true" />
        {children ?? buttonLabel}
      </Button>
      <LazycatFilePickerDialog
        open={open}
        onOpenChange={setOpen}
        onFilesSelected={onFilesSelected}
        title={title}
        accept={accept}
        extname={extname}
        multiple={multiple}
        filterSelectVisible={filterSelectVisible}
        confirmButtonTitle={confirmButtonTitle}
      />
    </>
  )
}
