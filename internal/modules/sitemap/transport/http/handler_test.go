package sitemaphttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakeGenerator struct {
	xml         string
	robots      string
	err         error
	base        string
	includeLLMs bool
}

func (f *fakeGenerator) Generate(_ context.Context, baseURL string) (string, error) {
	f.base = baseURL
	return f.xml, f.err
}

func (f *fakeGenerator) GenerateLLMs(_ context.Context, baseURL, _ string) (string, error) {
	f.base = baseURL
	return "# llms", nil
}

func (f *fakeGenerator) GenerateRobots(baseURL string, includeLLMs bool) string {
	f.base = baseURL
	f.includeLLMs = includeLLMs
	return f.robots
}

type fakeBrand struct {
	url      string
	err      error
	template string
}

func (f fakeBrand) GetSiteName() (string, error) { return "Demo", nil }

func (f fakeBrand) GetStorefrontTemplate() (string, error) { return f.template, nil }

func (f fakeBrand) GetSiteURL() (string, error) {
	return f.url, f.err
}

func TestGetSitemapUsesConfiguredSiteURL(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gen := &fakeGenerator{xml: "<urlset/>"}
	handler := NewHandler(gen, fakeBrand{url: "https://shop.example/"})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil)
	c.Request.Host = "ignored.example"

	handler.GetSitemap(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status want 200 got %d", w.Code)
	}
	if gen.base != "https://shop.example" {
		t.Fatalf("base URL want https://shop.example got %q", gen.base)
	}
	if !strings.Contains(w.Header().Get("Content-Type"), "application/xml") {
		t.Fatalf("unexpected content type %q", w.Header().Get("Content-Type"))
	}
}

func TestGetSitemapFallsBackToRequestHost(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gen := &fakeGenerator{xml: "<urlset/>"}
	handler := NewHandler(gen, fakeBrand{url: ""})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil)
	req.Host = "store.example"
	req.Header.Set("X-Forwarded-Proto", "https")
	c.Request = req

	handler.GetSitemap(c)

	if gen.base != "https://store.example" {
		t.Fatalf("base URL want https://store.example got %q", gen.base)
	}
}

func TestGetSitemapUnavailableWithoutGenerator(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(nil, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil)

	handler.GetSitemap(c)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status want 503 got %d", w.Code)
	}
}

func TestGetRobotsFallsBackWhenGeneratorMissing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(nil, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/robots.txt", nil)

	handler.GetRobots(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status want 200 got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "User-agent: *") {
		t.Fatalf("unexpected robots body %q", w.Body.String())
	}
}

// llms/Content-Signal 仅 vault 模板启用，classic 站点保持原行为。
func TestLLMsOnlyForVaultTemplate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		template string
		wantLLMs int
		wantFlag bool
	}{
		{template: "vault", wantLLMs: http.StatusOK, wantFlag: true},
		{template: "classic", wantLLMs: http.StatusNotFound, wantFlag: false},
		{template: "atelier", wantLLMs: http.StatusNotFound, wantFlag: false},
		{template: "", wantLLMs: http.StatusNotFound, wantFlag: false},
	} {
		gen := &fakeGenerator{robots: "User-agent: *\n"}
		handler := NewHandler(gen, fakeBrand{url: "https://shop.example", template: tc.template})

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/llms.txt", nil)
		handler.GetLLMs(c)
		if w.Code != tc.wantLLMs {
			t.Fatalf("template %q llms status want %d got %d", tc.template, tc.wantLLMs, w.Code)
		}

		w = httptest.NewRecorder()
		c, _ = gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/robots.txt", nil)
		handler.GetRobots(c)
		if gen.includeLLMs != tc.wantFlag {
			t.Fatalf("template %q robots includeLLMs want %v got %v", tc.template, tc.wantFlag, gen.includeLLMs)
		}
	}
}
