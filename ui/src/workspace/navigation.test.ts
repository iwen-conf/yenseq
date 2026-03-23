import { describe, expect, it } from 'vitest'

import { tabFromPath, workspacePathByTab } from './navigation'

describe('workspace navigation', () => {
  it('maps workspace paths to tab keys', () => {
    expect(tabFromPath('/workspace/dashboard')).toBe('dashboard')
    expect(tabFromPath('/workspace/purchase')).toBe('purchase')
    expect(tabFromPath('/workspace/purchase-returns')).toBe('purchaseReturns')
    expect(tabFromPath('/workspace/sales-returns')).toBe('salesReturns')
    expect(tabFromPath('/workspace/masterdata')).toBe('masterdata')
    expect(tabFromPath('/workspace/console')).toBe('console')
  })

  it('falls back to dashboard for unknown paths', () => {
    expect(tabFromPath('/')).toBe('dashboard')
    expect(tabFromPath('/workspace/unknown')).toBe('dashboard')
  })

  it('keeps route mapping stable for key tabs', () => {
    expect(workspacePathByTab.dashboard).toBe('/workspace/dashboard')
    expect(workspacePathByTab.chat).toBe('/workspace/chat')
    expect(workspacePathByTab.settlement).toBe('/workspace/settlement')
    expect(workspacePathByTab.console).toBe('/workspace/console')
  })
})
