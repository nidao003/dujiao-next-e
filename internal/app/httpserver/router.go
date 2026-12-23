package httpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/http"
	"path"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dujiao-next/internal/app/container"
	"github.com/dujiao-next/internal/app/httpserver/middleware"
	"github.com/dujiao-next/internal/authz"
	adminauthwiring "github.com/dujiao-next/internal/bootstrap/adminauth"
	adminauthzwiring "github.com/dujiao-next/internal/bootstrap/adminauthz"
	adminuserwiring "github.com/dujiao-next/internal/bootstrap/adminuser"
	affiliatebootstrap "github.com/dujiao-next/internal/bootstrap/affiliate"
	catalogproductbootstrap "github.com/dujiao-next/internal/bootstrap/catalogproduct"
	channelwiring "github.com/dujiao-next/internal/bootstrap/channelapi"
	channeluserwiring "github.com/dujiao-next/internal/bootstrap/channeluser"
	fulfillmentwiring "github.com/dujiao-next/internal/bootstrap/fulfillment"
	orderwiring "github.com/dujiao-next/internal/bootstrap/order"
	paymentwiring "github.com/dujiao-next/internal/bootstrap/payment"
	publicconfigwiring "github.com/dujiao-next/internal/bootstrap/publicconfig"
	resellerbootstrap "github.com/dujiao-next/internal/bootstrap/reseller"
	upstreamwiring "github.com/dujiao-next/internal/bootstrap/upstreamapi"
	userauthwiring "github.com/dujiao-next/internal/bootstrap/userauth"
	walletbootstrap "github.com/dujiao-next/internal/bootstrap/wallet"
	"github.com/dujiao-next/internal/cache"
	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/logger"
	apicredentialtransport "github.com/dujiao-next/internal/modules/apicredential/transport/http"
	auditlogtransport "github.com/dujiao-next/internal/modules/auditlog/transport/http"
	captchahttp "github.com/dujiao-next/internal/modules/captcha/transport/http"
	cardsecrettransport "github.com/dujiao-next/internal/modules/cardsecret/transport/http"
	carttransport "github.com/dujiao-next/internal/modules/cart/transport/http"
	categoryhttp "github.com/dujiao-next/internal/modules/catalog/category/transport/http"
	mappinghttp "github.com/dujiao-next/internal/modules/catalog/mapping/transport/http"
	producthttp "github.com/dujiao-next/internal/modules/catalog/product/transport/http"
	contenttransport "github.com/dujiao-next/internal/modules/content/transport/http"
	coupontransport "github.com/dujiao-next/internal/modules/coupon/transport/http"
	dashboardtransport "github.com/dujiao-next/internal/modules/dashboard/transport/http"
	giftcardtransport "github.com/dujiao-next/internal/modules/giftcard/transport/http"
	memberlevelproductadapter "github.com/dujiao-next/internal/modules/memberlevel/infrastructure/productadapter"
	memberleveltransport "github.com/dujiao-next/internal/modules/memberlevel/transport/http"
	notificationtransport "github.com/dujiao-next/internal/modules/notification/transport/http"
	procurementtransport "github.com/dujiao-next/internal/modules/procurement/transport/http"
	promotiontransport "github.com/dujiao-next/internal/modules/promotion/transport/http"
	settingstransport "github.com/dujiao-next/internal/modules/settings/transport/http"
	sitemapbrand "github.com/dujiao-next/internal/modules/sitemap/infrastructure/settingsbrand"
	sitemaptransport "github.com/dujiao-next/internal/modules/sitemap/transport/http"
	telegramchanneltransport "github.com/dujiao-next/internal/modules/telegram/channelbot/transport/http"
	"github.com/dujiao-next/internal/web"

	"github.com/gin-gonic/gin"
)

