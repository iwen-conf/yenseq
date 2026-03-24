import { buildApiURL, getAccessToken, refreshAccessToken } from '../api'

export type LiveSyncScope =
  | 'dashboard'
  | 'inventory'
  | 'audit'
  | 'settlement'
  | 'purchaseDocs'
  | 'purchaseReturnDocs'
  | 'salesDocs'
  | 'salesReturnDocs'
  | 'countDocs'
  | 'adjustDocs'
  | 'masterdata'
  | 'team'
  | 'console'

type LiveSyncEvent = {
  id: string
  source: string
  scopes: LiveSyncScope[]
  at: number
}

type LiveSyncListener = (event: LiveSyncEvent) => void

const CHANNEL_NAME = 'cloudpsi-live-sync'
const STORAGE_KEY = 'cloudpsi_live_sync_event'
const REMOTE_RECONNECT_BASE_MS = 1000
const REMOTE_RECONNECT_MAX_MS = 15000
const REMOTE_SOURCE = 'server'
const LOCAL_SIGNATURE_TTL_MS = 3000
const listeners = new Set<LiveSyncListener>()
const seenEventIds: string[] = []
const recentScopeSignatures: Array<{ signature: string; kind: 'local' | 'remote'; at: number }> = []
const sourceId = createEventId()

let initialized = false
let channel: BroadcastChannel | null = null
let remoteSource: EventSource | null = null
let remoteReconnectTimer: number | null = null
let remoteConsumerCount = 0
let remoteReconnectAttempt = 0

export function publishLiveSync(scopes: LiveSyncScope[]) {
  if (typeof window === 'undefined') return
  const uniqueScopes = [...new Set(scopes)].filter((scope): scope is LiveSyncScope => typeof scope === 'string')
  if (uniqueScopes.length === 0) return
  ensureTransport()
  rememberScopeSignature(scopeSignature(uniqueScopes), 'local')
  const event: LiveSyncEvent = {
    id: createEventId(),
    source: sourceId,
    scopes: uniqueScopes,
    at: Date.now(),
  }
  rememberEvent(event.id)
  channel?.postMessage(event)
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(event))
    window.localStorage.removeItem(STORAGE_KEY)
  } catch {
    // Ignore storage failures and fall back to BroadcastChannel only.
  }
}

