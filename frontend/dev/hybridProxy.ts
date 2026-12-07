// 开发服务器「云端优先、本地补位」混合代理（只影响 `pnpm dev`，不进生产包）。
//
// 目的：本机起了自己的后端时，云上已有的接口仍走云上，本地新增（云上还没有）的接口自动落到本机后端，
// 两边互不影响。判定规则：
//   1. 命中 localPaths（强制走本机）的前缀 → 本机；
//   2. 否则先打云端；云端回 404（路由不存在，非 JSON 信封）或连不上 → 改打本机；
//   3. 已确认云端没有的路由会被记住，下次直接走本机，不再多绕一趟。
import http from 'node:http'
import https from 'node:https'
import type { Plugin } from 'vite'

export interface HybridProxyOptions {
  /** 云端入口，含子路径，如 https://47.114.83.151/zwt-meeting */
  cloud: string
  /** 本机后端，如 http://localhost:8082 */
  local: string
  /** 云端是自签证书时为 true，跳过校验 */
  insecure: boolean
  /** 参与混合判定的路径前缀，如 ['/api', '/assist'] */
  prefixes: string[]
  /** 强制走本机的路径前缀（本地改了云上已有接口时用） */
  localPaths: string[]
  /** 云端请求超时（毫秒），超时视同云端不可用 */
  cloudTimeoutMs?: number
}

const MISSING_CACHE_LIMIT = 500

function startsWithAny(path: string, prefixes: string[]): boolean {
  return prefixes.some((p) => path === p || path.startsWith(p.endsWith('/') ? p : p + '/') || path.startsWith(p + '?'))
}

function readBody(req: http.IncomingMessage): Promise<Buffer> {
  return new Promise((resolve, reject) => {
    const chunks: Buffer[] = []
    req.on('data', (c: Buffer) => chunks.push(c))
    req.on('end', () => resolve(Buffer.concat(chunks)))
    req.on('error', reject)
  })
}

function send(
  base: string,
  insecure: boolean,
  req: http.IncomingMessage,
  body: Buffer,
  timeoutMs: number,
): Promise<http.IncomingMessage> {
  const target = new URL(base)
  const isHttps = target.protocol === 'https:'
  const basePath = target.pathname.replace(/\/$/, '')
  const headers: http.OutgoingHttpHeaders = { ...req.headers, host: target.host }
  delete headers.connection
  if (body.length > 0 || (req.method && !['GET', 'HEAD'].includes(req.method))) {
    headers['content-length'] = String(body.length)
  }
  return new Promise((resolve, reject) => {
    const options: https.RequestOptions = {
      protocol: target.protocol,
      hostname: target.hostname,
      port: target.port || (isHttps ? 443 : 80),
      method: req.method,
      path: basePath + (req.url ?? '/'),
      headers,
    }
    if (isHttps) options.rejectUnauthorized = !insecure
    const upstream = (isHttps ? https : http).request(options, resolve)
    upstream.setTimeout(timeoutMs, () => upstream.destroy(new Error(`timeout ${timeoutMs}ms`)))
    upstream.on('error', reject)
    upstream.end(body)
  })
}

function isRouteMissing(res: http.IncomingMessage): boolean {
  if (res.statusCode !== 404) return false
  // 业务层的 404 也是统一 JSON 信封；真正「没这个路由」是网关/框架的纯文本 Not Found。
  return !String(res.headers['content-type'] ?? '').includes('json')
}

function relay(res: http.ServerResponse, upstream: http.IncomingMessage, tag: string) {
  const headers = { ...upstream.headers, 'x-dev-backend': tag }
  res.writeHead(upstream.statusCode ?? 502, headers)
  upstream.pipe(res)
}

export function hybridProxy(opts: HybridProxyOptions): Plugin {
  const timeoutMs = opts.cloudTimeoutMs ?? 8000
  const missingInCloud = new Set<string>()

  return {
    name: 'weitong-hybrid-proxy',
    apply: 'serve',
    configureServer(server) {
      server.middlewares.use(async (req, res, next) => {
        const url = req.url ?? ''
        if (!startsWithAny(url, opts.prefixes)) return next()

        const pathname = url.split('?')[0]
        const key = `${req.method} ${pathname}`
        const forcedLocal = startsWithAny(url, opts.localPaths)

        try {
          const body = await readBody(req)

          if (!forcedLocal && !missingInCloud.has(key)) {
            try {
              const cloudRes = await send(opts.cloud, opts.insecure, req, body, timeoutMs)
              if (!isRouteMissing(cloudRes)) {
                relay(res, cloudRes, 'cloud')
                return
              }
              cloudRes.resume()
              if (missingInCloud.size >= MISSING_CACHE_LIMIT) missingInCloud.clear()
              missingInCloud.add(key)
              console.log(`[hybrid] 云端无此接口，改走本机：${key}`)
            } catch (err) {
              console.warn(`[hybrid] 云端不可用，改走本机：${key}（${(err as Error).message}）`)
            }
          }

          const localRes = await send(opts.local, false, req, body, 60_000)
          relay(res, localRes, forcedLocal ? 'local-forced' : 'local')
        } catch (err) {
          console.error(`[hybrid] 本机后端也不可用：${key}`, (err as Error).message)
          if (!res.headersSent) {
            res.statusCode = 502
            res.setHeader('content-type', 'application/json; charset=utf-8')
          }
          res.end(JSON.stringify({ code: 502, msg: '开发代理：云端与本机后端均不可用' }))
        }
      })
    },
  }
}
