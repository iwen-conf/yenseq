/**
 * 中文文案集中地。
 * 约定：key 使用点号路径，文案按语境分组。
 * 如需国际化，替换 useText 实现即可。
 */

export const zhCN = {
  common: {
    appName: 'CloudPSI 进销库存',
    loading: '加载中…',
    retry: '再试一次',
    cancel: '取消',
    confirm: '确认',
    save: '保存',
    back: '返回',
    search: '搜索',
    empty: '还没有数据',
    networkError: '网络不太稳定，请稍后再试',
    permissionDenied: '这个操作需要管理员权限，请联系管理员',
    sessionExpired: '你的登录已过期，请重新登录',
  },
  auth: {
    loginTitle: '欢迎回到 CloudPSI',
    loginSubtitle: '进销库存 · 快速录单 · 经营看板',
    loginOIDC: '使用懒猫账号登录',
    loginLocal: '用本地账号登录',
    toRegister: '还没有账号？去注册',
    toLogin: '已经有账号，去登录',
    emailLabel: '邮箱',
    emailPlaceholder: '如 buyer@cloudpsi.cn',
    passwordLabel: '密码',
    passwordPlaceholder: '至少 8 位',
    nicknameLabel: '昵称',
    nicknamePlaceholder: '显示在操作日志里',
    registerTitle: '注册新账号',
    registerSubtitle: '创建你的第一个 CloudPSI 账号',
    submitLogin: '登录',
    submitRegister: '注册并进入',
    oidcCallbackTitle: '正在连接懒猫账号…',
    oidcCallbackDone: '已登录，正在跳转…',
    oidcCallbackError: '统一登录失败',
    invalidCredentials: '邮箱或密码不对，请重新输入',
    passwordRule: '密码至少需要 8 位字符',
    emailExists: '这个邮箱已经注册过，可以直接登录',
    emailInvalid: '请输入有效的邮箱地址',
  },
  nav: {
    dashboard: '经营看板',
    chat: '快速录单',
    documents: '单据中心',
    inventory: '库存与流水',
    masterData: '主数据',
    settlement: '结算与对账',
    admin: '管理控制台',
    settings: '偏好设置',
    logout: '退出登录',
  },
  status: {
    DRAFT: '草稿',
    SUBMITTED: '待审核',
    APPROVED: '已审核',
    COMPLETED: '已完成',
    CANCELED: '已作废',
  },
  error: {
    VALIDATION_ERROR: '提交内容不完整',
    PERMISSION_DENIED: '这个操作需要更高的权限',
    NOT_FOUND: '这条记录不见了',
    CONFLICT: '这条记录被别人改过了，刷新后再试',
    NEGATIVE_STOCK_NOT_ALLOWED: '库存不足，请选择减量、换货或取消',
    DOCUMENT_STATUS_CONFLICT: '这张单据已经被别人处理了',
    UNAUTHORIZED: '你的登录已过期，请重新登录',
    UNKNOWN: '出了点小问题，请再试一次',
  },
} as const

export type TextTree = typeof zhCN
