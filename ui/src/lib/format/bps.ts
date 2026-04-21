/** basis points（基点）：10000 = 100%。 */

export function fromBps(bps: number | null | undefined): number {
  if (bps === null || bps === undefined || Number.isNaN(bps)) return 0
  return bps / 10_000
}

export function toBps(rate: number | null | undefined): number {
  if (rate === null || rate === undefined || Number.isNaN(rate)) return 0
  return Math.round(rate * 10_000)
}

export function formatPercent(bps: number | null | undefined, digits = 2): string {
  return `${(fromBps(bps) * 100).toFixed(digits)}%`
}
