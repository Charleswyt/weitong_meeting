import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus, { ElMessage } from 'element-plus'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import 'element-plus/dist/index.css'
// 原型图标体系是 remixicon，全局引一次，组件里只用 `ri-*` 字形类。
// （按需裁剪 CSS 曾漏掉 [class^="ri-"] 字体规则导致全站图标空白，先恢复官方全量。）
import 'remixicon/fonts/remixicon.css'

// 全局消息提示防刷屏：每次弹出新消息前先关闭旧消息，且固定顶部位置，
// 保证屏幕上最多只有 1 条提示，新消息原地替换旧消息、不向下堆叠。
const MESSAGE_TYPES = ['success', 'warning', 'error', 'info'] as const
for (const type of MESSAGE_TYPES) {
  const raw = ElMessage[type].bind(ElMessage)
  ;(ElMessage as any)[type] = (options: any, appContext?: any) => {
    ElMessage.closeAll()
    const normalized =
      typeof options === 'string'
        ? { message: options, type, offset: 16, grouping: true }
        : { offset: 16, grouping: true, ...options, type }
    return raw(normalized, appContext)
  }
}

import App from './App.vue'
import router from './router'
import { useUserStore } from '@/store/user'
import { ensureShareOrigin, resolvePostLoginPath } from '@/utils/joinFlow'
import './styles/prototype.css'
import './styles/overrides.css'
import './styles/responsive.css'
import './styles/classroom.css'

// 本机用 localhost 打开时，提前把分享 origin 换成局域网 IP（微信/他机打不开 localhost）。
void ensureShareOrigin()

const app = createApp(App)

// 全局错误捕获：统一记录未处理的组件渲染错误与异步 Rejection，避免异常静默导致白屏或无从排查。
app.config.errorHandler = (err, instance, info) => {
  console.error('[app-error]', {
    component: instance?.$options?.name || instance?.$options?.__name || 'anonymous',
    info,
    message: err instanceof Error ? err.message : String(err),
    stack: err instanceof Error ? err.stack : undefined,
  })
}
window.addEventListener('unhandledrejection', (event) => {
  const reason = event.reason
  console.error('[unhandled-rejection]', reason instanceof Error ? reason.message : reason)
})

const pinia = createPinia()
app.use(pinia)
app.use(ElementPlus, { locale: zhCn, message: { max: 1, grouping: true } })

const userStore = useUserStore(pinia)

function mountApp() {
  app.use(router)
  app.mount('#app')
}

// 免登录（契约 §5.1）：先问后端"这台免不免登录"，再决定是否挡首屏。
// - 已有手动登录令牌、或本机曾是免登录机：必须等 bootstrap，避免先闪登录页再跳进首页。
// - 普通登录页刷新（无令牌、无免登录标记）：立刻挂载表单；探测放后台，多数环境会 403，
//   不必再让用户盯「正在进入会议服务…」空等 1～2 秒。
const hasToken = !!localStorage.getItem('weitong.token')
const wasAutoLogin = localStorage.getItem('weitong.autoLogin') === '1'

if (hasToken || wasAutoLogin) {
  void userStore.bootstrapSession().finally(mountApp)
} else {
  mountApp()
  void userStore.bootstrapSession({ probeTimeoutMs: 2500 }).then((ok) => {
    if (!ok) return
    const here = router.currentRoute.value
    if (here.path !== '/login') return
    const dest = resolvePostLoginPath(here.query.meeting)
    void router.replace(dest === '/' ? '/' : dest)
  })
}
