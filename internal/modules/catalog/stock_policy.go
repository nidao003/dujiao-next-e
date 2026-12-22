package catalog

import (
	"hash/fnv"
	"strings"

	"github.com/dujiao-next/internal/constants"
)

const (
	StorefrontLowStockThreshold int64 = 5
	UpstreamLowStockThreshold   int64 = 20
)

// StockPolicy 描述特定消费上下文如何把可用数量映射为库存状态。
// Public 与 Channel 属于店面消费上下文；Upstream API 保留更宽的低库存预警窗口。
type StockPolicy struct {
	LowStockThreshold int64
}

// StorefrontStockPolicy 返回 Public/Channel 使用的库存策略值。
func StorefrontStockPolicy() StockPolicy {
	return StockPolicy{LowStockThreshold: StorefrontLowStockThreshold}
}

// UpstreamStockPolicy 返回 Upstream API 使用的库存策略值。
func UpstreamStockPolicy() StockPolicy {
	return StockPolicy{LowStockThreshold: UpstreamLowStockThreshold}
}

// Status 根据可用数量计算库存状态。负数表示无限库存。
func (policy StockPolicy) Status(quantity int64) string {
	threshold := policy.LowStockThreshold
	if threshold < 0 {
		threshold = 0
	}
	switch {
	case quantity < 0:
		return constants.ProductStockStatusUnlimited
	case quantity == 0:
		return constants.ProductStockStatusOutOfStock
	case quantity <= threshold:
		return constants.ProductStockStatusLowStock
	default:
		return constants.ProductStockStatusInStock
	}
}

// NormalizeStatus 优先保留调用方已经解析出的有效状态；负库存始终归一为无限库存。
func (policy StockPolicy) NormalizeStatus(status string, quantity int64) string {
	if quantity < 0 {
		return constants.ProductStockStatusUnlimited
	}
	switch strings.TrimSpace(status) {
	case constants.ProductStockStatusUnlimited:
		return constants.ProductStockStatusUnlimited
	case constants.ProductStockStatusOutOfStock:
		return constants.ProductStockStatusOutOfStock
	case constants.ProductStockStatusLowStock:
		return constants.ProductStockStatusLowStock
	case constants.ProductStockStatusInStock:
		return constants.ProductStockStatusInStock
	default:
		return policy.Status(quantity)
	}
}

// StockDisplay 是跨 Public/Channel 共用的库存展示决策。
type StockDisplay struct {
	Mode           string
	Status         string
	Display        string
	RangeMin       *int
	RangeMax       *int
	DisplayCount   *int
	QuantityHidden bool
}

// ScarcityDisplayCap 返回 capped 模式下按商品热度分档的展示封顶数。
// 主推款更稀缺（个位数），常规款十几件；真实库存低于封顶时按真实数显示。
func ScarcityDisplayCap(slug string) int {
	switch strings.TrimSpace(slug) {
	case "chatgpt-plus-ph-cdk":
		return 6
	case "chatgpt-go-id", "claude-pro", "grok-plus-cdk", "codex-credits":
		return 9
	case "gemini-pro-5tb", "grok-premium-cdk":
		return 12
	default:
		if strings.HasPrefix(strings.TrimSpace(slug), "sms-") {
			return 15
		}
		return 12
	}
}

// ScarcityDisplayCount 返回 capped 模式下按 slug 确定性伪随机的展示数。
// 同一商品每次刷新数字稳定，不同商品落在封顶区间内不同位置，避免全站整齐划一
// 的 12/15 件显得虚假。区间下限为 max(3, cap-6)：Plus 3-6、九件档 3-9、
// 常规 6-12、接码 9-15。slug 为空时回退封顶数（旧调用兼容）。
func ScarcityDisplayCount(slug string) int {
	capCount := ScarcityDisplayCap(slug)
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return capCount
	}
	low := capCount - 6
	if low < 3 {
		low = 3
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(slug))
	return low + int(h.Sum32()%uint32(capCount-low+1))
}

// Display 根据展示模式、库存状态和真实数量构建展示元数据。
func (policy StockPolicy) Display(mode, status string, quantity int64) StockDisplay {
	return policy.DisplayForSlug(mode, status, quantity, "")
}

