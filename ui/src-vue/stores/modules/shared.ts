// @ts-nocheck

const USER_PROFILE_KEY = 'cloudpsi_current_user'

export function normalizeClientPath(raw) {
  if (typeof window === 'undefined') {
    return '/'
  }
  try {
    const url = new URL(raw || '/', window.location.origin)
    return `${url.pathname}${url.search}${url.hash}`
  } catch {
    return raw.startsWith('/') ? raw : '/'
  }
}

export function persistCurrentUser(user) {
  if (typeof window === 'undefined') return
  window.localStorage.setItem(USER_PROFILE_KEY, JSON.stringify(user))
}

export function readStoredUser() {
  if (typeof window === 'undefined') return null
  try {
    const raw = window.localStorage.getItem(USER_PROFILE_KEY)
    return raw ? JSON.parse(raw) : null
  } catch {
    return null
  }
}

export function clearStoredUser() {
  if (typeof window === 'undefined') return
  window.localStorage.removeItem(USER_PROFILE_KEY)
}

function parseSettlementAttachments(value) {
  return String(value || '')
    .split(/\r?\n/)
    .map((item) => item.trim())
    .filter(Boolean)
}

export function buildSettlementNotice(message, attachmentCount) {
  if (attachmentCount <= 0) {
    return message
  }
  return `${message}，已记录 ${attachmentCount} 条凭证`
}

export function mergeSettlementAttachments(rawValue, uploaded) {
  const manual = parseSettlementAttachments(rawValue)
  const fileRefs = uploaded.map((item) => item.url)
  const merged = [...fileRefs, ...manual]
  return merged.filter((item, index) => merged.indexOf(item) === index)
}

export function buildImportNotice(label, report) {
  if (report.mode === 'repair') {
    if (report.summary.failed_count === 0 && report.previousFailedCount > 0) {
      return `${label}修复导入完成：上一轮失败 ${report.previousFailedCount} 条，本轮已全部处理`
    }
    return `${label}修复导入完成：新增 ${report.summary.created_count} 条，更新 ${report.summary.updated_count} 条，失败 ${report.summary.failed_count} 条`
  }
  return `${label}导入完成：新增 ${report.summary.created_count} 条，更新 ${report.summary.updated_count} 条，失败 ${report.summary.failed_count} 条`
}
