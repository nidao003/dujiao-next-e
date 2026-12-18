// 部署后旧页面引用的懒加载 chunk 已不存在时，动态 import 会失败、
// vue-router 导航被静默取消，表现为「点击个人中心毫无反应」。
// 识别这类错误后整页刷新到目标地址，加载新版 index 与 chunk；
// 用 sessionStorage 记时间戳防刷新循环（真故障时不无限重载）。

const RELOAD_KEY = 'dj-chunk-reload-at'
const RELOAD_COOLDOWN_MS = 30_000

export const isChunkLoadError = (err: unknown): boolean => {
    const message = err instanceof Error ? `${err.name} ${err.message}` : String(err ?? '')
    return /failed to fetch dynamically imported module|error loading dynamically imported module|importing a module script failed|chunkloaderror|loading chunk [\w-]+ failed|unable to preload css/i.test(message)
}

export const reloadForStaleChunk = (targetPath?: string): boolean => {
    if (typeof window === 'undefined') return false
    try {
        const last = Number(window.sessionStorage.getItem(RELOAD_KEY) || 0)
        if (Date.now() - last < RELOAD_COOLDOWN_MS) return false
        window.sessionStorage.setItem(RELOAD_KEY, String(Date.now()))
    } catch {
        /* sessionStorage 不可用时仍刷新一次 */
    }
    const target = targetPath && targetPath.startsWith('/') ? targetPath : window.location.pathname + window.location.search
    window.location.assign(target)
    return true
}
