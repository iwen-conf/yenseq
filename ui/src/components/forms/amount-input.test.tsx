import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { describe, expect, it, vi } from 'vitest'

import { AmountInput } from './amount-input'

function ControlledHarness({ onChange }: { onChange?: (cents: number | null) => void }) {
  const [value, setValue] = useState<number | null>(null)
  return (
    <AmountInput
      value={value}
      onChange={(next) => {
        setValue(next)
        onChange?.(next)
      }}
      placeholder="amount"
    />
  )
}

describe('AmountInput', () => {
  it('emits integer cents on numeric input', async () => {
    const onChange = vi.fn()
    render(<ControlledHarness onChange={onChange} />)
    const input = screen.getByPlaceholderText('amount')
    await userEvent.type(input, '12.34')
    expect(onChange).toHaveBeenLastCalledWith(1234)
  })

  it('clears value to null when input is emptied', async () => {
    const onChange = vi.fn()
    render(<ControlledHarness onChange={onChange} />)
    const input = screen.getByPlaceholderText('amount')
    await userEvent.type(input, '9')
    expect(onChange).toHaveBeenLastCalledWith(900)
    await userEvent.clear(input)
    expect(onChange).toHaveBeenLastCalledWith(null)
  })

  it('clamps to non-negative when allowNegative is false', async () => {
    const onChange = vi.fn()
    render(
      <AmountInput value={null} onChange={onChange} placeholder="amount" />,
    )
    const input = screen.getByPlaceholderText('amount')
    await userEvent.type(input, '-5')
    expect(onChange).not.toHaveBeenCalledWith(-500)
  })

  it('formats to two decimals on blur', async () => {
    render(<ControlledHarness />)
    const input = screen.getByPlaceholderText('amount') as HTMLInputElement
    await userEvent.type(input, '1.5')
    fireEvent.blur(input)
    expect(input.value).toBe('1.50')
  })
})
