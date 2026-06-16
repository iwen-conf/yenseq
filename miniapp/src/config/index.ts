const apiBaseURL = normalizeBaseURL(process.env.TARO_APP_CLOUDPSI_API_BASE_URL || process.env.VITE_CLOUDPSI_API_BASE_URL || '/api/v1')

function normalizeBaseURL(value?: string) {
  return String(value || '/api/v1').trim().replace(/\/$/, '') || '/api/v1'
}

export const config = {
  apiBaseURL,
  requestTimeout: 20000,
  roles: {
    owner: '老板',
    admin: '管理员',
    buyer: '采购',
    seller: '销售',
    warehouse_clerk: '仓库',
    auditor: '审计',
    store_clerk: '门店员工',
    store_manager: '店长',
    product_lead: '商品负责人',
    operations_lead: '运营负责人',
    supply_chain_lead: '供应链负责人',
  },
}

export default config
