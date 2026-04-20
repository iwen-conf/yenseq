import { describe, expect, it } from 'vitest'

import {
  buildFailedImportCsv,
  accountStatusLabel,
  auditActionLabel,
  auditSummary,
  auditTargetLabel,
  buildReturnLineDrafts,
  detectRepairImportFile,
  formatMoney,
  formatPercentFromBps,
  isInternalSettlementAttachment,
  movementLabel,
  settlementAttachmentLabel,
  shouldDisplayDocumentDueAt,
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
    expect(shouldDisplayDocumentDueAt('DRAFT')).toBe(false)
    expect(shouldDisplayDocumentDueAt('PENDING_REVIEW')).toBe(false)
    expect(shouldDisplayDocumentDueAt('COMPLETED')).toBe(true)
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

  it('builds failed import csv with repair columns', () => {
    const csv = buildFailedImportCsv('products', [
      {
        row_no: 3,
        action: 'FAILED',
        name: '坏数据',
        message: '默认采购价格式错误',
        cells: {
          name: '坏数据',
          sku_code: 'BAD-001',
          category_name: '饮料',
          unit_name: '盒',
          default_purchase_price: 'abc',
          default_sale_price: '8.8',
          default_tax_rate: '13',
          low_stock_threshold: '4',
          status: 'active',
        },
      },
    ])

    expect(csv).toContain('cloudpsi-repair-template')
    expect(csv).toContain('kind=products')
    expect(csv).toContain('商品名称')
    expect(csv).toContain('错误说明')
    expect(csv).toContain('坏数据')
    expect(csv).toContain('默认采购价格式错误')
  })

  it('detects repair import file by embedded metadata', async () => {
    const file = new File([buildFailedImportCsv('products', [])], 'fixed.csv', { type: 'text/csv' })
    await expect(detectRepairImportFile(file, 'products')).resolves.toBe(true)
    await expect(detectRepairImportFile(file, 'suppliers')).resolves.toBe(false)
  })

  it('parses settlement attachment labels', () => {
    expect(isInternalSettlementAttachment('/api/v1/settlements/attachments/voucher-1.pdf?name=proof.pdf')).toBe(true)
    expect(settlementAttachmentLabel('/api/v1/settlements/attachments/voucher-1.pdf?name=proof.pdf')).toBe('proof.pdf')
    expect(settlementAttachmentLabel('https://example.com/files/slip.png')).toBe('slip.png')
  })

  it('formats audit labels and summaries', () => {
    expect(auditActionLabel('user.status_updated')).toBe('修改账号状态')
    expect(auditTargetLabel({
      id: 'log-1',
      action: 'user.status_updated',
      doc_type: 'User',
      doc_id: 'user-1',
      doc_no: 'staff@example.com',
      actor_id: 'owner-1',
      detail_json: '{"from_status":"active","to_status":"inactive"}',
      created_at: '2026-03-23T00:00:00Z',
    })).toBe('成员账号 · staff@example.com')
    expect(auditSummary({
      id: 'log-2',
      action: 'settlement.receipt_registered',
      doc_type: 'SettlementLedger',
      doc_id: 'ledger-1',
      doc_no: 'SO-001',
      actor_id: 'owner-1',
      detail_json: '{"amount_cents":1000,"amount_outstanding_cents":500,"attachment_count":2,"status":"PARTIAL"}',
      created_at: '2026-03-23T00:00:00Z',
    })).toBe('金额 ¥10.00 · 未结 ¥5.00 · 凭证 2 条 · 状态 部分结清')
  })
})
