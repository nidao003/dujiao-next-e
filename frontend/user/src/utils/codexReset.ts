// ChatGPT / Codex 额度重置概率：数据源 codex-reset.com 公开免费 JSON API（CORS 开放、无需 key）。
// 使用条件（数据源要求）：展示处同屏注明并链接 Data: codex-reset.com；最多每分钟轮询一次。
// 这里前端直连 + 5 分钟缓存（内存 + localStorage），失败/超时/数据过期一律返回 null，
// 调用方整卡隐藏，绝不显示假数或旧数冒充实时。

export interface CodexResetForecast {
  /** 历史节奏模型：未来 24 小时内重置概率（%） */
  prob24h: number
  /** 历史节奏模型：未来 48 小时内重置概率（%） */
  prob48h: number
  confidence: string | null
  lastResetAt: string | null
  ageDays: number | null
  updatedAt: string
  /** 官方信号（如 Tibo 已承诺重置）：窗口内概率（%），无信号为 null。
   *  注意 API 语义：prob24h/prob48h 是历史节奏模型概率，未计入官方信号
   *  （context.effect=informational_only），与 commitment 是两套口径，不能并排展示。 */
  commitmentPercent: number | null
  signalWindowEndAt: string | null
  signalUrl: string | null
}

const API_URL = 'https://codex-reset.com/api/forecast'
const CACHE_KEY = 'codex-reset-forecast-v2'
const CACHE_TTL_MS = 5 * 60 * 1000
const FETCH_TIMEOUT_MS = 6000
/** 数据本身超过这个年龄视为过期，宁可不显示也不拿旧数充实时 */
const MAX_DATA_AGE_MS = 6 * 60 * 60 * 1000

const isPercent = (v: unknown): v is number =>
  typeof v === 'number' && Number.isFinite(v) && v >= 0 && v <= 100

const asRecord = (v: unknown): Record<string, unknown> | null =>
  v && typeof v === 'object' && !Array.isArray(v) ? (v as Record<string, unknown>) : null

const asIsoDate = (v: unknown): string | null =>
  typeof v === 'string' && !Number.isNaN(Date.parse(v)) ? v : null

/** 解析 /api/forecast 原始 JSON；字段不齐或数据过期返回 null（整卡隐藏）。 */
export function parseCodexResetForecast(raw: unknown, now: number = Date.now()): CodexResetForecast | null {
  const root = asRecord(raw)
  if (!root) return null
  const probabilities = asRecord(root.probabilities)
  if (!probabilities) return null
  // 原站首页展示 reset_outlook：全局重置或新增 banked（存储）重置的合并概率；
  // 顶层 probabilities 只是纯全局口径，两者不可混用。优先合并口径与原站对齐。
  const outlook = asRecord(root.reset_outlook)
  const outlookProbabilities = outlook?.scope === 'global_or_new_banked'
    ? asRecord(outlook.probabilities)
    : null
  const useOutlook = outlookProbabilities
    && isPercent(outlookProbabilities.rounded_24h)
    && isPercent(outlookProbabilities.rounded_48h)
  const prob24h = useOutlook ? outlookProbabilities.rounded_24h : probabilities.rounded_24h
  const prob48h = useOutlook ? outlookProbabilities.rounded_48h : probabilities.rounded_48h
  if (!isPercent(prob24h) || !isPercent(prob48h)) return null

  const updatedAt = asIsoDate(root.updated_at)
  if (!updatedAt) return null
  const ageMs = now - Date.parse(updatedAt)
  if (ageMs > MAX_DATA_AGE_MS || ageMs < -MAX_DATA_AGE_MS) return null

  // 官方信号：commitment 为 0-1 小数（如 0.93），signal_percent 为百分数兜底。
  let commitmentPercent: number | null = null
  const commitment = probabilities.commitment
  if (typeof commitment === 'number' && commitment > 0 && commitment <= 1) {
    commitmentPercent = Math.round(commitment * 100)
  } else if (isPercent(probabilities.signal_percent) && probabilities.signal_percent > 0) {
    commitmentPercent = Math.round(probabilities.signal_percent)
  }

  const signal = asRecord(root.official_signal)
  const window_ = signal ? asRecord(signal.window) : null
  const signalWindowEndAt = window_ ? asIsoDate(window_.end_at) : null
  // 承诺窗口已过就不再展示官方信号，避免拿过期承诺误导人
  if (signalWindowEndAt && Date.parse(signalWindowEndAt) <= now) commitmentPercent = null
  if (!signal) commitmentPercent = null

  const ageDays = typeof root.age_days === 'number' && Number.isFinite(root.age_days) && root.age_days >= 0
    ? root.age_days
    : null

  return {
    prob24h: Math.round(prob24h),
    prob48h: Math.round(prob48h),
    confidence: useOutlook && typeof outlook?.confidence === 'string' && outlook.confidence ? outlook.confidence : (typeof root.confidence === 'string' && root.confidence ? root.confidence : null),
    lastResetAt: asIsoDate(root.last_reset_at),
    ageDays,
    updatedAt,
    commitmentPercent,
    signalWindowEndAt: commitmentPercent != null ? signalWindowEndAt : null,
    signalUrl: commitmentPercent != null && signal && typeof signal.url === 'string' ? signal.url : null,
  }
}