// DisplayForSlug 与 Display 相同，capped 模式按 slug 热度分档封顶展示数。
// 真实数量不外露：QuantityHidden 为 true，公开字段只带封顶后的 DisplayCount。
func (policy StockPolicy) DisplayForSlug(mode, status string, quantity int64, slug string) StockDisplay {
	normalizedMode := NormalizeStockDisplayMode(mode)
	normalizedStatus := policy.NormalizeStatus(status, quantity)
	view := StockDisplay{
		Mode:           normalizedMode,
		Status:         normalizedStatus,
		Display:        normalizedStatus,
		QuantityHidden: normalizedMode != constants.ProductStockDisplayExact,
	}

	switch normalizedMode {
	case constants.ProductStockDisplayRange:
		if normalizedStatus == constants.ProductStockStatusInStock || normalizedStatus == constants.ProductStockStatusLowStock {
			view.Display, view.RangeMin, view.RangeMax = StockRange(quantity)
		}
	case constants.ProductStockDisplayHidden:
		if normalizedStatus == constants.ProductStockStatusInStock || normalizedStatus == constants.ProductStockStatusLowStock {
			view.Display = constants.ProductStockDisplayHidden
		}
	case constants.ProductStockDisplayCapped:
		view.Display = constants.ProductStockDisplayCapped
		if normalizedStatus != constants.ProductStockStatusUnlimited {
			count := int(quantity)
			if count < 0 {
				count = 0
			}
			if display := ScarcityDisplayCount(slug); count > display {
				count = display
			}
			view.DisplayCount = &count
		}
	case constants.ProductStockDisplayExact:
		view.Display = constants.ProductStockDisplayExact
	}
	return view
}

// NormalizeStockDisplayMode 把未知展示模式回退为精确库存。
func NormalizeStockDisplayMode(raw string) string {
	switch strings.TrimSpace(raw) {
	case constants.ProductStockDisplayStatus:
		return constants.ProductStockDisplayStatus
	case constants.ProductStockDisplayRange:
		return constants.ProductStockDisplayRange
	case constants.ProductStockDisplayHidden:
		return constants.ProductStockDisplayHidden
	case constants.ProductStockDisplayCapped:
		return constants.ProductStockDisplayCapped
	default:
		return constants.ProductStockDisplayExact
	}
}

// StockRange 把正库存映射到稳定的公开区间。
func StockRange(quantity int64) (string, *int, *int) {
	switch {
	case quantity <= 5:
		min, max := 1, 5
		return constants.ProductStockDisplayRange1To5, &min, &max
	case quantity <= 20:
		min, max := 6, 20
		return constants.ProductStockDisplayRange6To20, &min, &max
	case quantity <= 50:
		min, max := 21, 50
		return constants.ProductStockDisplayRange21To50, &min, &max
	case quantity <= 100:
		min, max := 51, 100
		return constants.ProductStockDisplayRange51To100, &min, &max
	default:
		min := 100
		return constants.ProductStockDisplayRange100Plus, &min, nil
	}
}

// StockQuantity 按交付类型选择已经计算完成的可用库存。
func StockQuantity(fulfillmentType string, autoStockAvailable int64, manualStockAvailable int) int64 {
	if strings.TrimSpace(fulfillmentType) == constants.FulfillmentTypeAuto {
		return autoStockAvailable
	}
	return int64(manualStockAvailable)
}

// MaskStockInt 在非精确展示模式中隐藏真实库存数量，同时保留售罄/有货/无限语义。
func MaskStockInt(mode string, value int) int {
	if NormalizeStockDisplayMode(mode) == constants.ProductStockDisplayExact {
		return value
	}
	switch {
	case value == constants.ManualStockUnlimited:
		return constants.ManualStockUnlimited
	case value <= 0:
		return 0
	default:
		return 1
	}
}

// MaskStockInt64 是 int64 库存的隐藏版本。
func MaskStockInt64(mode string, value int64) int64 {
	if NormalizeStockDisplayMode(mode) == constants.ProductStockDisplayExact {
		return value
	}
	switch {
	case value == int64(constants.ManualStockUnlimited):
		return int64(constants.ManualStockUnlimited)
	case value <= 0:
		return 0
	default:
		return 1
	}
}

// MaskSoldCount 避免非精确库存模式通过已售数量反推出真实库存。
func MaskSoldCount(mode string, value int) int {
	if NormalizeStockDisplayMode(mode) == constants.ProductStockDisplayExact {
		return value
	}
	return 0
}
