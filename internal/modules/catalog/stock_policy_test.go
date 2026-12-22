package catalog

import (
	"testing"

	"github.com/dujiao-next/internal/constants"
)

func TestStockPolicyStatusKeepsContextThresholdsExplicit(t *testing.T) {
	tests := []struct {
		name     string
		policy   StockPolicy
		quantity int64
		want     string
	}{
		{name: "storefront unlimited", policy: StorefrontStockPolicy(), quantity: -1, want: constants.ProductStockStatusUnlimited},
		{name: "storefront out", policy: StorefrontStockPolicy(), quantity: 0, want: constants.ProductStockStatusOutOfStock},
		{name: "storefront low boundary", policy: StorefrontStockPolicy(), quantity: 5, want: constants.ProductStockStatusLowStock},
		{name: "storefront in stock", policy: StorefrontStockPolicy(), quantity: 6, want: constants.ProductStockStatusInStock},
		{name: "upstream low boundary", policy: UpstreamStockPolicy(), quantity: 20, want: constants.ProductStockStatusLowStock},
		{name: "upstream in stock", policy: UpstreamStockPolicy(), quantity: 21, want: constants.ProductStockStatusInStock},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.policy.Status(test.quantity); got != test.want {
				t.Fatalf("Status(%d) want %q got %q", test.quantity, test.want, got)
			}
		})
	}
}

func TestStorefrontDisplayModesAndRanges(t *testing.T) {
	rangeDisplay := StorefrontStockPolicy().Display(constants.ProductStockDisplayRange, "", 42)
	if rangeDisplay.Mode != constants.ProductStockDisplayRange || rangeDisplay.Display != constants.ProductStockDisplayRange21To50 {
		t.Fatalf("range display mismatch: %#v", rangeDisplay)
	}
	if rangeDisplay.RangeMin == nil || *rangeDisplay.RangeMin != 21 || rangeDisplay.RangeMax == nil || *rangeDisplay.RangeMax != 50 {
		t.Fatalf("range bounds mismatch: %#v", rangeDisplay)
	}
	if !rangeDisplay.QuantityHidden {
		t.Fatal("range mode must hide exact quantity")
	}

	statusDisplay := StorefrontStockPolicy().Display(constants.ProductStockDisplayStatus, "", 5)
	if statusDisplay.Display != constants.ProductStockStatusLowStock || !statusDisplay.QuantityHidden {
		t.Fatalf("status display mismatch: %#v", statusDisplay)
	}

	hiddenDisplay := StorefrontStockPolicy().Display(constants.ProductStockDisplayHidden, "", 6)
	if hiddenDisplay.Display != constants.ProductStockDisplayHidden || !hiddenDisplay.QuantityHidden {
		t.Fatalf("hidden display mismatch: %#v", hiddenDisplay)
	}

	exactDisplay := StorefrontStockPolicy().Display(constants.ProductStockDisplayExact, "", 6)
	if exactDisplay.Display != constants.ProductStockDisplayExact || exactDisplay.QuantityHidden {
		t.Fatalf("exact display mismatch: %#v", exactDisplay)
	}
}