/** 展示口径：有官方承诺时只展示承诺窗口概率（模型概率未计入信号，并排会自相矛盾）；
 *  无官方信号时展示历史节奏模型 24/48h。 */
export type CodexResetDisplayStat =
  | { kind: 'commitment'; percent: number }
  | { kind: 'next24h' | 'next48h'; percent: number }

export function codexResetDisplayStats(f: CodexResetForecast): CodexResetDisplayStat[] {
  if (f.commitmentPercent != null) return [{ kind: 'commitment', percent: f.commitmentPercent }]
  return [
    { kind: 'next24h', percent: f.prob24h },
    { kind: 'next48h', percent: f.prob48h },
  ]
}

/** 哪些商品页展示重置卡：ChatGPT 订阅与 Codex 额度（额度跟订阅走），其余品牌不展示。 */
export function isCodexResetProduct(slug: string | null | undefined): boolean {
  if (!slug) return false
  return slug === 'codex-credits' || slug.startsWith('chatgpt-') || slug.startsWith('gpt-pro-')
}

interface CacheEntry {
  fetchedAt: number
  forecast: CodexResetForecast
}

let memoryCache: CacheEntry | null = null
let inflight: Promise<CodexResetForecast | null> | null = null

const readStoredCache = (now: number): CodexResetForecast | null => {
  try {
    const raw = localStorage.getItem(CACHE_KEY)
    if (!raw) return null
    const entry = JSON.parse(raw) as CacheEntry
    if (!entry || typeof entry.fetchedAt !== 'number' || now - entry.fetchedAt > CACHE_TTL_MS) return null
    // 存的是解析后结构，仍按过期规则复核一遍 updatedAt
    if (!entry.forecast || now - Date.parse(entry.forecast.updatedAt) > MAX_DATA_AGE_MS) return null
    return entry.forecast
  } catch {
    return null
  }
}

const storeCache = (entry: CacheEntry) => {
  memoryCache = entry
  try {
    localStorage.setItem(CACHE_KEY, JSON.stringify(entry))
  } catch { /* localStorage 不可用时只用内存缓存 */ }
}

/** 取重置预测：5 分钟缓存内直接回缓存；请求失败/超时回 null（不回退旧缓存冒充实时）。 */
export async function fetchCodexResetForecast(now: number = Date.now()): Promise<CodexResetForecast | null> {
  if (memoryCache && now - memoryCache.fetchedAt <= CACHE_TTL_MS) return memoryCache.forecast
  const stored = readStoredCache(now)
  if (stored) {
    memoryCache = { fetchedAt: now, forecast: stored }
    return stored
  }
  if (inflight) return inflight

  inflight = (async () => {
    const controller = new AbortController()
    const timer = setTimeout(() => controller.abort(), FETCH_TIMEOUT_MS)
    try {
      const res = await fetch(API_URL, { signal: controller.signal, headers: { Accept: 'application/json' } })
      if (!res.ok) return null
      const forecast = parseCodexResetForecast(await res.json(), Date.now())
      if (forecast) storeCache({ fetchedAt: Date.now(), forecast })
      return forecast
    } catch {
      return null
    } finally {
      clearTimeout(timer)
      inflight = null
    }
  })()
  return inflight
}

/** Codex 重置日历：/api/timeline 已核实全局重置 + 存储重置动态（日期按 UTC）。 */
export type CodexResetCalendarDayKind = 'reset' | 'last' | 'banked' | null

export interface CodexResetCalendarDay {
  date: string
  day: number
  kind: CodexResetCalendarDayKind
  future: boolean
}

export interface CodexResetCalendarMonth {
  year: number
  month: number
  leadingBlanks: number
  days: CodexResetCalendarDay[]
}

export interface CodexResetCalendar {
  months: CodexResetCalendarMonth[]
  updatedAt: string
  medianGapDays: number | null
  recentMedianGapDays: number | null
  trackedSince: string | null
}

