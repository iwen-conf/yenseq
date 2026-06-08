const fs = require('fs')
const path = require('path')

const root = path.resolve(__dirname, '..')
const miniRoot = path.join(root, 'miniprogram')
const appJsonPath = path.join(miniRoot, 'app.json')

function readJson(file) {
  return JSON.parse(fs.readFileSync(file, 'utf8'))
}

function assertFile(file) {
  if (!fs.existsSync(file)) {
    throw new Error(`Missing file: ${path.relative(root, file)}`)
  }
}

function walk(dir, result = []) {
  for (const name of fs.readdirSync(dir)) {
    const file = path.join(dir, name)
    const stat = fs.statSync(file)
    if (stat.isDirectory()) {
      if (name === 'node_modules' || name === 'miniprogram_npm') continue
      walk(file, result)
    } else {
      result.push(file)
    }
  }
  return result
}

const appJson = readJson(appJsonPath)
if (appJson.themeLocation) {
  assertFile(path.join(miniRoot, appJson.themeLocation))
}
if (appJson.sitemapLocation) {
  assertFile(path.join(root, appJson.sitemapLocation))
}
const pageRoots = [...(appJson.pages || [])]
for (const pkg of appJson.subpackages || []) {
  for (const page of pkg.pages || []) {
    pageRoots.push(`${pkg.root}/${page}`)
  }
}

for (const page of pageRoots) {
  for (const ext of ['js', 'json', 'wxml', 'wxss']) {
    assertFile(path.join(miniRoot, `${page}.${ext}`))
  }
}

for (const file of walk(miniRoot).filter((p) => p.endsWith('.json'))) {
  const json = readJson(file)
  const components = json.usingComponents || {}
  for (const [name, componentPath] of Object.entries(components)) {
    if (componentPath.startsWith('tdesign-miniprogram/')) {
      const relative = componentPath.replace(/^tdesign-miniprogram\//, '')
      const target = path.join(root, 'node_modules', 'tdesign-miniprogram', 'miniprogram_dist', `${relative}.json`)
      assertFile(target)
      continue
    }
    if (componentPath.startsWith('/')) {
      assertFile(path.join(miniRoot, `${componentPath}.json`))
      continue
    }
    if (componentPath.startsWith('.')) {
      assertFile(path.join(path.dirname(file), `${componentPath}.json`))
    }
  }
}

const pkg = readJson(path.join(root, 'package.json'))
if (pkg.dependencies?.['tdesign-miniprogram'] !== '1.15.1') {
  throw new Error('tdesign-miniprogram must stay pinned to 1.15.1 until the next component audit')
}

console.log(`verified ${pageRoots.length} pages and ${walk(miniRoot).filter((p) => p.endsWith('.json')).length} json files`)