func TestCappedDisplayScarcityTiers(t *testing.T) {
	// 主推 Plus 封顶个位数，真实大库存不外露；展示数按 slug 伪随机落在 3-6 且稳定
	plus := StorefrontStockPolicy().DisplayForSlug(constants.ProductStockDisplayCapped, "", 2150, "chatgpt-plus-ph-cdk")
	if plus.Display != constants.ProductStockDisplayCapped || !plus.QuantityHidden {
		t.Fatalf("capped display mismatch: %#v", plus)
	}
	if plus.DisplayCount == nil || *plus.DisplayCount < 3 || *plus.DisplayCount > 6 {
		t.Fatalf("plus capped count want 3-6 got %#v", plus.DisplayCount)
	}
	again := StorefrontStockPolicy().DisplayForSlug(constants.ProductStockDisplayCapped, "", 2150, "chatgpt-plus-ph-cdk")
	if again.DisplayCount == nil || *again.DisplayCount != *plus.DisplayCount {
		t.Fatalf("capped count must be stable per slug: %#v vs %#v", plus.DisplayCount, again.DisplayCount)
	}
	if plus.Status != constants.ProductStockStatusInStock {
		t.Fatalf("plus status want in_stock got %q", plus.Status)
	}

	// 接码档位 9-15，不同 slug 展示数应有差异（避免全站整齐划一）
	sms := StorefrontStockPolicy().DisplayForSlug(constants.ProductStockDisplayCapped, "", 50, "sms-openai-us")
	if sms.DisplayCount == nil || *sms.DisplayCount < 9 || *sms.DisplayCount > 15 {
		t.Fatalf("sms capped count want 9-15 got %#v", sms.DisplayCount)
	}
	seen := map[int]bool{}
	for _, slug := range []string{"apple-id-us-aged-account", "apple-id-hk-aged-account", "apple-id-tw-aged-account", "apple-id-jp-aged-account", "apple-id-uk-aged-account", "gmail-aged-2020-2023-2fa", "telegram-us-aged-3y-2fa", "claude-pro-official-cdk"} {
		count := ScarcityDisplayCount(slug)
		if count < 6 || count > 12 {
			t.Fatalf("default capped count for %s want 6-12 got %d", slug, count)
		}
		seen[count] = true
	}
	if len(seen) < 3 {
		t.Fatalf("capped counts too uniform across slugs: %v", seen)
	}

	// 真实库存低于封顶时按真实数，并保留低库存状态
	low := StorefrontStockPolicy().DisplayForSlug(constants.ProductStockDisplayCapped, "", 3, "chatgpt-plus-ph-cdk")
	if low.DisplayCount == nil || *low.DisplayCount != 3 || low.Status != constants.ProductStockStatusLowStock {
		t.Fatalf("low capped mismatch: %#v", low)
	}

	// 缺货仍正确售罄
	out := StorefrontStockPolicy().DisplayForSlug(constants.ProductStockDisplayCapped, "", 0, "chatgpt-plus-ph-cdk")
	if out.Status != constants.ProductStockStatusOutOfStock || out.DisplayCount == nil || *out.DisplayCount != 0 {
		t.Fatalf("out capped mismatch: %#v", out)
	}

	// 无限库存不给展示数
	unlimited := StorefrontStockPolicy().DisplayForSlug(constants.ProductStockDisplayCapped, "", -1, "basic-network-setup")
	if unlimited.Status != constants.ProductStockStatusUnlimited || unlimited.DisplayCount != nil {
		t.Fatalf("unlimited capped mismatch: %#v", unlimited)
	}

	if got := NormalizeStockDisplayMode(constants.ProductStockDisplayCapped); got != constants.ProductStockDisplayCapped {
		t.Fatalf("normalize capped want capped got %q", got)
	}
	if got := MaskStockInt(constants.ProductStockDisplayCapped, 2150); got != 1 {
		t.Fatalf("masked capped stock want 1 got %d", got)
	}
}

func TestStockQuantityAndMasking(t *testing.T) {
	if got := StockQuantity(constants.FulfillmentTypeAuto, 9, 4); got != 9 {
		t.Fatalf("auto quantity want 9 got %d", got)
	}
	if got := StockQuantity(constants.FulfillmentTypeManual, 9, 4); got != 4 {
		t.Fatalf("manual quantity want 4 got %d", got)
	}
	if got := MaskStockInt(constants.ProductStockDisplayStatus, 42); got != 1 {
		t.Fatalf("masked positive stock want 1 got %d", got)
	}
	if got := MaskStockInt(constants.ProductStockDisplayStatus, constants.ManualStockUnlimited); got != constants.ManualStockUnlimited {
		t.Fatalf("masked unlimited stock want %d got %d", constants.ManualStockUnlimited, got)
	}
	if got := MaskStockInt64(constants.ProductStockDisplayRange, 42); got != 1 {
		t.Fatalf("masked int64 stock want 1 got %d", got)
	}
	if got := MaskSoldCount(constants.ProductStockDisplayHidden, 17); got != 0 {
		t.Fatalf("masked sold count want 0 got %d", got)
	}
}
