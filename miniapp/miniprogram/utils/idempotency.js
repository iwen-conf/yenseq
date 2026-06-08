function randomPart() {
  return Math.random().toString(16).slice(2)
}

function createIdempotencyKey(prefix = 'wx') {
  return `${prefix}-${Date.now()}-${randomPart()}`
}

function shouldAttach(method) {
  return ['POST', 'PUT', 'PATCH', 'DELETE'].includes(String(method || '').toUpperCase())
}

module.exports = {
  createIdempotencyKey,
  shouldAttach,
}
