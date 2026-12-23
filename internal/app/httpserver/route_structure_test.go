package httpserver

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestSetupRouterDelegatesRouteDomains(t *testing.T) {
	routerDirectory := currentRouterDirectory(t)
	source := readRouterSource(t, filepath.Join(routerDirectory, "router.go"))

	for _, registration := range []string{
		"registerStorefrontRoutes(",
		"registerUpstreamRoutes(",
		"registerChannelRoutes(",
		"registerPaymentCallbackRoutes(",
		"registerAdminRoutes(",
	} {
		if !strings.Contains(source, registration) {
			t.Errorf("SetupRouter must delegate through %s", registration)
		}
	}

	for _, inlineGroup := range []string{
		`apiV1.Group("/upstream")`,
		`apiV1.Group("/channel")`,
		`apiV1.Group("/admin")`,
	} {
		if strings.Contains(source, inlineGroup) {
			t.Errorf("router.go must not retain inline domain group %s", inlineGroup)
		}
	}
}

func TestRouteDomainFilesPreserveTrustBoundaries(t *testing.T) {
	routerDirectory := currentRouterDirectory(t)
	tests := []struct {
		file     string
		required []string
	}{
		{
			file: "routes_storefront.go",
			required: []string{
				`storefront.Use(middleware.ResellerTenantMiddleware(`,
				`producthttp.RegisterPublicRoutes(public, publicCatalogHandler)`,
				`categoryhttp.RegisterPublicRoutes(public, publicCategoryHandler)`,
				`contenttransport.RegisterPublicRoutes(public, publicContentHandler)`,
				`captchatransport.RegisterPublicRoutes(public,`,
				`affiliatetransport.RegisterPublicRoutes(public, affiliateHandler)`,
				`affiliateUser := user.Group("", middleware.RequireMainTenant("error.affiliate_not_supported_on_reseller_site"))`,
				`affiliatetransport.RegisterUserRoutes(affiliateUser, affiliateHandler)`,
				`user.Use(middleware.UserJWTAuthMiddleware(`,
				`resellerConsole.Use(middleware.RequireMainTenantForResellerConsole())`,
				`resellertransport.RegisterUserConsoleRoutes(resellerConsole, userResellerHandler)`,
				`resellertransport.RegisterUserProductSettingRoutes(resellerConsole, userResellerProductSettingHandler)`,
				`resellertransport.RegisterUserFinanceRoutes(resellerConsole, userResellerFinanceHandler)`,
				`resellertransport.RegisterUserOrderRoutes(resellerConsole, userResellerOrderHandler)`,
				`apicredentialtransport.RegisterUserRoutes(user, userApiCredentialHandler)`,
				`auditlogtransport.RegisterUserRoutes(user, userAuditLogHandler)`,
				`giftcardtransport.RegisterUserRoutes(giftCardRedeem, userGiftCardHandler)`,
				`wallettransport.RegisterUserRoutes(user, userWalletHandler)`,
				`memberleveltransport.RegisterUserRoutes(user, userMemberLevelHandler)`,
				`userauthtransport.RegisterUserProfileRoutes(user, userProfileHandler)`,
				`userauthtransport.RegisterUserEmailRoutes(user, userEmailHandler)`,
				`userauthtransport.RegisterUserVerifyAuthRoutes(auth, userVerifyHandler, authRateLimit)`,
				`userauthtransport.RegisterUserRegisterAuthRoutes(auth, userLoginHandler, authRateLimit)`,
				`userauthtransport.RegisterUserLoginAuthRoutes(auth, userLoginHandler, middleware.RateLimitMiddleware(redisClient, loginRule, middleware.KeyByIPAndJSONField("email")))`,
				`userauthtransport.RegisterUser2FAAuthRoutes(auth, user2FAHandler, middleware.RateLimitMiddleware(redisClient, loginRule, middleware.KeyByIP))`,
				`userauthtransport.RegisterUser2FARoutes(user, user2FAHandler)`,
				`userauthtransport.RegisterUserTelegramAuthRoutes(auth, userTelegramHandler, middleware.RateLimitMiddleware(redisClient, loginRule, middleware.KeyByIP))`,
				`userauthtransport.RegisterUserTelegramRoutes(user, userTelegramHandler)`,
				`userauthtransport.RegisterUserTelegramOIDCAuthRoutes(auth, userTelegramOIDCHandler, middleware.RateLimitMiddleware(redisClient, loginRule, middleware.KeyByIP))`,
				`userauthtransport.RegisterUserTelegramOIDCRoutes(user, userTelegramOIDCHandler)`,
				`userauthtransport.RegisterUserGoogleAuthRoutes(auth, userGoogleHandler, middleware.RateLimitMiddleware(redisClient, loginRule, middleware.KeyByIP))`,
				`userauthtransport.RegisterUserInviteAuthRoutes(auth, userInviteHandler, middleware.RateLimitMiddleware(redisClient, loginRule, middleware.KeyByIP))`,
				`userauthtransport.RegisterUserGoogleRoutes(`,
				`middleware.RateLimitMiddleware(redisClient, loginRule, middleware.KeyByUserIDAndIP)`,
				`userauthtransport.RegisterUserPasswordAuthRoutes(auth, userPasswordHandler, authRateLimit)`,
				`userauthtransport.RegisterUserPasswordRoutes(user, userPasswordHandler)`,
				`memberleveltransport.RegisterPublicRoutes(public, publicMemberLevelHandler)`,
				`publicconfigtransport.RegisterPublicRoutes(public, publicConfigHandler)`,
				`carttransport.RegisterUserRoutes(user, userCartHandler)`,
				`ordertransport.RegisterUserReadRoutes(user, userOrderHandler)`,
				`ordertransport.RegisterUserCancelRoute(user, userOrderHandler)`,
				`ordertransport.RegisterUserPreviewRoute(user, orderPreviewHandler)`,
				`ordertransport.RegisterUserCreateRoute(user, orderCreateHandler)`,
				`ordertransport.RegisterUserCreateAndPayRoute(user, orderCreateHandler)`,
				`ordertransport.RegisterUserPaymentChannelsRoute(user, userOrderHandler)`,
				`ordertransport.RegisterGuestReadRoutes(guestRead, guestOrderHandler)`,
				`guestRead.Use(middleware.RateLimitMiddleware(redisClient, guestReadRule, middleware.KeyByIP))`,
				`ordertransport.RegisterGuestPreviewRoute(guestRead, orderPreviewHandler)`,
				`ordertransport.RegisterGuestCreateRoute(guestWrite, orderCreateHandler)`,
				`ordertransport.RegisterGuestCreateAndPayRoute(guestWrite, orderCreateHandler)`,
				`guestWrite.Use(middleware.RateLimitMiddleware(redisClient, guestWriteRule, middleware.KeyByIP))`,
				`paymenttransport.RegisterGuestWriteRoutes(guestWrite, paymentWriteHandler)`,
				`paymenttransport.RegisterGuestLatestRoute(guestRead, paymentLatestHandler)`,
				`paymenttransport.RegisterUserWriteRoutes(user, paymentWriteHandler)`,
				`paymenttransport.RegisterUserLatestRoute(user, paymentLatestHandler)`,
				`paymenttransport.RegisterWebhookRoutes(callbacks, webhookHandler)`,
			},
		},
		{
			file: "routes_upstream.go",
			required: []string{
				`upstreamAPI.Use(middleware.RateLimitMiddleware(`,
				`upstreamAPI.Use(middleware.UpstreamAPIAuthMiddleware(`,
				`apiV1.POST("/upstream/callback",`,
			},
		},
		{
			file: "routes_channel.go",
			required: []string{
				`channelAPI.Use(middleware.ChannelAPIAuthMiddleware(`,
				`telegramtransport.RegisterChannelBotRoutes(channelAPI, channelTelegramBotHandler)`,
				`affiliatetransport.RegisterChannelRoutes(channelAPI, channelAffiliateHandler)`,
				`memberleveltransport.RegisterChannelRoutes(channelAPI, channelMemberLevelHandler)`,
				`wallettransport.RegisterChannelRoutes(channelAPI, channelWalletHandler)`,
				`giftcardtransport.RegisterChannelRoutes(channelAPI, channelGiftCardHandler)`,
			},
		},
		{
			file: "routes_admin.go",
			required: []string{
				`adminauthtransport.RegisterAdminLoginAuthRoutes(admin, adminLoginHandler, middleware.RateLimitMiddleware(redisClient, adminLoginRule, middleware.KeyByIP))`,
				`adminauthtransport.RegisterAdmin2FAAuthRoutes(admin, admin2FAHandler, middleware.RateLimitMiddleware(redisClient, adminLoginRule, middleware.KeyByIP))`,
				`adminauthtransport.RegisterAdminPasswordRoutes(authorized, adminLoginHandler)`,
				`adminauthtransport.RegisterAdmin2FARoutes(authorized, admin2FAHandler)`,
				`adminauthtransport.RegisterAdminUser2FARoutes(authorized, adminUser2FAHandler)`,
				`adminusertransport.RegisterAdminRoutes(authorized, adminUserHandler)`,
				`adminauthztransport.RegisterAdminRoutes(authorized, adminAuthzHandler)`,
				`ordertransport.RegisterAdminRoutes(authorized, adminOrderHandler)`,
				`ordertransport.RegisterAdminRefundWriteRoutes(authorized, adminOrderRefundHandler)`,
				`ordertransport.RegisterAdminRefundRoutes(authorized, adminOrderRefundHandler)`,
				`fulfillmenttransport.RegisterAdminRoutes(authorized, adminFulfillmentHandler)`,
				`authorized := admin.Use(middleware.JWTAuthMiddleware(`,
				`paymentProtected := admin.Group("", middleware.PaymentComplianceRequired(`,
				`compliancetransport.RegisterAdminRoutes(authorized,`,
				`systemtransport.RegisterAdminRoutes(authorized,`,
				`adproxytransport.RegisterAdminRoutes(authorized,`,
				`contenttransport.RegisterAdminRoutes(authorized, adminContentHandler)`,
				`dashboardtransport.RegisterAdminRoutes(authorized, adminDashboardHandler)`,
				`memberleveltransport.RegisterAdminRoutes(authorized, adminMemberLevelHandler)`,
				`apicredentialtransport.RegisterAdminRoutes(authorized, adminApiCredentialHandler)`,
				`auditlogtransport.RegisterAdminRoutes(authorized, adminAuditLogHandler)`,
				`cardsecrettransport.RegisterAdminRoutes(authorized, adminCardSecretHandler)`,
				`giftcardtransport.RegisterAdminRoutes(authorized, adminGiftCardHandler)`,
				`settingstransport.RegisterAdminRoutes(authorized, adminSettingsHandler)`,
				`settingstransport.RegisterAdminSMTPRoutes(authorized,`,
				`settingstransport.RegisterAdminCaptchaRoutes(authorized,`,
				`settingstransport.RegisterAdminTelegramAuthRoutes(authorized,`,
				`settingstransport.RegisterAdminGoogleAuthRoutes(authorized,`,
				`settingstransport.RegisterAdminOrderEmailTemplateRoutes(authorized,`,
				`settingstransport.RegisterAdminAffiliateRoutes(authorized,`,
				`settingstransport.RegisterAdminTelegramBotRoutes(authorized,`,
				`uploadtransport.RegisterAdminRoutes(authorized,`,
				`broadcasthttp.RegisterAdminRoutes(authorized,`,
				`channelclienthttp.RegisterAdminRoutes(authorized,`,
				`siteconnectiontransport.RegisterAdminRoutes(authorized,`,
				`affiliatetransport.RegisterAdminRoutes(authorized, adminAffiliateHandler)`,
				`affiliatetransport.RegisterAdminFinanceRoutes(paymentProtected, adminAffiliateHandler)`,
				`producthttp.RegisterAdminRoutes(authorized, adminCatalogProductHandler)`,
				`categoryhttp.RegisterAdminRoutes(authorized, adminCatalogCategoryHandler)`,
				`mappinghttp.RegisterAdminRoutes(authorized, adminCatalogProductMappingHandler)`,
				`coupontransport.RegisterAdminRoutes(authorized, adminCouponHandler)`,
				`promotiontransport.RegisterAdminRoutes(authorized, adminPromotionHandler)`,
				`notificationtransport.RegisterAdminRoutes(authorized, adminNotificationHandler)`,
				`procurementtransport.RegisterAdminRoutes(authorized, adminProcurementHandler)`,
				`resellertransport.RegisterOperationsOverviewRoutes(authorized, adminResellerOperationsHandler)`,
				`resellertransport.RegisterManagementRoutes(authorized, adminResellerManagementHandler)`,
				`resellertransport.RegisterProfileDetailRoutes(authorized, adminResellerProfileDetailHandler)`,
				`resellertransport.RegisterSiteConfigRoutes(authorized, adminResellerSiteConfigHandler)`,
				`resellertransport.RegisterProductSettingRoutes(authorized, adminResellerProductSettingHandler)`,
				`resellertransport.RegisterOperationsFinanceRoutes(paymentProtected, adminResellerOperationsHandler)`,
				`resellertransport.RegisterFinanceRoutes(paymentProtected, adminResellerFinanceHandler)`,
				`paymenttransport.RegisterAdminChannelRoutes(paymentProtected, adminPaymentChannelHandler)`,
				`paymenttransport.RegisterAdminRoutes(paymentProtected, adminPaymentHandler)`,
				`wallettransport.RegisterAdminRoutes(paymentProtected, adminWalletHandler)`,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.file, func(t *testing.T) {
			source := readRouterSource(t, filepath.Join(routerDirectory, test.file))
			for _, required := range test.required {
				if !strings.Contains(source, required) {
					t.Errorf("%s must preserve trust-boundary statement %q", test.file, required)
				}
			}
		})
	}
}

func currentRouterDirectory(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve router test filename")
	}
	return filepath.Dir(thisFile)
}

