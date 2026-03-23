import { describe, expect, it } from 'vitest'

import {
  accountStatusLabel,
  buildReturnLineDrafts,
  formatMoney,
  formatPercentFromBps,
  movementLabel,
  statusLabel,
} from './helpers'

describe('workspace helpers', () => {
  it('formats money in yuan with two decimals', () => {
    expect(formatMoney(12345)).toBe('¥123.45')
    expect(formatMoney(0)).toBe('¥0.00')
  })

  it('formats percent from basis points', () => {
    expect(formatPercentFromBps(1300)).toBe('13.00%')
    expect(formatPercentFromBps()).toBe('0.00%')
  })

  it('maps movement and status labels', () => {
    expect(movementLabel('OUTBOUND_PURCHASE_RETURN')).toBe('采购退货')
    expect(movementLabel('INBOUND_SALES_RETURN')).toBe('销售退货')
    expect(statusLabel('PENDING_REVIEW')).toBe('待审核')
    expect(statusLabel('UNKNOWN_CODE')).toBe('UNKNOWN_CODE')
    expect(accountStatusLabel('active')).toBe('启用中')
    expect(accountStatusLabel('inactive')).toBe('已停用')
  })

  it('builds return line drafts from source lines', () => {
    expect(
      buildReturnLineDrafts([
        { id: 'line-1', product_name: '可乐', qty: 4 },
        { id: 'line-2', product_name: '雪碧', qty: 2 },
      ]),
    ).toEqual([
      { source_line_id: 'line-1', product_name: '可乐', max_qty: 4, qty: '4' },
      { source_line_id: 'line-2', product_name: '雪碧', max_qty: 2, qty: '2' },
    ])
  })
})