// SetupRouter 初始化路由。
func SetupRouter(cfg *config.Config, c *container.Container) *gin.Engine {
	log := logger.L
	if log == nil {
		log = logger.Init(cfg.Server.Mode, cfg.Log.ToLoggerOptions())
	}
	r := gin.New()
	if err := configureTrustedProxies(r, cfg.Server.TrustedProxies); err != nil {
		panic(fmt.Errorf("server.trusted_proxies 配置错误: %w", err))
	}
	captchaVerifier := captchahttp.NewVerifier(c.CaptchaService)

	// 初始化 Handler（按前台/后台分组）
	adminAuthHandlers := adminauthwiring.New(c)
	adminLoginHandler := adminAuthHandlers.Login
	admin2FAHandler := adminAuthHandlers.TwoFA
	adminUser2FAHandler := adminAuthHandlers.UserTwoFA
	adminUserHandler := adminuserwiring.NewHandler(c)
	adminAuthzHandler := adminauthzwiring.NewHandler(c)
	adminFulfillmentHandler := fulfillmentwiring.NewAdminHandler(c)
	orderHandlers := orderwiring.New(c)
	adminOrderHandler := orderHandlers.Admin
	adminOrderRefundHandler := orderHandlers.AdminRefund
	userOrderHandler := orderHandlers.User
	guestOrderHandler := orderHandlers.Guest
	orderPreviewHandler := orderHandlers.Preview
	orderCreateHandler := orderHandlers.Create
	paymentHandlers := paymentwiring.New(c)
	paymentLatestHandler := paymentHandlers.Latest
	paymentWriteHandler := paymentHandlers.Write
	adminPaymentHandler := paymentHandlers.Admin
	adminPaymentChannelHandler := paymentHandlers.AdminChannel
	paymentWebhookHandler := paymentHandlers.Webhook
	paymentCallbackHandler := paymentHandlers.Callback
	paymentEpayRedirectHandler := paymentHandlers.EpayRedirect
	publicConfigHandler := publicconfigwiring.NewHandler(c)
	userCartHandler := carttransport.NewUserHandler(c.CartService)
	channelHandler := channelwiring.NewHandler(c)
	upstreamHandler := upstreamwiring.NewHandler(c)
	publicContentHandler := contenttransport.NewPublicHandler(
		c.ContentPostService,
		c.ContentPostCategoryService,
		c.ContentBannerService,
	)
	publicCatalogHandler := catalogproductbootstrap.NewPublicHTTP(catalogproductbootstrap.PublicHTTPDependencies{
		Products:     c.ProductReadService,
		Hidden:       c.ResellerStore,
		Pricer:       c.ResellerPricingResolver,
		Promotions:   c.PromotionRepo,
		MemberLevels: c.MemberLevelService,
		Mappings:     c.ProductMappingRepo,
		SKUMappings:  c.SKUMappingRepo,
		RelatedPosts: c.ContentPostService,
	})
	publicCategoryHandler := categoryhttp.NewPublicHandler(c.CategoryService)
	adminContentHandler := contenttransport.NewAdminHandler(
		c.ContentPostService,
		c.ContentPostCategoryService,
		c.ContentBannerService,
		c.ContentMediaService,
	)
	adminDashboardHandler := dashboardtransport.NewAdminHandler(c.DashboardService)
	adminMemberLevelHandler := memberleveltransport.NewAdminHandler(c.MemberLevelService, memberlevelproductadapter.New(c.ProductRepo, c.ProductSKURepo))
	publicMemberLevelHandler := memberleveltransport.NewPublicHandler(c.MemberLevelService)
	userMemberLevelHandler := memberleveltransport.NewUserHandler(c.MemberLevelService, memberlevelproductadapter.New(c.ProductRepo, c.ProductSKURepo))
	userAuthHandlers := userauthwiring.New(c)
	userProfileHandler := userAuthHandlers.Profile
	userEmailHandler := userAuthHandlers.Email
	userPasswordHandler := userAuthHandlers.Password
	userVerifyHandler := userAuthHandlers.Verify
	userLoginHandler := userAuthHandlers.Login
	user2FAHandler := userAuthHandlers.TwoFA
	userTelegramOIDCHandler := userAuthHandlers.TelegramOIDC
	userTelegramHandler := userAuthHandlers.Telegram
	userGoogleHandler := userAuthHandlers.Google
	userInviteHandler := userAuthHandlers.Invite
	walletHandlers := walletbootstrap.New(c)
	userWalletHandler := walletHandlers.User
	adminWalletHandler := walletHandlers.Admin
	channelWalletHandler := walletHandlers.Channel
	channelMemberLevelHandler := memberleveltransport.NewChannelHandler(c.MemberLevelService)
	adminApiCredentialHandler := apicredentialtransport.NewAdminHandler(c.ApiCredentialService)
	userApiCredentialHandler := apicredentialtransport.NewUserHandler(c.ApiCredentialService)
	adminAuditLogHandler := auditlogtransport.NewAdminHandler(c.AuthzAuditService, c.UserLoginLogService)
	adminCardSecretHandler := cardsecrettransport.NewAdminHandler(c.CardSecretService)
	adminCatalogCategoryHandler := categoryhttp.NewAdminCategoryHandler(c.CategoryService)
	adminCatalogProductHandler := producthttp.NewAdminProductHandler(
		c.ProductReadService,
		c.ProductWriteService,
		c.ProductAdminService,
		c.SettingService,
		c.ProductMappingRepo,
		c.SKUMappingRepo,
	)
	adminCatalogProductMappingHandler := mappinghttp.NewAdminHandler(c.ProductMappingService)
	userAuditLogHandler := auditlogtransport.NewUserHandler(c.UserLoginLogService)
	adminCouponHandler := coupontransport.NewAdminHandler(c.CouponAdminService)
	adminGiftCardHandler := giftcardtransport.NewAdminHandler(c.GiftCardService)
	userGiftCardHandler := giftcardtransport.NewUserHandler(c.GiftCardService, captchaVerifier)
	channelGiftCardHandler := giftcardtransport.NewChannelHandler(
		c.GiftCardService,
		channeluserwiring.NewSimpleProvisioner(c.UserAuthService),
	)
	channelAffiliateHandler := affiliatebootstrap.NewChannelHandler(c)
	channelTelegramBotHandler := telegramchanneltransport.NewChannelBotHandler(c.SettingService, c.ChannelClientService)
	adminSettingsHandler := settingstransport.NewAdminHandler(c.SettingService)
	adminPromotionHandler := promotiontransport.NewAdminHandler(c.PromotionAdminService)
	adminNotificationHandler := notificationtransport.NewAdminHandler(c.SettingService, c.NotificationLogService, c.NotificationService)
	adminProcurementHandler := procurementtransport.NewAdminHandler(c.ProcurementOrderService)
	resellerHandlers := resellerbootstrap.New(c)
	userResellerHandler := resellerHandlers.User
	userResellerProductSettingHandler := resellerHandlers.UserProductSetting
	userResellerFinanceHandler := resellerHandlers.UserFinance
	userResellerOrderHandler := resellerHandlers.UserOrder
	adminResellerManagementHandler := resellerHandlers.AdminManagement
	adminResellerProfileDetailHandler := resellerHandlers.AdminProfileDetail
	adminResellerSiteConfigHandler := resellerHandlers.AdminSiteConfig
	adminResellerProductSettingHandler := resellerHandlers.AdminProductSetting
	adminResellerOperationsHandler := resellerHandlers.AdminOperations
	adminResellerFinanceHandler := resellerHandlers.AdminFinance

	redisPrefix := strings.TrimSpace(cfg.Redis.Prefix)
	if redisPrefix == "" {
		redisPrefix = constants.RedisPrefixDefault
	}
	redisClient := cache.Client()
	loginRule := middleware.RateLimitRule{
		Prefix:        fmt.Sprintf("%s:rate:login", redisPrefix),
		WindowSeconds: cfg.Security.LoginRateLimit.WindowSeconds,
		MaxRequests:   cfg.Security.LoginRateLimit.MaxAttempts,
		BlockSeconds:  cfg.Security.LoginRateLimit.BlockSeconds,
		MessageKey:    "error.login_too_many",
	}
	adminLoginRule := middleware.RateLimitRule{
		Prefix:        fmt.Sprintf("%s:rate:admin_login", redisPrefix),
		WindowSeconds: cfg.Security.LoginRateLimit.WindowSeconds,
		MaxRequests:   cfg.Security.LoginRateLimit.MaxAttempts,
		BlockSeconds:  cfg.Security.LoginRateLimit.BlockSeconds,
		MessageKey:    "error.login_too_many",
	}
	guestReadRule := middleware.RateLimitRule{
		Prefix:        fmt.Sprintf("%s:rate:guest_orders:read", redisPrefix),
		WindowSeconds: 60,
		MaxRequests:   120,
		BlockSeconds:  60,
		MessageKey:    "error.rate_limited",
	}
	guestWriteRule := middleware.RateLimitRule{
		Prefix:        fmt.Sprintf("%s:rate:guest_orders:write", redisPrefix),
		WindowSeconds: 60,
		MaxRequests:   20,
		BlockSeconds:  300,
		MessageKey:    "error.rate_limited",
	}
	upstreamAPIRule := middleware.RateLimitRule{
		Prefix:        fmt.Sprintf("%s:rate:upstream_api", redisPrefix),
		WindowSeconds: 60,
		MaxRequests:   60,
		BlockSeconds:  30,
		MessageKey:    "error.rate_limited",
	}
	// 渠道 API：按 IP|渠道 Key 计数，Bot 单机高频调用给足余量
	channelAPIRule := middleware.RateLimitRule{
		Prefix:        fmt.Sprintf("%s:rate:channel_api", redisPrefix),
		WindowSeconds: 60,
		MaxRequests:   600,
		BlockSeconds:  30,
		MessageKey:    "error.rate_limited",
	}
	// 支付回调 / webhook / 上游回调：网关重试频率远低于此
	callbackRule := middleware.RateLimitRule{
		Prefix:        fmt.Sprintf("%s:rate:callback", redisPrefix),
		WindowSeconds: 60,
		MaxRequests:   120,
		BlockSeconds:  60,
		MessageKey:    "error.rate_limited",
	}
	// 礼品卡兑换：按用户+IP 计数
	giftCardRedeemRule := middleware.RateLimitRule{
		Prefix:        fmt.Sprintf("%s:rate:gift_card_redeem", redisPrefix),
		WindowSeconds: 60,
		MaxRequests:   10,
		BlockSeconds:  300,
		MessageKey:    "error.rate_limited",
	}

	// middleware.RequestIDMiddleware 必须前置于 middleware.RecoveryMiddleware：panic 日志与响应都依赖 request_id。
	r.Use(middleware.RequestIDMiddleware())
	r.Use(middleware.RecoveryMiddleware())
	r.Use(middleware.LoggerMiddleware(log))
	r.Use(middleware.CORSMiddleware(cfg.CORS))
	r.Use(middleware.CallbackRouteMiddleware(c.SettingService, paymentCallbackHandler, paymentWebhookHandler, upstreamHandler))

	// 静态文件服务（上传的图片）必须放在前面。
	// 所有上传文件一律禁止脚本：即使上传校验被绕过（如 telegram 场景不限扩展名、上游图片），
	// 直接打开 /uploads/x.html 也不会在站点源下执行脚本；<img src> 引用不受影响。
	// SVG 额外强制下载。
	r.Group("/uploads", func(c *gin.Context) {
		c.Header("Content-Security-Policy", "sandbox; script-src 'none'")
		c.Header("X-Content-Type-Options", "nosniff")
		if strings.EqualFold(path.Ext(c.Request.URL.Path), ".svg") {
			c.Header("Content-Disposition", "attachment")
		}
	}).Static("/", "./uploads")

	// SEO 资源（动态生成）。
	sitemaptransport.RegisterRoutes(r, sitemaptransport.NewHandler(c.SitemapService, sitemapbrand.New(c.SettingService)))

	apiV1 := r.Group("/api/v1")
	// 允许爬虫抓取公开接口用于渲染，但 JSON 响应本身不应进入搜索索引
	apiV1.Use(func(c *gin.Context) {
		c.Header("X-Robots-Tag", "noindex")
		c.Next()
	})
	registerStorefrontRoutes(apiV1, cfg, c, publicContentHandler, publicCatalogHandler, publicCategoryHandler, userResellerHandler, userResellerProductSettingHandler, userResellerFinanceHandler, userResellerOrderHandler, userApiCredentialHandler, userAuditLogHandler, userGiftCardHandler, publicMemberLevelHandler, userMemberLevelHandler, userProfileHandler, userEmailHandler, userPasswordHandler, userVerifyHandler, userTelegramOIDCHandler, userTelegramHandler, userGoogleHandler, userLoginHandler, user2FAHandler, userInviteHandler, publicConfigHandler, userCartHandler, userOrderHandler, guestOrderHandler, orderPreviewHandler, orderCreateHandler, paymentLatestHandler, paymentWriteHandler, userWalletHandler, redisClient, loginRule, guestReadRule, guestWriteRule, giftCardRedeemRule)
	registerUpstreamRoutes(apiV1, c, upstreamHandler, redisClient, upstreamAPIRule, callbackRule)
	registerChannelRoutes(apiV1, c, channelHandler, channelMemberLevelHandler, channelGiftCardHandler, channelAffiliateHandler, channelTelegramBotHandler, channelWalletHandler, redisClient, channelAPIRule)
	registerPaymentCallbackRoutes(apiV1, paymentCallbackHandler, paymentWebhookHandler, paymentEpayRedirectHandler, redisClient, callbackRule)
	registerAdminRoutes(r, apiV1, cfg, c, adminLoginHandler, admin2FAHandler, adminUser2FAHandler, adminUserHandler, adminAuthzHandler, adminFulfillmentHandler, adminOrderHandler, adminOrderRefundHandler, adminContentHandler, adminDashboardHandler, adminMemberLevelHandler, adminApiCredentialHandler, adminAuditLogHandler, adminCardSecretHandler, adminCatalogCategoryHandler, adminCatalogProductHandler, adminCatalogProductMappingHandler, adminCouponHandler, adminGiftCardHandler, adminPromotionHandler, adminNotificationHandler, adminProcurementHandler, adminResellerManagementHandler, adminResellerProfileDetailHandler, adminResellerSiteConfigHandler, adminResellerProductSettingHandler, adminResellerOperationsHandler, adminResellerFinanceHandler, adminSettingsHandler, adminWalletHandler, adminPaymentHandler, adminPaymentChannelHandler, redisClient, adminLoginRule)

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 嵌入式前端资源（仅在 -tags fullstack 构建时生效）
	if web.Enabled() {
		// cmd/server 已在数据库初始化之前校验过一次；这里保留是为了兜住其它调用方
		// （测试、未来的其它入口）——重复校验没有代价，漏校验会让 RegisterAdmin panic。
		if err := web.ValidateAdminPath(cfg.Web.AdminPath); err != nil {
			log.Sugar().Fatalf("web.admin_path 配置错误: %v", err)
		}
		if err := web.RegisterAdmin(r, cfg.Web.AdminPath, web.AdminFS()); err != nil {
			log.Sugar().Fatalf("注册 admin SPA 失败: %v", err)
		}
		if err := web.RegisterUserWithSEO(r, web.UserFS(), vaultSeoProvider(c)); err != nil {
			log.Sugar().Fatalf("注册 user SPA 失败: %v", err)
		}
	}

	return r
}

