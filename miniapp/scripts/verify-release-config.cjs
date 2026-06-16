const fs = require('fs')
const path = require('path')
const root = path.resolve(__dirname, '..')
function readJson(file) { return JSON.parse(fs.readFileSync(file, 'utf8').replace(/^﻿/, '')) }
function fail(message) { throw new Error(message) }
function isHttpsURL(value) { try { const url = new URL(value); return url.protocol === 'https:' && Boolean(url.hostname) } catch { return false } }
const projectConfig = readJson(path.join(root, 'project.config.json'))
const appid = String(projectConfig.appid || '').trim()
if (!appid || appid === 'touristappid') fail('project.config.json must set a real appid before release')
if (projectConfig.setting?.urlCheck !== true) fail('project.config.json setting.urlCheck must be true before release')
const apiBaseURL = String(process.env.TARO_APP_CLOUDPSI_API_BASE_URL || process.env.VITE_CLOUDPSI_API_BASE_URL || '').trim()
if (!isHttpsURL(apiBaseURL)) fail('TARO_APP_CLOUDPSI_API_BASE_URL must be a full HTTPS URL before release')
console.log('release config verified: appid=' + appid + ', api=' + apiBaseURL)
