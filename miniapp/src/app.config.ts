export default defineAppConfig({
  pages: [
  "pages/auth/login/index",
  "pages/auth/role-select/index",
  "pages/home/index",
  "pages/scan/index",
  "pages/notifications/index"
],
  subPackages: [
  {
    "root": "packages/inventory",
    "pages": [
      "index/index",
      "document-list/index",
      "document-draft/index",
      "document-detail/index",
      "movement-detail/index"
    ]
  },
  {
    "root": "packages/order",
    "pages": [
      "list/index",
      "detail/index",
      "draft/index"
    ]
  },
  {
    "root": "packages/workflow",
    "pages": [
      "inbox/index",
      "detail/index"
    ]
  },
  {
    "root": "packages/dashboard",
    "pages": [
      "store/index"
    ]
  },
  {
    "root": "packages/supply-chain",
    "pages": [
      "list/index",
      "detail/index",
      "draft/index"
    ]
  },
  {
    "root": "packages/shipment",
    "pages": [
      "index/index"
    ]
  },
  {
    "root": "packages/asset",
    "pages": [
      "list/index",
      "index/index",
      "request-list/index",
      "request-detail/index"
    ]
  },
  {
    "root": "packages/freight",
    "pages": [
      "list/index",
      "form/index",
      "detail/index"
    ]
  },
  {
    "root": "packages/ai",
    "pages": [
      "quick/index"
    ]
  }
],
  window: {
    navigationBarTextStyle: 'black',
    navigationBarTitleText: 'CloudPSI',
    navigationBarBackgroundColor: '#f7f9fb',
    backgroundColor: '#f3f6f8',
    backgroundTextStyle: 'dark',
  },
  permission: {
    'scope.camera': {
      desc: '用于扫码查询库存、订货和资产信息',
    },
  },
  condition: {
    miniprogram: {
      list: [
        { name: '工作台', path: 'pages/home/index' },
        { name: '订货草稿', path: 'packages/order/draft/index' },
      ],
    },
  },
} as any)
