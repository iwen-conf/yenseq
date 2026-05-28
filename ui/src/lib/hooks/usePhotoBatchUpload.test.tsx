import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import { usePhotoBatchUpload } from './usePhotoBatchUpload'

function HookHarness({ files }: { files: File[] }) {
  const { uploads, uploadPhotos, isUploading } = usePhotoBatchUpload('/api/mock-photo-upload')

  return (
    <div>
      <button type="button" onClick={() => void uploadPhotos(files)}>
        Upload photos
      </button>
      <div data-testid="upload-state">{isUploading ? 'uploading' : 'idle'}</div>
      <ul>
        {uploads.map((upload) => (
          <li key={upload.id}>
            {upload.file.name}:{upload.state}:{upload.remoteUrl ?? 'none'}:{upload.errorMessage ?? 'ok'}
          </li>
        ))}
      </ul>
    </div>
  )
}

describe('usePhotoBatchUpload', () => {
  it('uploads each file and surfaces remote URLs', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ url: '/uploads/front.png' }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ data: { path: '/uploads/detail.png' } }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
      )

    vi.stubGlobal('fetch', fetchMock)

    const files = [
      new File(['front'], 'front.png', { type: 'image/png' }),
      new File(['detail'], 'detail.png', { type: 'image/png' }),
    ]

    render(<HookHarness files={files} />)

    await userEvent.click(screen.getByRole('button', { name: 'Upload photos' }))

    await waitFor(() =>
      expect(screen.getByText('front.png:success:/uploads/front.png:ok')).toBeInTheDocument(),
    )
    expect(screen.getByText('detail.png:success:/uploads/detail.png:ok')).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })

  it('captures per-file upload failures', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ error: 'boom' }), {
          status: 500,
          headers: { 'Content-Type': 'application/json' },
        }),
      ),
    )

    const files = [new File(['receipt'], 'receipt.png', { type: 'image/png' })]
    render(<HookHarness files={files} />)

    await userEvent.click(screen.getByRole('button', { name: 'Upload photos' }))

    await waitFor(() =>
      expect(screen.getByText('receipt.png:error:none:Upload failed with status 500')).toBeInTheDocument(),
    )
  })
})