export function subscribeLiveSync(listener: LiveSyncListener) {
  if (typeof window === 'undefined') {
    return () => undefined
  }
  ensureTransport()
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

export function startRemoteLiveSync() {
  if (typeof window === 'undefined') {
    return () => undefined
  }
  ensureTransport()
  remoteConsumerCount += 1
  void connectRemoteSource(false)
  return () => {
    remoteConsumerCount = Math.max(0, remoteConsumerCount - 1)
    if (remoteConsumerCount === 0) {
      stopRemoteSource()
    }
  }
}

function ensureTransport() {
  if (initialized || typeof window === 'undefined') return
  initialized = true
  if (typeof BroadcastChannel !== 'undefined') {
    channel = new BroadcastChannel(CHANNEL_NAME)
    channel.onmessage = (message) => {
      dispatchEvent(message.data)
    }
  }
  window.addEventListener('storage', handleStorageEvent)
}

async function connectRemoteSource(refreshBeforeConnect: boolean) {
  if (typeof window === 'undefined' || typeof EventSource === 'undefined') return
  if (remoteConsumerCount === 0 || remoteSource) return

  if (refreshBeforeConnect && getAccessToken()) {
    try {
      await refreshAccessToken()
    } catch {
      // Reconnect can still try the current token or stop on missing auth.
    }
  }

  const token = getAccessToken().trim()
  if (!token) return

  const source = new EventSource(buildApiURL('/sync/events', { access_token: token }))
  source.addEventListener('sync', (event) => {
    const message = event as MessageEvent<string>
    try {
      dispatchEvent(JSON.parse(message.data))
    } catch {
      // Ignore malformed remote payloads.
    }
  })
  source.addEventListener('ping', () => undefined)
  source.onopen = () => {
    remoteReconnectAttempt = 0
  }
  source.onerror = () => {
    if (remoteSource !== source) return
    remoteSource = null
    source.close()
    scheduleRemoteReconnect()
  }
  remoteSource = source
}

function scheduleRemoteReconnect() {
  if (typeof window === 'undefined') return
  if (remoteConsumerCount === 0 || remoteReconnectTimer !== null) return
  const delay = Math.min(REMOTE_RECONNECT_BASE_MS * 2 ** remoteReconnectAttempt, REMOTE_RECONNECT_MAX_MS)
  remoteReconnectAttempt += 1
  remoteReconnectTimer = window.setTimeout(() => {
    remoteReconnectTimer = null
    void connectRemoteSource(true)
  }, delay)
}

function stopRemoteSource() {
  if (remoteReconnectTimer !== null && typeof window !== 'undefined') {
    window.clearTimeout(remoteReconnectTimer)
    remoteReconnectTimer = null
  }
  remoteReconnectAttempt = 0
  if (remoteSource) {
    remoteSource.close()
    remoteSource = null
  }
}

function handleStorageEvent(event: StorageEvent) {
  if (event.key !== STORAGE_KEY || !event.newValue) return
  try {
    dispatchEvent(JSON.parse(event.newValue))
  } catch {
    // Ignore malformed payloads from storage fallback.
  }
}

function dispatchEvent(payload: unknown) {
  const event = parseEvent(payload)
  if (!event || event.source === sourceId || hasSeenEvent(event.id)) {
    return
  }
  const signature = scopeSignature(event.scopes)
  const kind = event.source === REMOTE_SOURCE ? 'remote' : 'local'
  if (kind === 'remote' && hasRecentScopeSignature(signature, 'local')) {
    rememberEvent(event.id)
    return
  }
  rememberEvent(event.id)
  rememberScopeSignature(signature, kind)
  for (const listener of listeners) {
    listener(event)
  }
}

function parseEvent(payload: unknown): LiveSyncEvent | null {
  if (!payload || typeof payload !== 'object') return null
  const candidate = payload as Partial<LiveSyncEvent>
  if (typeof candidate.id !== 'string' || typeof candidate.source !== 'string' || !Array.isArray(candidate.scopes) || typeof candidate.at !== 'number') {
    return null
  }
  const scopes = [...new Set(candidate.scopes)].filter((scope): scope is LiveSyncScope => typeof scope === 'string')
  if (scopes.length === 0) return null
  return {
    id: candidate.id,
    source: candidate.source,
    scopes,
    at: candidate.at,
  }
}

function rememberEvent(id: string) {
  seenEventIds.push(id)
  if (seenEventIds.length > 100) {
    seenEventIds.shift()
  }
}

function hasSeenEvent(id: string) {
  return seenEventIds.includes(id)
}

function rememberScopeSignature(signature: string, kind: 'local' | 'remote') {
  recentScopeSignatures.push({ signature, kind, at: Date.now() })
  trimRecentScopeSignatures()
}

function hasRecentScopeSignature(signature: string, kind: 'local' | 'remote') {
  const now = Date.now()
  trimRecentScopeSignatures(now)
  return recentScopeSignatures.some((entry) => entry.kind === kind && entry.signature === signature && now-entry.at <= LOCAL_SIGNATURE_TTL_MS)
}

function trimRecentScopeSignatures(now = Date.now()) {
  while (recentScopeSignatures.length > 0 && now-recentScopeSignatures[0].at > LOCAL_SIGNATURE_TTL_MS) {
    recentScopeSignatures.shift()
  }
  while (recentScopeSignatures.length > 100) {
    recentScopeSignatures.shift()
  }
}

function scopeSignature(scopes: LiveSyncScope[]) {
  return [...scopes].sort().join('|')
}

function createEventId() {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return `${Date.now()}-${Math.random().toString(16).slice(2)}`
}
