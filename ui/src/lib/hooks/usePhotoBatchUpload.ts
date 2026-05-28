import { useCallback, useMemo, useState } from 'react'

export type PhotoUploadState = 'idle' | 'uploading' | 'success' | 'error'

export interface PhotoUploadItem {
  id: string
  file: File
  progress: number
  state: PhotoUploadState
  remoteUrl: string | null
  errorMessage: string | null
}

export interface PhotoUploadResult {
  file: File
  remoteUrl: string | null
  error: Error | null
}

function toUploadId(file: File): string {
  return `${file.name}-${file.size}-${file.lastModified}`
}

function extractRemoteUrl(payload: unknown): string | null {
  if (!payload || typeof payload !== 'object') return null

  const record = payload as Record<string, unknown>
  if (typeof record.url === 'string') return record.url
  if (typeof record.path === 'string') return record.path

  if (record.data && typeof record.data === 'object') {
    const nested = record.data as Record<string, unknown>
    if (typeof nested.url === 'string') return nested.url
    if (typeof nested.path === 'string') return nested.path
  }

  return null
}

function updateUploadAt(
  items: PhotoUploadItem[],
  index: number,
  updater: (item: PhotoUploadItem) => PhotoUploadItem,
): PhotoUploadItem[] {
  return items.map((item, currentIndex) => (currentIndex === index ? updater(item) : item))
}

export function usePhotoBatchUpload(endpoint: string) {
  const [uploads, setUploads] = useState<PhotoUploadItem[]>([])

  const uploadPhotos = useCallback(
    async (files: readonly File[]): Promise<PhotoUploadResult[]> => {
      const queuedUploads = files.map((file) => ({
        id: toUploadId(file),
        file,
        progress: 0,
        state: 'idle' as const,
        remoteUrl: null,
        errorMessage: null,
      }))

      setUploads(queuedUploads)

      return Promise.all(
        queuedUploads.map(async (queuedUpload, index) => {
          setUploads((currentUploads) =>
            updateUploadAt(currentUploads, index, (item) => ({
              ...item,
              state: 'uploading',
            })),
          )

          try {
            const formData = new FormData()
            formData.append('file', queuedUpload.file, queuedUpload.file.name)

            const response = await fetch(endpoint, {
              method: 'POST',
              body: formData,
            })

            if (!response.ok) {
              throw new Error(`Upload failed with status ${response.status}`)
            }

            const payload = (await response.json()) as unknown
            const remoteUrl = extractRemoteUrl(payload)

            setUploads((currentUploads) =>
              updateUploadAt(currentUploads, index, (item) => ({
                ...item,
                progress: 100,
                state: 'success',
                remoteUrl,
                errorMessage: null,
              })),
            )

            return {
              file: queuedUpload.file,
              remoteUrl,
              error: null,
            }
          } catch (error) {
            const resolvedError =
              error instanceof Error ? error : new Error(typeof error === 'string' ? error : 'Upload failed')

            setUploads((currentUploads) =>
              updateUploadAt(currentUploads, index, (item) => ({
                ...item,
                state: 'error',
                errorMessage: resolvedError.message,
              })),
            )

            return {
              file: queuedUpload.file,
              remoteUrl: null,
              error: resolvedError,
            }
          }
        }),
      )
    },
    [endpoint],
  )

  const reset = useCallback(() => {
    setUploads([])
  }, [])

  const isUploading = useMemo(
    () => uploads.some((upload) => upload.state === 'uploading'),
    [uploads],
  )

  return {
    uploads,
    uploadPhotos,
    reset,
    isUploading,
  }
}