func configureTrustedProxies(engine *gin.Engine, trustedProxies []string) error {
	if engine == nil {
		return fmt.Errorf("gin engine is nil")
	}
	for _, rawProxy := range trustedProxies {
		proxy := strings.TrimSpace(rawProxy)
		if proxy == "" {
			return fmt.Errorf("trusted proxy cannot be empty")
		}
		if net.ParseIP(proxy) != nil {
			continue
		}
		_, network, err := net.ParseCIDR(proxy)
		if err != nil {
			return fmt.Errorf("invalid trusted proxy %q: %w", proxy, err)
		}
		ones, bits := network.Mask.Size()
		if ones == 0 && (bits == 32 || bits == 128) {
			return fmt.Errorf("trusted proxy %q would trust every address", proxy)
		}
	}
	return engine.SetTrustedProxies(trustedProxies)
}

type adminPermissionCatalogItem struct {
	Module     string `json:"module"`
	Method     string `json:"method"`
	Object     string `json:"object"`
	Permission string `json:"permission"`
}

func buildAdminPermissionCatalog(engine *gin.Engine) []adminPermissionCatalogItem {
	if engine == nil {
		return []adminPermissionCatalogItem{}
	}

	routes := engine.Routes()
	seen := make(map[string]struct{}, len(routes))
	items := make([]adminPermissionCatalogItem, 0, len(routes))

	for _, item := range routes {
		method := strings.ToUpper(strings.TrimSpace(item.Method))
		if method == "" || method == http.MethodOptions || method == http.MethodHead {
			continue
		}
		if !strings.HasPrefix(item.Path, "/api/v1/admin/") {
			continue
		}
		if item.Path == "/api/v1/admin/login" {
			continue
		}
		if item.Path == "/api/v1/admin/login/verify-2fa" {
			continue
		}
		object := authz.NormalizeObject(item.Path)
		permission := method + ":" + object
		if _, exists := seen[permission]; exists {
			continue
		}
		seen[permission] = struct{}{}
		items = append(items, adminPermissionCatalogItem{
			Module:     deriveAdminPermissionModule(object),
			Method:     method,
			Object:     object,
			Permission: permission,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Module == items[j].Module {
			if items[i].Object == items[j].Object {
				return items[i].Method < items[j].Method
			}
			return items[i].Object < items[j].Object
		}
		return items[i].Module < items[j].Module
	})

	return items
}

func deriveAdminPermissionModule(object string) string {
	normalized := strings.TrimPrefix(strings.TrimSpace(object), "/")
	if normalized == "" {
		return "system"
	}
	segments := strings.Split(normalized, "/")
	if len(segments) <= 1 {
		return segments[0]
	}
	if segments[0] != "admin" {
		return segments[0]
	}
	if segments[1] == "authz" {
		return "authz"
	}
	return segments[1]
}

// seoEntity 是详情页服务端 SEO 所需的实体投影（商品/文章/分类）。
type seoEntity struct {
	Kind         string // product | article | category
	Title        string
	Description  string
	Body         string // 纯文本正文摘要（noscript 输出）
	Image        string
	Price        string
	Currency     string
	Availability string
	PublishedAt  *time.Time
	UpdatedAt    *time.Time
	FAQ          [][2]string
}

type seoEntityResolver func(path string) *seoEntity

// vaultSeoProvider 为 vault 模板站点（订订猫）生成 SPA 空壳的服务端 SEO 片段。
// 前台是 CSR：空壳本身 title 为空、无 meta，不执行 JS 的爬虫/AI 抓取拿不到信息。
// classic（充鸭鸭）已有 ya-proxy 注入层，保持原样不注入，避免双份 meta。
// 配置读自 site_config.seo / brand（zh-CN 为默认语言），60 秒缓存避免每请求查库。
func vaultSeoProvider(c *container.Container) func(path string) (string, string) {
	var mu sync.Mutex
	var cachedAt time.Time
	var cached map[string]interface{}
	resolve := newSeoEntityResolver(c)

	load := func() map[string]interface{} {
		mu.Lock()
		defer mu.Unlock()
		if cached != nil && time.Since(cachedAt) < time.Minute {
			return cached
		}
		if c == nil || c.SettingService == nil {
			return cached
		}
		value, err := c.SettingService.GetByKey(constants.SettingKeySiteConfig)
		if err != nil || value == nil {
			return cached
		}
		cached = value
		cachedAt = time.Now()
		return cached
	}

	return func(path string) (string, string) {
		cfg := load()
		if cfg == nil {
			return "", ""
		}
		if tpl, _ := cfg[constants.SettingFieldStorefrontTemplate].(string); tpl != constants.StorefrontTemplateVault {
			return "", ""
		}
		var entity *seoEntity
		if resolve != nil {
			entity = resolve(path)
		}
		return buildSeoSnippet(cfg, path, entity)
	}
}

// newSeoEntityResolver 按路由查商品/文章/分类，60 秒缓存（含未命中）。
func newSeoEntityResolver(c *container.Container) seoEntityResolver {
	if c == nil {
		return nil
	}
	var mu sync.Mutex
	cache := map[string]struct {
		at time.Time
		e  *seoEntity
	}{}
	return func(path string) *seoEntity {
		mu.Lock()
		if hit, ok := cache[path]; ok && time.Since(hit.at) < time.Minute {
			mu.Unlock()
			return hit.e
		}
		mu.Unlock()

		var e *seoEntity
		parts := strings.Split(strings.Trim(path, "/"), "/")
		if len(parts) == 2 {
			switch parts[0] {
			case "products":
				if c.ProductRepo != nil {
					if p, err := c.ProductRepo.GetBySlug(parts[1], true); err == nil && p != nil {
						e = &seoEntity{
							Kind:        "product",
							Title:       localizedMap(p.TitleJSON),
							Description: firstNonEmpty(localizedNested(p.SeoMetaJSON, "description"), plainText(localizedMap(p.DescriptionJSON), 160)),
							Body:        plainText(firstNonEmpty(localizedMap(p.ContentJSON), localizedMap(p.DescriptionJSON)), 2000),
							Price:       p.PriceAmount.StringFixed(2),
							Currency:    "CNY",
							UpdatedAt:   &p.UpdatedAt,
						}
						if len(p.Images) > 0 {
							e.Image = p.Images[0]
						}
						e.Availability = "https://schema.org/InStock"
						if p.FulfillmentType == "manual" && p.ManualStockTotal == 0 {
							e.Availability = "https://schema.org/OutOfStock"
						}
						delivery := "付款后自动交付"
						if p.FulfillmentType == "manual" {
							delivery = "付款后人工交付"
						}
						buy := "支持游客购买，无需注册登录"
						if p.PurchaseType == "member" {
							buy = "需要注册登录后购买"
						}
						e.FAQ = [][2]string{
							{e.Title + "多少钱？", "本站售价 ¥" + e.Price + "。"},
							{"下单后如何交付？", delivery + "，交付内容在订单页查看。"},
							{"需要注册账号吗？", buy + "。"},
						}
					}
				}
			case "blog":
				if c.ContentPostService != nil {
					if post, err := c.ContentPostService.GetPublicBySlug(context.Background(), parts[1]); err == nil && post != nil {
						e = &seoEntity{
							Kind:        "article",
							Title:       localizedMap(post.TitleJSON),
							Description: plainText(firstNonEmpty(localizedMap(post.SummaryJSON), localizedMap(post.ContentJSON)), 160),
							Body:        plainText(localizedMap(post.ContentJSON), 2000),
							Image:       post.Thumbnail,
							PublishedAt: post.PublishedAt,
						}
					}
				}
			case "categories":
				if c.CategoryRepo != nil {
					if cat, err := c.CategoryRepo.GetBySlug(parts[1]); err == nil && cat != nil && cat.IsActive {
						e = &seoEntity{Kind: "category", Title: localizedMap(cat.NameJSON)}
					}
				}
			}
		}
		mu.Lock()
		cache[path] = struct {
			at time.Time
			e  *seoEntity
		}{time.Now(), e}
		mu.Unlock()
		return e
	}
}

// faviconHeadLinks: 浏览器标签图标。空壳本身无 icon link 时浏览器回落
// /favicon.ico 或前端默认 /dj.svg（独角兽）；两站根路径图标文件由各自
// 前置代理（subforge-proxy / ya-proxy）按品牌图提供，这里只输出 link。
const faviconHeadLinks = `<link rel="icon" href="/favicon.ico" sizes="any">` +
	`<link rel="icon" type="image/png" sizes="32x32" href="/favicon-32x32.png">` +
	`<link rel="icon" type="image/png" sizes="16x16" href="/favicon-16x16.png">` +
	`<link rel="apple-touch-icon" sizes="180x180" href="/apple-touch-icon.png">` +
	`<link rel="manifest" href="/site.webmanifest">`

func buildSeoSnippet(cfg map[string]interface{}, path string, entity *seoEntity) (string, string) {
	brand, _ := cfg["brand"].(map[string]interface{})
	seo, _ := cfg["seo"].(map[string]interface{})
	siteName := strVal(brand["site_name"])
	siteURL := strings.TrimRight(strVal(brand["site_url"]), "/")
	title := localizedVal(seo["title"])
	desc := localizedVal(seo["description"])
	keywords := localizedVal(seo["keywords"])
	ogImage := firstNonEmpty(strVal(seo["default_og_image"]), strVal(seo["og_image"]))
	if title == "" {
		title = siteName
	}
	if title == "" {
		return "", ""
	}

	for _, p := range []string{"/me", "/cart", "/checkout", "/pay", "/orders", "/guest", "/auth", "/recharge-orders"} {
		if path == p || strings.HasPrefix(path, p+"/") {
			return "<title>" + html.EscapeString(title) + "</title>" + faviconHeadLinks +
				`<meta name="robots" content="noindex, nofollow">`, ""
		}
	}

	pageTitles := map[string]string{
		"/products": "全部商品",
		"/blog":     "博客",
		"/beginner": "新手模式 · 五步开通 ChatGPT Plus",
		"/reset":    "额度重置雷达 · ChatGPT/Codex 重置概率与 Gemini 刷新",
		"/notice":   "公告",
		"/about":    "关于我们",
	}
	pageTitle := title
	if t, ok := pageTitles[path]; ok && siteName != "" {
		pageTitle = t + " - " + siteName
	}
	if path == "/beginner" {
		desc = "第一次用 ChatGPT？" + siteName + "新手模式五步带你走完：装网络、查环境、备账号、登录、开通 Plus，零基础几分钟搞定。"
	}
	if path == "/reset" {
		desc = "ChatGPT / Codex 额度下一次全局重置大概什么时候来？未来 24/48 小时重置概率、官方信号与上次重置时间，附 Gemini 额度刷新规则说明。"
	}

	ogType := "website"
	if entity != nil && entity.Title != "" {
		pageTitle = entity.Title
		if entity.Kind == "product" && entity.Price != "" {
			pageTitle += " ¥" + entity.Price
		}
		if siteName != "" {
			pageTitle += " - " + siteName
		}
		if entity.Description != "" {
			desc = entity.Description
		} else if entity.Kind == "category" && siteName != "" {
			desc = siteName + " " + entity.Title + " 分类商品：价格实时更新，付款后自动交付，规则写在明处。"
		}
		if entity.Image != "" {
			ogImage = absoluteURL(siteURL, entity.Image)
		}
		if entity.Kind == "product" {
			ogType = "product"
		} else if entity.Kind == "article" {
			ogType = "article"
		}
	}

	canonical := ""
	if siteURL != "" {
		canonical = siteURL + path
	}

	var b strings.Builder
	b.WriteString("<title>" + html.EscapeString(pageTitle) + "</title>")
	b.WriteString(faviconHeadLinks)
	if desc != "" {
		b.WriteString(`<meta name="description" content="` + html.EscapeString(desc) + `">`)
	}
	if keywords != "" {
		b.WriteString(`<meta name="keywords" content="` + html.EscapeString(keywords) + `">`)
	}
	if canonical != "" {
		b.WriteString(`<link rel="canonical" href="` + html.EscapeString(canonical) + `">`)
	}
	b.WriteString(`<meta property="og:type" content="` + ogType + `">`)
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

	// JSON-LD
	var graphs []map[string]interface{}
	if path == "/" && siteURL != "" {
		graphs = append(graphs,
			map[string]interface{}{"@type": "WebSite", "name": siteName, "url": siteURL + "/", "description": desc},
			map[string]interface{}{"@type": "Organization", "name": siteName, "url": siteURL + "/", "logo": ogImage},
		)
	}
	if entity != nil && entity.Title != "" && canonical != "" {
		switch entity.Kind {
		case "product":
			ld := map[string]interface{}{
				"@type": "Product", "name": entity.Title, "description": desc, "url": canonical,
				"offers": map[string]interface{}{
					"@type": "Offer", "price": entity.Price, "priceCurrency": entity.Currency,
					"availability": entity.Availability, "url": canonical,
				},
			}
			if ogImage != "" {
				ld["image"] = ogImage
			}
			graphs = append(graphs, ld)
			if len(entity.FAQ) > 0 {
				items := make([]map[string]interface{}, 0, len(entity.FAQ))
				for _, qa := range entity.FAQ {
					items = append(items, map[string]interface{}{
						"@type": "Question", "name": qa[0],
						"acceptedAnswer": map[string]interface{}{"@type": "Answer", "text": qa[1]},
					})
				}
				graphs = append(graphs, map[string]interface{}{"@type": "FAQPage", "mainEntity": items})
			}
		case "article":
			ld := map[string]interface{}{
				"@type": "Article", "headline": entity.Title, "description": desc, "url": canonical,
				"author":    map[string]interface{}{"@type": "Organization", "name": siteName},
				"publisher": map[string]interface{}{"@type": "Organization", "name": siteName},
			}
			if ogImage != "" {
				ld["image"] = ogImage
			}
			if entity.PublishedAt != nil {
				ld["datePublished"] = entity.PublishedAt.Format(time.RFC3339)
			}
			graphs = append(graphs, ld)
		case "category":
			graphs = append(graphs, map[string]interface{}{
				"@type": "CollectionPage", "name": entity.Title, "description": desc, "url": canonical,
			})
		}
	}
	if len(graphs) > 0 {
		ld := map[string]interface{}{"@context": "https://schema.org", "@graph": graphs}
		if raw, err := json.Marshal(ld); err == nil {
			b.WriteString(`<script type="application/ld+json">` + string(raw) + `</script>`)
		}
	}

	// noscript 正文：给不执行 JS 的爬虫/AI 引用提供可读内容
	body := ""
	if entity != nil && entity.Title != "" {
		var nb strings.Builder
		nb.WriteString("<noscript><main><h1>" + html.EscapeString(entity.Title) + "</h1>")
		if entity.Kind == "product" && entity.Price != "" {
			nb.WriteString("<p>售价：¥" + html.EscapeString(entity.Price) + "</p>")
		}
		if desc != "" {
			nb.WriteString("<p>" + html.EscapeString(desc) + "</p>")
		}
		if entity.Body != "" && entity.Body != desc {
			nb.WriteString("<p>" + html.EscapeString(entity.Body) + "</p>")
		}
		for _, qa := range entity.FAQ {
			nb.WriteString("<h2>" + html.EscapeString(qa[0]) + "</h2><p>" + html.EscapeString(qa[1]) + "</p>")
		}
		if siteURL != "" {
			nb.WriteString(`<p><a href="` + html.EscapeString(siteURL) + `/">` + html.EscapeString(siteName) + `</a> · <a href="` + html.EscapeString(siteURL) + `/products">全部商品</a></p>`)
		}
		nb.WriteString("</main></noscript>")
		body = nb.String()
	}
	return b.String(), body
}

func absoluteURL(siteURL, u string) string {
	if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") || siteURL == "" {
		return u
	}
	return siteURL + "/" + strings.TrimPrefix(u, "/")
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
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

func localizedMap[M ~map[string]interface{}](m M) string {
	if m == nil {
		return ""
	}
	for _, lang := range []string{"zh-CN", "zh-TW", "en-US"} {
		if s := strVal(m[lang]); s != "" {
			return s
		}
	}
	return ""
}

func localizedNested[M ~map[string]interface{}](m M, key string) string {
	if m == nil {
		return ""
	}
	return localizedVal(m[key])
}

var (
	htmlTagRe = regexp.MustCompile(`<[^>]*>`)
	mdMarkRe  = regexp.MustCompile("[#>*`_~\\[\\]()!|-]+")
	spaceRe   = regexp.MustCompile(`\s+`)
)

// plainText 去 HTML/Markdown 标记并截断，供 description 与 noscript 摘要。
func plainText(s string, maxRunes int) string {
	s = htmlTagRe.ReplaceAllString(s, " ")
	s = mdMarkRe.ReplaceAllString(s, " ")
	s = spaceRe.ReplaceAllString(strings.TrimSpace(s), " ")
	r := []rune(s)
	if len(r) > maxRunes {
		s = string(r[:maxRunes]) + "…"
	}
	return s
}