func readRouterSource(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read router source %s: %v", path, err)
	}
	return string(raw)
}

func seoTestCfg() map[string]interface{} {
	return map[string]interface{}{
		"brand": map[string]interface{}{"site_name": "订订猫", "site_url": "https://sub.example.com"},
		"seo": map[string]interface{}{
			"title":       map[string]interface{}{"zh-CN": "订订猫 · AI 订阅小店"},
			"description": map[string]interface{}{"zh-CN": "站点通用描述"},
		},
	}
}

func TestBuildSeoSnippetProduct(t *testing.T) {
	head, body := buildSeoSnippet(seoTestCfg(), "/products/chatgpt-plus-ph-cdk", &seoEntity{
		Kind: "product", Title: "ChatGPT Plus 菲区卡充", Description: "菲区 Plus 订阅，自动交付",
		Body: "正文摘要", Price: "136.00", Currency: "CNY",
		Availability: "https://schema.org/InStock",
		FAQ:          [][2]string{{"多少钱？", "售价 ¥136.00。"}},
	})
	for _, want := range []string{
		"<title>ChatGPT Plus 菲区卡充 ¥136.00 - 订订猫</title>",
		`property="og:type" content="product"`,
		`"@type":"Product"`, `"price":"136.00"`, `"@type":"FAQPage"`,
		`rel="canonical" href="https://sub.example.com/products/chatgpt-plus-ph-cdk"`,
		`rel="icon" href="/favicon.ico"`, `rel="apple-touch-icon"`, `rel="manifest" href="/site.webmanifest"`,
	} {
		if !strings.Contains(head, want) {
			t.Errorf("head missing %q\n%s", want, head)
		}
	}
	if !strings.Contains(body, "<noscript>") || !strings.Contains(body, "售价：¥136.00") {
		t.Errorf("body missing noscript price: %s", body)
	}
}

