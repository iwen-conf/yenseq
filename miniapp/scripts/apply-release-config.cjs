const fs = require('fs')
const path = require('path')
const root = path.resolve(__dirname, '..')
const projectConfigPath = path.join(root, 'project.config.json')
function fail(message) { throw new Error(message) }
function readJson(file) { return JSON.parse(fs.readFileSync(file, 'utf8').replace(/^﻿/, '')) }
function writeJson(file, value) { fs.writeFileSync(file, JSON.stringify(value, null, 2) + '
') }
const appid = String(process.env.WECHAT_MINIPROGRAM_APP_ID || '').trim()
if (!appid) fail('WECHAT_MINIPROGRAM_APP_ID is required to configure release project')
const projectConfig = readJson(projectConfigPath)
projectConfig.appid = appid
projectConfig.setting = projectConfig.setting || {}
projectConfig.setting.urlCheck = true
writeJson(projectConfigPath, projectConfig)
console.log('project release config applied: appid=' + appid + ', urlCheck=true')