const TIMELINE_API_URL = 'https://codex-reset.com/api/timeline'
const TIMELINE_CACHE_KEY = 'codex-reset-calendar-v1'
const TIMELINE_CACHE_TTL_MS = 30 * 60 * 1000

const isCalendarDate = (v: unknown): v is string => {
  if (typeof v !== 'string' || !/^\d{4}-\d{2}-\d{2}$/.test(v)) return false
  const [year = 0, month = 0, day = 0] = v.split('-').map(Number)
  const date = new Date(Date.UTC(year, month - 1, day))
  return date.getUTCFullYear() === year && date.getUTCMonth() === month - 1 && date.getUTCDate() === day
}

const median = (values: number[]): number | null => {
  if (!values.length) return null
  const sorted = [...values].sort((a, b) => a - b)
  const mid = Math.floor(sorted.length / 2)
  return sorted.length % 2 ? (sorted[mid] ?? null) : ((sorted[mid - 1] ?? 0) + (sorted[mid] ?? 0)) / 2
}

const roundOne = (v: number | null): number | null => (v == null ? null : Math.round(v * 10) / 10)

/** 解析 /api/timeline，只保留已核实全局重置与存储重置动态，生成最近两个 UTC 月。 */
export function parseCodexResetCalendar(raw: unknown, now: number = Date.now()): CodexResetCalendar | null {
  const root = asRecord(raw)
  if (!root || !Array.isArray(root.events)) return null
  const updatedAt = asIsoDate(root.updated_at)
  if (!updatedAt) return null
  const ageMs = now - Date.parse(updatedAt)
  if (ageMs > MAX_DATA_AGE_MS || ageMs < -MAX_DATA_AGE_MS) return null

  const resetDates = new Set<string>()
  const bankedDates = new Set<string>()
  const resetTimes: number[] = []
  for (const item of root.events) {
    const event = asRecord(item)
    if (!event || !isCalendarDate(event.date)) continue
    if (event.group === 'reset' && event.confirmed === true) {
      resetDates.add(event.date)
      const announcedAt = asIsoDate(event.announced_at)
      if (announcedAt) resetTimes.push(Date.parse(announcedAt))
    } else if (event.group === 'credits') {
      bankedDates.add(event.date)
    }
  }
  if (!resetDates.size) return null

  const sortedResetDates = [...resetDates].sort()
  const lastResetDate = sortedResetDates[sortedResetDates.length - 1]
  const today = new Date(now)
  const todayKey = today.toISOString().slice(0, 10)
  const months: CodexResetCalendarMonth[] = []
  for (const offset of [-1, 0]) {
    const first = new Date(Date.UTC(today.getUTCFullYear(), today.getUTCMonth() + offset, 1))
    const year = first.getUTCFullYear()
    const month = first.getUTCMonth() + 1
    const dayCount = new Date(Date.UTC(year, month, 0)).getUTCDate()
    const days: CodexResetCalendarDay[] = []
    for (let day = 1; day <= dayCount; day++) {
      const date = `${year}-${String(month).padStart(2, '0')}-${String(day).padStart(2, '0')}`
      const kind: CodexResetCalendarDayKind = date === lastResetDate
        ? 'last'
        : resetDates.has(date)
          ? 'reset'
          : bankedDates.has(date)
            ? 'banked'
            : null
      days.push({ date, day, kind, future: date > todayKey })
    }
    months.push({ year, month, leadingBlanks: first.getUTCDay(), days })
  }

  const uniqueResetTimes = [...new Set(resetTimes)].sort((a, b) => a - b)
  const gaps = uniqueResetTimes.slice(1).map((time, i) => (time - (uniqueResetTimes[i] ?? time)) / 86400000)
  const latestResetTime = uniqueResetTimes[uniqueResetTimes.length - 1] ?? now
  const recentGaps = gaps.filter((_, i) => (uniqueResetTimes[i + 1] ?? 0) >= latestResetTime - 30 * 86400000)

  return {
    months,
    updatedAt,
    medianGapDays: roundOne(median(gaps)),
    recentMedianGapDays: roundOne(median(recentGaps)),
    trackedSince: sortedResetDates[0] ?? null,
  }
}

interface CalendarCacheEntry {
  fetchedAt: number
  calendar: CodexResetCalendar
}

let calendarMemoryCache: CalendarCacheEntry | null = null
let calendarInflight: Promise<CodexResetCalendar | null> | null = null

