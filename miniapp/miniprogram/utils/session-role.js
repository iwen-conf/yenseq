const storage = require('./storage')
const { roleLabel } = require('./role')

function normalizeRole(role) {
  return String(role || '').trim()
}

function pushUnique(items, role) {
  const value = normalizeRole(role)
  if (value && !items.includes(value)) items.push(value)
}

function availableRoles(user, scope) {
  const roles = []
  pushUnique(roles, scope?.base_role)
  pushUnique(roles, user?.role)
  const remoteRoles = Array.isArray(scope?.available_roles) ? scope.available_roles : []
  remoteRoles.forEach((role) => pushUnique(roles, role))
  return roles
}

function defaultRole(user, scope) {
  const roles = availableRoles(user, scope)
  return normalizeRole(scope?.base_role) || normalizeRole(user?.role) || roles[0] || ''
}

function getStoredActiveRole() {
  return normalizeRole(storage.get(storage.keys.activeRole, ''))
}

function getActiveRole(user, scope) {
  const roles = availableRoles(user, scope)
  const stored = getStoredActiveRole()
  if (stored && roles.includes(stored)) return stored
  return defaultRole(user, scope)
}

function ensureActiveRole(user, scope) {
  const activeRole = getActiveRole(user, scope)
  if (activeRole) {
    storage.set(storage.keys.activeRole, activeRole)
  } else {
    storage.remove(storage.keys.activeRole)
  }
  return activeRole
}

function setActiveRole(role) {
  const value = normalizeRole(role)
  if (value) storage.set(storage.keys.activeRole, value)
  return value
}

function clearActiveRole() {
  storage.remove(storage.keys.activeRole)
}

function hasMultipleRoles(user, scope) {
  return availableRoles(user, scope).length > 1
}

function roleOptions(user, scope) {
  const activeRole = getActiveRole(user, scope)
  const baseRole = normalizeRole(user?.role)
  return availableRoles(user, scope).map((value) => ({
    value,
    label: roleLabel(value),
    note: value === baseRole ? '默认身份' : '',
    active: value === activeRole,
  }))
}

module.exports = {
  availableRoles,
  getStoredActiveRole,
  getActiveRole,
  ensureActiveRole,
  setActiveRole,
  clearActiveRole,
  hasMultipleRoles,
  roleOptions,
}
