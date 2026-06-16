const fs = require('fs')
const path = require('path')
const root = path.resolve(__dirname, '..')
const pages = [
  "pages/auth/login/index",
  "pages/auth/role-select/index",
  "pages/home/index",
  "pages/scan/index",
  "pages/notifications/index",
  "packages/inventory/index/index",
  "packages/inventory/document-list/index",
  "packages/inventory/document-draft/index",
  "packages/inventory/document-detail/index",
  "packages/inventory/movement-detail/index",
  "packages/order/list/index",
  "packages/order/detail/index",
  "packages/order/draft/index",
  "packages/dashboard/store/index",
  "packages/workflow/inbox/index",
  "packages/workflow/detail/index",
  "packages/supply-chain/list/index",
  "packages/supply-chain/detail/index",
  "packages/supply-chain/draft/index",
  "packages/shipment/index/index",
  "packages/asset/list/index",
  "packages/asset/index/index",
  "packages/asset/request-list/index",
  "packages/asset/request-detail/index",
  "packages/freight/list/index",
  "packages/freight/form/index",
  "packages/freight/detail/index",
  "packages/ai/quick/index"
]
const services = [
  "request",
  "auth",
  "notifications",
  "dashboard",
  "inventory",
  "inventory-documents",
  "order-requests",
  "workflow",
  "master-data",
  "supply-chain",
  "shipments",
  "assets",
  "freight",
  "conversations",
  "upload"
]
function assert(condition, message) { if (!condition) throw new Error(message) }
function assertFile(file) { assert(fs.existsSync(file), 'Missing file: ' + path.relative(root, file)) }
function read(file) { return fs.readFileSync(path.join(root, file), 'utf8') }
function readJson(file) { return JSON.parse(read(file).replace(/^﻿/, '')) }
for (const page of pages) assertFile(path.join(root, 'src', page + '.tsx'))
for (const file of ['src/app.tsx', 'src/app.config.ts', 'src/app.scss', 'config/index.ts', 'config/dev.ts', 'config/prod.ts', 'babel.config.cjs', 'tsconfig.json', 'project.config.json', 'package.json']) assertFile(path.join(root, file))
for (const name of services) assertFile(path.join(root, 'src/services', name + '.ts'))
for (const file of ['AppShell.tsx', 'BottomNav.tsx', 'EntityListItem.tsx', 'MetricCard.tsx', 'StatusBadge.tsx', 'AttachmentUploader.tsx', 'FormControls.tsx']) assertFile(path.join(root, 'src/components', file))
const appConfig = read('src/app.config.ts')
for (const page of pages) {
  const parts = page.split('/')
  const root = page.startsWith('pages/') ? '' : parts.slice(0, 2).join('/')
  const localPage = page.startsWith('pages/') ? page : parts.slice(2).join('/')
  assert(appConfig.includes(localPage), 'src/app.config.ts must declare page ' + localPage)
  if (root) assert(appConfig.includes(root), 'src/app.config.ts must declare subPackage root ' + root)
}
const pkg = readJson('package.json')
for (const dep of ['@tarojs/taro', '@tarojs/react', '@tarojs/components', 'react', 'zustand']) assert(pkg.dependencies && pkg.dependencies[dep], 'package.json must depend on ' + dep)
console.log('verified Taro source structure: ' + pages.length + ' pages, ' + services.length + ' services')
