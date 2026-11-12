import { api } from './client'
import { getErrorMessage } from './envelope'

const OBJECT_URL_REVOKE_DELAY_MS = 60_000
const EXCEL_MIME_TYPE = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'

export type WorkbookSaveTarget = 'download'

export interface WorkbookSaveOptions {
  target?: WorkbookSaveTarget
}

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

export async function downloadWorkbook(
  path: string,
  params: Record<string, unknown> | undefined,
  fallbackFilename: string,
  _options: WorkbookSaveOptions = {},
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
    triggerFileDownload(blob, filename)
  } catch (err) {
    throw new Error(getErrorMessage(err, '下载失败，请稍后重试'))
  }
}
