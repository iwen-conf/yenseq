import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { PhotoUploader } from './PhotoUploader'

describe('PhotoUploader', () => {
  const createObjectURL = vi.fn()
  const revokeObjectURL = vi.fn()

  beforeEach(() => {
    createObjectURL.mockReset()
    revokeObjectURL.mockReset()
    createObjectURL
      .mockReturnValueOnce('blob:photo-1')
      .mockReturnValueOnce('blob:photo-2')
      .mockReturnValueOnce('blob:photo-3')

    Object.defineProperty(URL, 'createObjectURL', {
      configurable: true,
      value: createObjectURL,
    })
    Object.defineProperty(URL, 'revokeObjectURL', {
      configurable: true,
      value: revokeObjectURL,
    })
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('adds previews, promotes a photo to first, and removes previews', async () => {
    const onChange = vi.fn()
    render(<PhotoUploader onChange={onChange} maxFiles={3} />)

    const input = screen.getByTestId('photo-upload-input')
    const firstPhoto = new File(['first'], 'front.png', { type: 'image/png' })
    const secondPhoto = new File(['second'], 'detail.png', { type: 'image/png' })

    await userEvent.upload(input, [firstPhoto, secondPhoto])

    expect(onChange).toHaveBeenLastCalledWith([firstPhoto, secondPhoto])
    expect(screen.getByText('Primary')).toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Make detail.png the primary photo' }))
    expect(onChange).toHaveBeenLastCalledWith([secondPhoto, firstPhoto])

    await userEvent.click(screen.getByRole('button', { name: 'Remove detail.png' }))
    expect(onChange).toHaveBeenLastCalledWith([firstPhoto])
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:photo-2')
  })

  it('shows validation feedback when size or count limits are exceeded', async () => {
    render(<PhotoUploader maxFiles={1} maxFileSizeBytes={4} />)

    const input = screen.getByTestId('photo-upload-input')
    const oversized = new File(['12345'], 'large.png', { type: 'image/png' })
    const extra = new File(['1'], 'extra.png', { type: 'image/png' })

    await userEvent.upload(input, [oversized, extra])

    expect(screen.getByRole('alert')).toHaveTextContent(/large\.png exceeds/i)

    await userEvent.upload(input, [extra])
    expect(screen.getByText('1 / 1 selected')).toBeInTheDocument()
  })

  it('revokes preview URLs on unmount', async () => {
    const { unmount } = render(<PhotoUploader />)

    const input = screen.getByTestId('photo-upload-input')
    const file = new File(['image'], 'proof.png', { type: 'image/png' })

    await userEvent.upload(input, file)
    unmount()

    expect(revokeObjectURL).toHaveBeenCalledWith('blob:photo-1')
  })
})
