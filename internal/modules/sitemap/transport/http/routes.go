package sitemaphttp

import "github.com/gin-gonic/gin"

// RegisterRoutes 注册站点根路径下的 SEO 资源路由。
// HEAD 与 GET 同 handler：爬虫/监测常用 HEAD 探活，缺失会落到 SPA 空壳返回 text/html。
func RegisterRoutes(engine gin.IRoutes, handler *Handler) {
	engine.GET("/sitemap.xml", handler.GetSitemap)
	engine.HEAD("/sitemap.xml", handler.GetSitemap)
	engine.GET("/robots.txt", handler.GetRobots)
	engine.HEAD("/robots.txt", handler.GetRobots)
	engine.GET("/llms.txt", handler.GetLLMs)
	engine.HEAD("/llms.txt", handler.GetLLMs)
	engine.GET("/indexnow-key.txt", handler.GetIndexNowKey)
	engine.HEAD("/indexnow-key.txt", handler.GetIndexNowKey)
}
