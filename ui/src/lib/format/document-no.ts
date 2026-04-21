/** 单号展示：后端下发一般已经是如 `PI-20260420-001` 的规范格式，这里仅包一层占位处理。 */
export function formatDocumentNo(input: string | null | undefined): string {
  return (input ?? '').trim() || '—'
}
