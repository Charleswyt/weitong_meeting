/**
 * 扫描 src 中实际用到的 ri-* 类，生成裁剪后的 remixicon CSS。
 * 字体文件仍引用官方 woff2（字形全集）；CSS 体积从全量规则降到按需。
 */
import fs from 'fs'
import path from 'path'
import { fileURLToPath } from 'url'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const srcDir = path.join(root, 'src')
const cssPath = path.join(root, 'node_modules/remixicon/fonts/remixicon.css')
const outDir = path.join(srcDir, 'styles/generated')
const outPath = path.join(outDir, 'remixicon-subset.css')

function walk(dir, acc = []) {
  for (const name of fs.readdirSync(dir)) {
    const p = path.join(dir, name)
    const st = fs.statSync(p)
    if (st.isDirectory()) {
      if (name === 'node_modules' || name === 'dist' || name === 'generated') continue
      walk(p, acc)
    } else if (/\.(vue|ts|tsx|js|mjs|css|html)$/.test(name)) {
      acc.push(p)
    }
  }
  return acc
}

const used = new Set()
const re = /\bri-([a-z0-9-]+)\b/g
for (const file of walk(srcDir)) {
  const text = fs.readFileSync(file, 'utf8')
  let m
  while ((m = re.exec(text))) used.add(`ri-${m[1]}`)
}

const css = fs.readFileSync(cssPath, 'utf8')
const fontFace = css.match(/@font-face\s*\{[\s\S]*?\n\}/)
const lines = []
if (fontFace) {
  // 只保留 woff2，开发与构建都从 node_modules 解析
  lines.push(`@font-face {
  font-family: "remixicon";
  src: url('../../../node_modules/remixicon/fonts/remixicon.woff2') format('woff2');
  font-display: swap;
}`)
}
// 官方基础规则：图标是 class="ri-xxx"，没有单独的 .ri，必须靠属性选择器挂字体
lines.push(`[class^="ri-"], [class*=" ri-"] {
  font-family: 'remixicon' !important;
  font-style: normal;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}`)

let kept = 0
for (const name of [...used].sort()) {
  const esc = name.replace(/-/g, '\\-')
  const hit = css.match(new RegExp(`\\.${esc}:before\\s*\\{[^}]*\\}`))
  if (hit) {
    lines.push(hit[0])
    kept += 1
  }
}

fs.mkdirSync(outDir, { recursive: true })
fs.writeFileSync(outPath, `${lines.join('\n')}\n`)
console.log(`[subset-remixicon] icons=${used.size} kept=${kept} -> ${path.relative(root, outPath)}`)
