package sitemaphttp

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// IndexNow 接入：INDEXNOW_KEY 环境变量配置后启用（vault 站点）。
// key 文件固定路径 /indexnow-key.txt，提交时以 keyLocation 指明；
// sitemap 被抓取时至多每天向 IndexNow 推送一次全站 URL（Bing/Yandex 等即时收录）。
var (
	indexNowEndpoint = "https://api.indexnow.org/indexnow"
	indexNowMu       sync.Mutex
	indexNowLastPing time.Time
	locRe            = regexp.MustCompile(`<loc>([^<]+)</loc>`)
)

func indexNowKey() string {
	return strings.TrimSpace(os.Getenv("INDEXNOW_KEY"))
}

// GetIndexNowKey GET /indexnow-key.txt
func (h *Handler) GetIndexNowKey(c *gin.Context) {
	key := indexNowKey()
	if key == "" || !h.llmsEnabled() {
		c.String(404, "not found")
		return
	}
	c.Data(200, "text/plain; charset=utf-8", []byte(key))
}

func (h *Handler) maybePingIndexNow(baseURL, sitemapXML string) {
	key := indexNowKey()
	if key == "" || !h.llmsEnabled() {
		return
	}
	indexNowMu.Lock()
	if time.Since(indexNowLastPing) < 24*time.Hour {
		indexNowMu.Unlock()
		return
	}
	indexNowLastPing = time.Now()
	indexNowMu.Unlock()

	urls := make([]string, 0, 128)
	for _, m := range locRe.FindAllStringSubmatch(sitemapXML, -1) {
		urls = append(urls, m[1])
	}
	if len(urls) == 0 {
		return
	}
	host := ""
	if u, err := url.Parse(baseURL); err == nil {
		host = u.Host
	}
	payload, err := json.Marshal(map[string]interface{}{
		"host":        host,
		"key":         key,
		"keyLocation": strings.TrimRight(baseURL, "/") + "/indexnow-key.txt",
		"urlList":     urls,
	})
	if err != nil {
		return
	}
	go func() {
		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Post(indexNowEndpoint, "application/json", bytes.NewReader(payload))
		if err == nil {
			resp.Body.Close()
		}
	}()
}
