export type PrintableDocumentLine = {
  product_name: string
  qty: string | number
  unit_price?: string
  note?: string
}

export type PrintableDocument = {
  document_type: string
  document_no: string
  status_label: string
  summary: string
  lines: PrintableDocumentLine[]
  footer?: string
}

function escapeHtml(value: string) {
  return value
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;')
}

export function buildPrintDocumentHtml(doc: PrintableDocument) {
  const renderedLines = doc.lines.length > 0
    ? doc.lines.map((line, index) => `
        <tr>
          <td>${index + 1}</td>
          <td>${escapeHtml(line.product_name)}</td>
          <td>${escapeHtml(String(line.qty))}</td>
          <td>${escapeHtml(line.unit_price || '-')}</td>
          <td>${escapeHtml(line.note || '-')}</td>
        </tr>
      `).join('')
    : `
      <tr>
        <td colspan="5" class="empty">暂无明细</td>
      </tr>
    `

  return `<!DOCTYPE html>
<html lang="zh-CN">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>${escapeHtml(doc.document_no)} - 打印预览</title>
    <style>
      :root {
        color-scheme: light;
        --ink: #111827;
        --muted: #6b7280;
        --line: #d1d5db;
        --panel: #f8fafc;
        --accent: #0f766e;
      }

      * {
        box-sizing: border-box;
      }

      body {
        margin: 0;
        background: #e5e7eb;
        color: var(--ink);
        font-family: "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif;
      }

      .shell {
        max-width: 980px;
        margin: 0 auto;
        padding: 24px;
      }

      .toolbar {
        display: flex;
        justify-content: flex-end;
        gap: 12px;
        margin-bottom: 16px;
      }

      .toolbar button {
        border: 1px solid var(--line);
        background: white;
        color: var(--ink);
        border-radius: 999px;
        padding: 10px 18px;
        cursor: pointer;
        font-size: 14px;
      }

      .toolbar .primary {
        background: var(--accent);
        border-color: var(--accent);
        color: white;
      }

      .sheet {
        background: white;
        border-radius: 24px;
        padding: 40px;
        box-shadow: 0 24px 60px rgba(15, 23, 42, 0.12);
      }

      .brand {
        font-size: 13px;
        letter-spacing: 0.18em;
        text-transform: uppercase;
        color: var(--accent);
      }

      .headline {
        display: flex;
        justify-content: space-between;
        align-items: flex-start;
        gap: 16px;
        margin-top: 12px;
      }

      h1 {
        margin: 0;
        font-size: 32px;
        line-height: 1.15;
      }

      .meta {
        margin-top: 6px;
        color: var(--muted);
        font-size: 14px;
        line-height: 1.7;
      }

      .badge {
        border: 1px solid var(--line);
        background: var(--panel);
        border-radius: 999px;
        padding: 8px 14px;
        font-size: 13px;
        white-space: nowrap;
      }

      .summary {
        margin-top: 24px;
        border: 1px solid var(--line);
        border-radius: 18px;
        background: var(--panel);
        padding: 16px 18px;
        font-size: 14px;
        line-height: 1.7;
      }

      table {
        width: 100%;
        border-collapse: collapse;
        margin-top: 24px;
        font-size: 14px;
      }

      th, td {
        border: 1px solid var(--line);
        padding: 12px 10px;
        vertical-align: top;
        text-align: left;
      }

      th {
        background: var(--panel);
        font-weight: 600;
      }

      td.empty {
        text-align: center;
        color: var(--muted);
      }

      .footer {
        margin-top: 20px;
        border: 1px solid var(--line);
        border-radius: 18px;
        padding: 16px 18px;
        font-size: 14px;
        line-height: 1.7;
      }

      .print-meta {
        margin-top: 18px;
        color: var(--muted);
        font-size: 12px;
      }

      @media print {
        body {
          background: white;
        }

        .shell {
          max-width: none;
          padding: 0;
        }

        .toolbar {
          display: none;
        }

        .sheet {
          box-shadow: none;
          border-radius: 0;
          padding: 0;
        }
      }
    </style>
  </head>
  <body>
    <div class="shell">
      <div class="toolbar">
        <button class="primary" onclick="window.print()">打印此单</button>
        <button onclick="window.close()">关闭预览</button>
      </div>
      <article class="sheet">
        <div class="brand">CloudPSI Print Preview</div>
        <div class="headline">
          <div>
            <h1>${escapeHtml(doc.document_type)}</h1>
            <div class="meta">单号 ${escapeHtml(doc.document_no)}</div>
          </div>
          <div class="badge">${escapeHtml(doc.status_label)}</div>
        </div>
        <div class="summary">${escapeHtml(doc.summary)}</div>
        <table>
          <thead>
            <tr>
              <th style="width: 52px;">序号</th>
              <th>商品</th>
              <th style="width: 92px;">数量</th>
              <th style="width: 120px;">单价</th>
              <th>说明</th>
            </tr>
          </thead>
          <tbody>${renderedLines}</tbody>
        </table>
        ${doc.footer ? `<div class="footer">${escapeHtml(doc.footer)}</div>` : ''}
        <div class="print-meta">生成时间 ${escapeHtml(new Date().toLocaleString('zh-CN', { hour12: false }))}</div>
      </article>
    </div>
  </body>
</html>`
}

export function openDocumentPrintPreview(doc: PrintableDocument) {
  if (typeof window === 'undefined') {
    return false
  }
  const preview = window.open('about:blank', '_blank')
  if (!preview) {
    return false
  }
  preview.document.open()
  preview.document.write(buildPrintDocumentHtml(doc))
  preview.document.close()
  preview.focus()
  return true
}
