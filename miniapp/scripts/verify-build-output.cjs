const fs = require('fs')
const path = require('path')
const root = path.resolve(__dirname, '..')
const outputRoot = path.join(root, 'dist', 'build', 'mp-weixin')
const expectedPages = [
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
function read(file) { return fs.readFileSync(file, 'utf8') }
function readJson(file) { return JSON.parse(read(file).replace(/^﻿/, '')) }
function assert(condition, message) { if (!condition) throw new Error(message) }
function assertFile(file) { assert(fs.existsSync(file), 'Missing build output: ' + path.relative(root, file)) }
function walk(dir, result = []) { if (!fs.existsSync(dir)) return result; for (const name of fs.readdirSync(dir)) { const file = path.join(dir, name); const stat = fs.statSync(file); if (stat.isDirectory()) walk(file, result); else result.push(file) } return result }
function builtPages(appJson) { const pages = [...(appJson.pages || [])]; for (const pkg of appJson.subPackages || appJson.subpackages || []) for (const page of pkg.pages || []) pages.push(pkg.root + '/' + page); return pages }
function assertSameSet(actual, expected, label) { const actualSet = new Set(actual); const expectedSet = new Set(expected); for (const item of expectedSet) assert(actualSet.has(item), label + ' missing ' + item); for (const item of actualSet) assert(expectedSet.has(item), label + ' has unexpected ' + item) }
assertFile(path.join(outputRoot, 'app.json'))
assertFile(path.join(outputRoot, 'project.config.json'))
assertFile(path.join(outputRoot, 'app.js'))
assertFile(path.join(outputRoot, 'app.wxss'))
const appJson = readJson(path.join(outputRoot, 'app.json'))
const projectConfig = readJson(path.join(outputRoot, 'project.config.json'))
assertSameSet(builtPages(appJson), expectedPages, 'mp-weixin app.json pages')
for (const page of expectedPages) for (const ext of ['.js', '.json', '.wxml']) assertFile(path.join(outputRoot, page + ext))
const jsBundle = walk(outputRoot).filter((file) => file.endsWith('.js')).map(read).join('\n')
for (const snippet of ['requestSubscribeMessage', 'uploadFile', 'Idempotency-Key']) assert(jsBundle.includes(snippet), 'build js must include ' + snippet)
assert(projectConfig.compileType === 'miniprogram', 'project.config.json compileType must be miniprogram')
assert(appJson.permission?.['scope.camera']?.desc, 'app.json must keep camera permission description for scan workflows')
console.log('verified Taro mp-weixin build output: ' + expectedPages.length + ' pages')
