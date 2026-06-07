import { describe, expect, it } from 'vitest'

import {
  canonicalBusinessObjectType,
  formatBusinessObjectType,
  formatDocumentType,
  formatStockMovementType,
} from './business-labels'

describe('business label formatters', () => {
  it('formats document type variants to Chinese', () => {
    expect(formatDocumentType('PurchaseInbound')).toBe('采购入库')
    expect(formatDocumentType('purchase_return')).toBe('采购退货')
    expect(formatDocumentType('stock-adjust')).toBe('调整单')
  })

  it('formats stock movement types to Chinese', () => {
    expect(formatStockMovementType('INBOUND_PURCHASE')).toBe('采购入库')
    expect(formatStockMovementType('OUTBOUND_PURCHASE_RETURN')).toBe('采购退货出库')
    expect(formatStockMovementType('STORE_TRANSFER_IN')).toBe('门店调拨入库')
  })

  it('formats business object types to Chinese', () => {
    expect(formatBusinessObjectType('OrderRequest')).toBe('订货申请')
    expect(formatBusinessObjectType('StockDamage')).toBe('库存报损')
    expect(formatBusinessObjectType('User')).toBe('成员账号')
  })

  it('keeps unknown values as fallback', () => {
    expect(formatDocumentType('UnknownDocument')).toBe('UnknownDocument')
    expect(formatBusinessObjectType(null)).toBe('—')
  })

  it('canonicalizes Chinese business object input for filters and routing', () => {
    expect(canonicalBusinessObjectType('采购入库')).toBe('PurchaseInbound')
    expect(canonicalBusinessObjectType('成员账号')).toBe('User')
    expect(canonicalBusinessObjectType('PurchaseInbound')).toBe('PurchaseInbound')
  })
})