/** 取重置日历：30 分钟缓存；失败返回 null，不拿旧日历冒充最新。 */
export async function fetchCodexResetCalendar(now: number = Date.now()): Promise<CodexResetCalendar | null> {
  if (calendarMemoryCache && now - calendarMemoryCache.fetchedAt <= TIMELINE_CACHE_TTL_MS) {
    return calendarMemoryCache.calendar
  }
  try {
    const raw = localStorage.getItem(TIMELINE_CACHE_KEY)
    if (raw) {
      const entry = JSON.parse(raw) as CalendarCacheEntry
      if (
        entry
        && typeof entry.fetchedAt === 'number'
        && now - entry.fetchedAt <= TIMELINE_CACHE_TTL_MS
        && entry.calendar
        && now - Date.parse(entry.calendar.updatedAt) <= MAX_DATA_AGE_MS
      ) {
        calendarMemoryCache = { fetchedAt: now, calendar: entry.calendar }
        return entry.calendar
      }
    }
  } catch { /* 继续走网络 */ }
  if (calendarInflight) return calendarInflight

  calendarInflight = (async () => {
    const controller = new AbortController()
    const timer = setTimeout(() => controller.abort(), FETCH_TIMEOUT_MS)
    try {
      const res = await fetch(TIMELINE_API_URL, { signal: controller.signal, headers: { Accept: 'application/json' } })
      if (!res.ok) return null
      const calendar = parseCodexResetCalendar(await res.json(), Date.now())
      if (calendar) {
        const entry = { fetchedAt: Date.now(), calendar }
        calendarMemoryCache = entry
        try {
          localStorage.setItem(TIMELINE_CACHE_KEY, JSON.stringify(entry))
        } catch { /* localStorage 不可用时只用内存缓存 */ }
      }
      return calendar
    } catch {
      return null
    } finally {
      clearTimeout(timer)
      calendarInflight = null
    }
  })()
  return calendarInflight
}

/** Antigravity 全员 Gemini 重置（CC BY 4.0 数据）：只报已核实历史，不做概率。 */
export interface AntigravityReset {
  lastAt: string
  ageDays: number
  total: number | null
  medianGapDays: number | null
  summaryZh: string | null
  summaryEn: string | null
  sourceUrl: string | null
  updatedAt: string | null
}

const AGY_URL = 'https://antigravityreset.online/api/latest.json'
const AGY_CACHE_KEY = 'antigravity-reset-v1'
const AGY_TTL_MS = 30 * 60 * 1000

export function parseAntigravityReset(raw: unknown, now: number = Date.now()): AntigravityReset | null {
  const root = asRecord(raw)
  const latest = root ? asRecord(root.latest) : null
  if (!latest) return null
  const lastAt = asIsoDate(latest.announced_at)
  if (!lastAt) return null
  const summary = asRecord(latest.summary)
  const stats = root ? asRecord(root.stats) : null
  const num = (v: unknown): number | null => (typeof v === 'number' && Number.isFinite(v) ? v : null)
  return {
    lastAt,
    ageDays: Math.max(0, (now - Date.parse(lastAt)) / 86400000),
    total: stats ? num(stats.total_resets) : null,
    medianGapDays: stats ? num(stats.median_gap_days) : null,
    summaryZh: summary && typeof summary.zh === 'string' ? summary.zh : null,
    summaryEn: summary && typeof summary.en === 'string' ? summary.en : null,
    sourceUrl: typeof latest.source_url === 'string' && latest.source_url ? latest.source_url : null,
    updatedAt: root ? asIsoDate(root.generated_at) : null,
  }
}

export async function fetchAntigravityReset(now: number = Date.now()): Promise<AntigravityReset | null> {
  try {
    const raw = localStorage.getItem(AGY_CACHE_KEY)
    if (raw) {
      const entry = JSON.parse(raw) as { fetchedAt: number; data: AntigravityReset }
      if (entry && now - entry.fetchedAt <= AGY_TTL_MS && entry.data) {
        return { ...entry.data, ageDays: Math.max(0, (now - Date.parse(entry.data.lastAt)) / 86400000) }
      }
    }
  } catch { /* 继续走网络 */ }
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), FETCH_TIMEOUT_MS)
  try {
    const res = await fetch(AGY_URL, { signal: controller.signal, headers: { Accept: 'application/json' } })
    if (!res.ok) return null
    const data = parseAntigravityReset(await res.json(), Date.now())
    if (data) {
      try {
        localStorage.setItem(AGY_CACHE_KEY, JSON.stringify({ fetchedAt: Date.now(), data }))
      } catch { /* 忽略 */ }
    }
    return data
  } catch {
    return null
  } finally {
    clearTimeout(timer)
  }
}
