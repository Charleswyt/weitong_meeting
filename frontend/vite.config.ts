import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import basicSsl from '@vitejs/plugin-basic-ssl'
import { resolve } from 'path'
import { hybridProxy } from './dev/hybridProxy.ts'

// 云端对拍默认打到 18082（DEPLOYMENT_SIDE=cloud 的边端后端副本）。
// 只影响 dev server，现场镜像里 nginx 反代与此无关。
const BACKEND = process.env.VITE_BACKEND ?? 'http://localhost:8082'
// 连云端公网入口（如 https://47.114.83.151/zwt-meeting）时证书不受信任，设 VITE_BACKEND_INSECURE=1 跳过校验。
// 默认关闭：只在明确连云端调试时打开，本机后端不需要。
const INSECURE = process.env.VITE_BACKEND_INSECURE === '1'

// 混合模式：设了 VITE_CLOUD_BACKEND 后，云上已有的接口走云端，云上没有的（本地新增）自动落到 VITE_BACKEND（本机）。
// 不设则与以前完全一致（全部走 VITE_BACKEND）。
//   VITE_CLOUD_BACKEND=https://47.114.83.151/zwt-meeting
//   VITE_LOCAL_PATHS=/api/v1/meetings/overview,/api/v1/auth/email   # 可选：本地改了云上已有接口，强制走本机
// 注意：登录令牌由云端签发，本机后端要认它，须与云端使用同一个 jwt.secret（见 docs/本地开发.md）。
const CLOUD = process.env.VITE_CLOUD_BACKEND ?? ''
const LOCAL_PATHS = (process.env.VITE_LOCAL_PATHS ?? '')
  .split(',')
  .map((s) => s.trim())
  .filter(Boolean)
const HYBRID = CLOUD !== ''
// 媒体播放器资产、WS 只能整体指向一端：默认跟云端（ws-ticket 由云端签发，只在云端有效）；
// 要让 WS 走本机（调本地新增的实时消息）把 /ws 写进 VITE_LOCAL_PATHS。
const WS_BACKEND = HYBRID && !LOCAL_PATHS.includes('/ws') ? CLOUD : BACKEND
const ASSET_BACKEND = HYBRID ? CLOUD : BACKEND

export default defineConfig({
  // basicSsl：手机 getUserMedia / 剪贴板需要安全上下文；HTTP 局域网会被浏览器直接拒麦克风。
  plugins: [
    vue(),
    basicSsl(),
    ...(HYBRID
      ? [
          hybridProxy({
            cloud: CLOUD,
            local: BACKEND,
            insecure: INSECURE,
            prefixes: ['/api', '/assist'],
            localPaths: LOCAL_PATHS,
          }),
        ]
      : []),
  ],
  resolve: {
    alias: {
      '@': resolve(import.meta.dirname, 'src'),
    },
  },
  server: {
    // 端口不许走 env：`platform/facts.yaml` 的生成器按 `port:` 后的数字字面量抓它，
    // 包进表达式就等于把这份真源从检查里藏起来。多实例要换端口用 `vite --port`。
    port: 5176,
    // 默认只绑 localhost：手机扫码/微信点局域网链接会「无法打开页面」。
    // true = 0.0.0.0，同网段设备才能打到本机开发服。
    host: true,
    proxy: {
      // 混合模式下 /api /assist 由 hybridProxy 中间件接管（先于此处的代理），这里保留作未命中时的兜底。
      '/api': {
        target: BACKEND,
        changeOrigin: true,
        secure: !INSECURE,
      },
      // 会议助手接口（转录、术语库、材料包、加密云录、纪要），生产由 nginx 反代到 assist 服务。
      '/assist': {
        target: BACKEND,
        changeOrigin: true,
        secure: !INSECURE,
      },
      // 媒体播放器资产由后端同源代理（生产同源），dev 下不代理就加载不到播放器。
      '/assets': {
        target: ASSET_BACKEND,
        changeOrigin: true,
        secure: !INSECURE,
      },
      '/ws': {
        target: WS_BACKEND.replace(/^http/, 'ws'),
        ws: true,
        secure: !INSECURE,
      },
    },
  },
  build: {
    outDir: 'dist',
    // 生产包默认关闭 sourcemap，避免安全检测报告前端源码泄露
    sourcemap: false,
  },
})
