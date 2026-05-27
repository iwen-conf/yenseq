import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { StatusPill } from './status-pill'

describe('StatusPill', () => {
  it('maps common status to Chinese label', () => {
    render(<StatusPill status="active" />)
    expect(screen.getByText('启用')).toBeInTheDocument()
  })

  it('uses custom map when provided', () => {
    render(<StatusPill status="created" map={{ created: { label: '新增', tone: 'success' } }} />)
    expect(screen.getByText('新增')).toBeInTheDocument()
  })

  it('falls back to raw value when unknown', () => {
    render(<StatusPill status="unmapped_state" />)
    expect(screen.getByText('unmapped_state')).toBeInTheDocument()
  })

  it('renders em-dash when status is empty', () => {
    render(<StatusPill status={null} />)
    expect(screen.getByText('—')).toBeInTheDocument()
  })
})
