import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { DateTimeDisplay } from './datetime-display'

describe('DateTimeDisplay', () => {
  it('renders dash when value is empty', () => {
    render(<DateTimeDisplay value={null} />)
    expect(screen.getByText('—')).toBeInTheDocument()
  })

  it('renders date only when mode=date', () => {
    render(<DateTimeDisplay value="2026-05-27T10:00:00Z" mode="date" />)
    expect(screen.getByText(/2026-05-27/)).toBeInTheDocument()
  })

  it('keeps absolute time as tooltip when relative', () => {
    render(<DateTimeDisplay value="2026-05-27T10:00:00Z" mode="relative" />)
    const time = screen.getByRole('time')
    expect(time).toHaveAttribute('title')
  })
})
