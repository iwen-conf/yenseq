import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { AmountDisplay } from './amount-display'

describe('AmountDisplay', () => {
  it('formats cents to currency by default', () => {
    render(<AmountDisplay value={1234567} />)
    expect(screen.getByText(/12,345/)).toBeInTheDocument()
  })

  it('renders 0 when value is null', () => {
    render(<AmountDisplay value={null} />)
    expect(screen.getByText(/0\.00/)).toBeInTheDocument()
  })

  it('absolute mode strips negative sign', () => {
    render(<AmountDisplay value={-500} negativeBehavior="absolute" />)
    expect(screen.queryByText(/-/)).not.toBeInTheDocument()
  })

  it('marks negative styling when allow behavior', () => {
    render(<AmountDisplay value={-500} />)
    const node = screen.getByText((content) => content.includes('5.00'))
    expect(node).toHaveAttribute('data-negative')
  })
})
