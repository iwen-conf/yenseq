import { api } from './client'
import { getErrorMessage } from './envelope'

const OBJECT_URL_REVOKE_DELAY_MS = 60_000
const EXCEL_MIME_TYPE = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'

export type WorkbookSaveTarget = 'download' | 'cloud'

export interface WorkbookSaveOptions {
  target?: WorkbookSaveTarget
}

type LazyCatSavePicker = (options?: {
  suggestedName?: string
  types?: Array<{
    description?: string
    accept: Record<string, string[]>
  }>
}) => Promise<{
  createWritable: () => Promise<{
    write: (data: Blob) => Promise<void> | void
    close: () => Promise<void> | void
  }>
}>

/**
 * 从 `Content-Disposition` 解析文件名。
 * 后端可能返回 `filename=cloudpsi.xlsx` 或 `filename*=UTF-8''...`。
 */
export function parseDownloadFilename(disposition: string | undefined): string {
  if (!disposition) return ''
  const rfc5987 = /filename\*=(?:UTF-8'')?([^;]+)/i.exec(disposition)
  if (rfc5987 && rfc5987[1]) {
    try {
      return decodeURIComponent(rfc5987[1].trim().replace(/(^"|"$)/g, ''))
    } catch {
      /* ignore */
    }
  }
  const basic = /filename="?([^";]+)"?/i.exec(disposition)
  return basic && basic[1] ? basic[1].trim() : ''
}

function triggerFileDownload(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  setTimeout(() => URL.revokeObjectURL(url), OBJECT_URL_REVOKE_DELAY_MS)
}

export async function saveBlobToCloudDisk(blob: Blob, filename: string): Promise<void> {
  const picker = (window as Window & { showSaveFilePicker?: LazyCatSavePicker }).showSaveFilePicker
  if (!picker) {
    throw new Error('当前环境不支持保存到懒猫云盘，请在懒猫微服中使用')
  }

  const handle = await picker({
    suggestedName: filename,
    types: [
      {
        description: 'Excel 工作簿',
        accept: {
          [EXCEL_MIME_TYPE]: ['.xlsx'],
        },
      },
    ],
  })
  const writable = await handle.createWritable()
  await writable.write(blob)
  await writable.close()
}

export async function downloadWorkbook(
  path: string,
  params: Record<string, unknown> | undefined,
  fallbackFilename: string,
  options: WorkbookSaveOptions = {},
): Promise<void> {
  try {
    const res = await api.get<Blob>(path, {
      params,
      responseType: 'blob',
    })
    const disposition = res.headers['content-disposition'] as string | undefined
    const filename = parseDownloadFilename(disposition) || fallbackFilename
    const blob =
      res.data instanceof Blob
        ? res.data
        : new Blob([res.data as BlobPart], {
            type: EXCEL_MIME_TYPE,
          })
    if (options.target === 'cloud') {
      await saveBlobToCloudDisk(blob, filename)
    } else {
      triggerFileDownload(blob, filename)
    }
  } catch (err) {
    const fallbackMessage =
      options.target === 'cloud'
        ? '保存到云盘失败，请稍后重试'
        : '下载失败，请稍后重试'
    throw new Error(getErrorMessage(err, fallbackMessage))
  }
}
