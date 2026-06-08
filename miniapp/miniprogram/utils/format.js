const statusMap = {
  pending: '待处理',
  running: '进行中',
  done: '已处理',
  completed: '已完成',
  approved: '已通过',
  rejected: '已驳回',
  draft: '草稿',
  submitted: '已提交',
  canceled: '已取消',
  allocated: '已配货',
  shipped: '已发货',
  received: '已收货',
}

function cents(value) {
  const amount = Number(value || 0) / 100
  return amount.toFixed(2)
}

function quantity(value) {
  const n = Number(value || 0)
  return Number.isInteger(n) ? String(n) : n.toFixed(2)
}

function dateTime(value) {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return String(value)
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

function pad(value) {
  return String(value).padStart(2, '0')
}

function statusText(status) {
  return statusMap[String(status || '').toLowerCase()] || status || '-'
}

module.exports = {
  cents,
  quantity,
  dateTime,
  statusText,
}
