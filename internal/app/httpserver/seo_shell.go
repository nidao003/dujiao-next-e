package httpserver

import (
	"encoding/json"
	"html"
	"strings"
	"sync"
	"time"

	"github.com/dujiao-next/internal/constants"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
)

// vaultSeoHeadProvider 为 vault 模板站点（订订猫）生成 SPA 空壳的服务端 SEO 片段。
// 前台是 CSR：空壳本身 title 为空、无 meta，不执行 JS 的爬虫/分享抓取拿不到任何信息。
// classic（充鸭鸭）已有 ya-proxy 注入层，保持原样不注入，避免双份 meta。
// 配置读自 site_config.seo / brand（zh-CN 为默认语言），60 秒缓存避免每请求查库。
func vaultSeoHeadProvider(settings *settingsapp.Service) func(path string) string {
	var mu sync.Mutex
	var cachedAt time.Time
	var cached map[string]interface{}

	load := func() map[string]interface{} {
		mu.Lock()
		defer mu.Unlock()
		if cached != nil && time.Since(cachedAt) < time.Minute {
			return cached
		}
		value, err := settings.GetByKey(constants.SettingKeySiteConfig)
		if err != nil || value == nil {
			return cached
		}
		cached = value
		cachedAt = time.Now()
		return cached
	}

	return func(path string) string {
		if settings == nil {
			return ""
		}
		cfg := load()
		if cfg == nil {
			return ""
		}
		if tpl, _ := cfg[constants.SettingFieldStorefrontTemplate].(string); tpl != constants.StorefrontTemplateVault {
			return ""
		}
		brand, _ := cfg["brand"].(map[string]interface{})
		seo, _ := cfg["seo"].(map[string]interface{})
		siteName := strVal(brand["site_name"])
		siteURL := strings.TrimRight(strVal(brand["site_url"]), "/")
		title := localizedVal(seo["title"])
		desc := localizedVal(seo["description"])
		keywords := localizedVal(seo["keywords"])
		ogImage := strVal(seo["default_og_image"])
		if ogImage == "" {
			ogImage = strVal(seo["og_image"])
		}
		if title == "" {
			title = siteName
		}
		if title == "" {
			return ""
		}

		// 私密/交易路径不索引
		for _, p := range []string{"/me", "/cart", "/checkout", "/pay", "/orders", "/guest", "/auth", "/recharge-orders"} {
			if path == p || strings.HasPrefix(path, p+"/") {
				return "<title>" + html.EscapeString(title) + "</title>" +
					`<meta name="robots" content="noindex, nofollow">`
			}
		}

		// 静态公开页专属标题（其余路径用站点标题，详情页由前端 useHead 精修）
		pageTitles := map[string]string{
			"/products": "全部商品",
			"/blog":     "博客",
			"/beginner": "新手模式 · 五步开通 ChatGPT Plus",
			"/notice":   "公告",
			"/about":    "关于我们",
		}
		pageTitle := title
		if t, ok := pageTitles[path]; ok && siteName != "" {
			pageTitle = t + " - " + siteName
		}
		if path == "/beginner" {
			desc = "第一次用 ChatGPT？订订猫新手模式五步带你走完：装网络、查环境、备账号、登录、开通 Plus，零基础几分钟搞定。"
		}

		var b strings.Builder
		b.WriteString("<title>" + html.EscapeString(pageTitle) + "</title>")
		if desc != "" {
			b.WriteString(`<meta name="description" content="` + html.EscapeString(desc) + `">`)
		}
		if keywords != "" {
			b.WriteString(`<meta name="keywords" content="` + html.EscapeString(keywords) + `">`)
		}
		canonical := ""
		if siteURL != "" {
			canonical = siteURL + path
			b.WriteString(`<link rel="canonical" href="` + html.EscapeString(canonical) + `">`)
		}
		b.WriteString(`<meta property="og:type" content="website">`)
		b.WriteString(`<meta property="og:title" content="` + html.EscapeString(pageTitle) + `">`)
		if desc != "" {
			b.WriteString(`<meta property="og:description" content="` + html.EscapeString(desc) + `">`)
		}
		if canonical != "" {
			b.WriteString(`<meta property="og:url" content="` + html.EscapeString(canonical) + `">`)
		}
		if ogImage != "" {
			b.WriteString(`<meta property="og:image" content="` + html.EscapeString(ogImage) + `">`)
		}
		if siteName != "" {
			b.WriteString(`<meta property="og:site_name" content="` + html.EscapeString(siteName) + `">`)
		}
		b.WriteString(`<meta name="twitter:card" content="summary_large_image">`)
		b.WriteString(`<meta name="twitter:title" content="` + html.EscapeString(pageTitle) + `">`)
		if desc != "" {
			b.WriteString(`<meta name="twitter:description" content="` + html.EscapeString(desc) + `">`)
		}
		if ogImage != "" {
			b.WriteString(`<meta name="twitter:image" content="` + html.EscapeString(ogImage) + `">`)
		}
		if path == "/" && siteURL != "" {
			ld := map[string]interface{}{
				"@context": "https://schema.org",
				"@graph": []map[string]interface{}{
					{"@type": "WebSite", "name": siteName, "url": siteURL + "/", "description": desc},
					{"@type": "Organization", "name": siteName, "url": siteURL + "/", "logo": ogImage},
				},
			}
			if raw, err := json.Marshal(ld); err == nil {
				b.WriteString(`<script type="application/ld+json">` + string(raw) + `</script>`)
			}
		}
		return b.String()
	}
}

func strVal(v interface{}) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

// localizedVal 取三语块的 zh-CN，缺失回落 en-US / 纯字符串。
func localizedVal(v interface{}) string {
	if s := strVal(v); s != "" {
		return s
	}
	m, _ := v.(map[string]interface{})
	if m == nil {
		return ""
	}
	if s := strVal(m["zh-CN"]); s != "" {
		return s
	}
	return strVal(m["en-US"])
}