func TestBuildSeoSnippetArticle(t *testing.T) {
	pub := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	head, body := buildSeoSnippet(seoTestCfg(), "/blog/hello", &seoEntity{
		Kind: "article", Title: "开通指南", Description: "摘要", Body: "正文", PublishedAt: &pub,
	})
	if !strings.Contains(head, `"@type":"Article"`) || !strings.Contains(head, "2026-12-20T10:00:00Z") {
		t.Errorf("article ld missing: %s", head)
	}
	if !strings.Contains(body, "<h1>开通指南</h1>") {
		t.Errorf("body missing h1: %s", body)
	}
}

func TestBuildSeoSnippetPrivateNoindex(t *testing.T) {
	head, body := buildSeoSnippet(seoTestCfg(), "/checkout", nil)
	if !strings.Contains(head, "noindex") || !strings.Contains(head, `rel="icon" href="/favicon.ico"`) || body != "" {
		t.Errorf("private path should noindex without body: %s %q", head, body)
	}
}

func TestPlainTextStripsMarkup(t *testing.T) {
	got := plainText("# 标题 <b>加粗</b> [链接](https://x.example)", 100)
	if strings.Contains(got, "<") || strings.Contains(got, "#") {
		t.Errorf("markup not stripped: %q", got)
	}
}
