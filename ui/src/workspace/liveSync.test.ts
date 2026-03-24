import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const apiMocks = vi.hoisted(() => ({
  buildApiURL: vi.fn((path: string, query?: Record<string, string | number | boolean | null | undefined>) => {
    const url = new URL(`http://localhost/api/v1${path}`)
    if (query) {
      for (const [key, value] of Object.entries(query)) {
        if (value === undefined || value === null || value === '') continue
        url.searchParams.set(key, String(value))
      }
    }
    return url.toString()
  }),
  getAccessToken: vi.fn(() => 'token-1'),
  refreshAccessToken: vi.fn(async () => 'token-1'),
}))

vi.mock('../api', () => ({
  buildApiURL: apiMocks.buildApiURL,
  getAccessToken: apiMocks.getAccessToken,
  refreshAccessToken: apiMocks.refreshAccessToken,
}))

class FakeBroadcastChannel {
  static instances: FakeBroadcastChannel[] = []

  name: string
  onmessage: ((event: { data: unknown }) => void) | null = null
  postMessage = vi.fn()
  close = vi.fn()

  constructor(name: string) {
    this.name = name
    FakeBroadcastChannel.instances.push(this)
  }
}

class FakeEventSource {
  static instances: FakeEventSource[] = []

  url: string
  onopen: ((event: Event) => void) | null = null
  onerror: ((event: Event) => void) | null = null
  close = vi.fn()
  private listeners = new Map<string, Array<(event: MessageEvent<string>) => void>>()

  constructor(url: string) {
    this.url = url
    FakeEventSource.instances.push(this)
  }

  addEventListener(type: string, listener: (event: MessageEvent<string>) => void) {
    const current = this.listeners.get(type) || []
    current.push(listener)
    this.listeners.set(type, current)
  }

  emit(type: string, data: string) {
    const listeners = this.listeners.get(type) || []
    const event = { data } as MessageEvent<string>
    for (const listener of listeners) {
      listener(event)
    }
  }
}

describe('liveSync', () => {
  beforeEach(() => {
    vi.resetModules()
    vi.clearAllMocks()
    FakeBroadcastChannel.instances = []
    FakeEventSource.instances = []
    vi.stubGlobal('BroadcastChannel', FakeBroadcastChannel)
    vi.stubGlobal('EventSource', FakeEventSource)
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('connects remote source and dispatches remote sync events', async () => {
    const { startRemoteLiveSync, subscribeLiveSync } = await import('./liveSync')
    const listener = vi.fn()
    const unsubscribe = subscribeLiveSync(listener)
    const stopRemoteSync = startRemoteLiveSync()

    expect(FakeEventSource.instances).toHaveLength(1)
    expect(FakeEventSource.instances[0]?.url).toContain('access_token=token-1')

    FakeEventSource.instances[0]?.emit('sync', JSON.stringify({
      id: 'srv-1',
      source: 'server',
      scopes: ['dashboard'],
      at: Date.now(),
    }))

    expect(listener).toHaveBeenCalledTimes(1)
    expect(listener).toHaveBeenCalledWith(expect.objectContaining({
      source: 'server',
      scopes: ['dashboard'],
    }))

    stopRemoteSync()
    unsubscribe()
  })

  it('skips server echo after receiving same-scope local broadcast', async () => {
    const { startRemoteLiveSync, subscribeLiveSync } = await import('./liveSync')
    const listener = vi.fn()
    const unsubscribe = subscribeLiveSync(listener)
    const stopRemoteSync = startRemoteLiveSync()

    expect(FakeBroadcastChannel.instances).toHaveLength(1)
    const channel = FakeBroadcastChannel.instances[0]
    channel?.onmessage?.({
      data: {
        id: 'local-1',
        source: 'other-browser-tab',
        scopes: ['dashboard', 'audit'],
        at: Date.now(),
      },
    })

    expect(listener).toHaveBeenCalledTimes(1)

    FakeEventSource.instances[0]?.emit('sync', JSON.stringify({
      id: 'srv-1',
      source: 'server',
      scopes: ['dashboard', 'audit'],
      at: Date.now(),
    }))

    expect(listener).toHaveBeenCalledTimes(1)

    stopRemoteSync()
    unsubscribe()
  })
})
