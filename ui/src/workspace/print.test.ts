import { describe, expect, it, vi } from 'vitest'

import { buildPrintDocumentHtml, openDocumentPrintPreview } from './print'

describe('workspace print preview', () => {
  it('builds printable html with escaped content', () => {
    const html = buildPrintDocumentHtml({
      document_type: '采购入库单',
      document_no: 'PI-001',
      status_label: '已完成',
      summary: '杭州供应商 <script>',
      lines: [
        {
          product_name: '可乐 & 雪碧',
          qty: 3,
          unit_price: '¥3.20',
          note: '税额 < 1 元',
        },
      ],
      footer: '含税合计 ¥9.60',
    })

    expect(html).toContain('采购入库单')
    expect(html).toContain('PI-001')
    expect(html).toContain('打印此单')
    expect(html).toContain('可乐 &amp; 雪碧')
    expect(html).toContain('杭州供应商 &lt;script&gt;')
    expect(html).toContain('税额 &lt; 1 元')
  })

  it('opens preview window and writes printable html', () => {
    const open = vi.fn()
    const write = vi.fn()
    const focus = vi.fn()
    const previewWindow = {
      document: {
        open,
        write,
        close: vi.fn(),
      },
      focus,
    }
    const windowOpen = vi.spyOn(window, 'open').mockReturnValue(previewWindow as any)

    const opened = openDocumentPrintPreview({
      document_type: '销售出库单',
      document_no: 'SO-001',
      status_label: '待审核',
      summary: '零售客户 · 2026-03-23',
      lines: [{ product_name: '可乐', qty: 2 }],
    })

    expect(opened).toBe(true)
    expect(windowOpen).toHaveBeenCalled()
    expect(open).toHaveBeenCalledTimes(1)
    expect(write).toHaveBeenCalledTimes(1)
    expect(String(write.mock.calls[0]?.[0] || '')).toContain('销售出库单')
    expect(focus).toHaveBeenCalledTimes(1)

    windowOpen.mockRestore()
  })
})
