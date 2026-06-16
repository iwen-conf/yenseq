const WRITE_METHODS = new Set(['POST', 'PUT', 'PATCH', 'DELETE'])

export function shouldAttach(method: string) {
  return WRITE_METHODS.has(String(method || '').toUpperCase())
}

export function createIdempotencyKey() {
  return 'miniapp-' + Date.now() + '-' + Math.random().toString(36).slice(2)
}
