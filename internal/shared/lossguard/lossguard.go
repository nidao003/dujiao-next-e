// Package lossguard 亏损护栏：实付扣除成本、返利/分成、通道费后，
// 利润低于阈值即拦截自动交付/采购，转人工（告知没货、退款由管理员确认）。
//
// 阈值默认 max(¥1.00, 实付 3%)：覆盖汇率/费率小幅波动与售后损耗，
// 又不误拦正常薄利单（如 Plus 叠满优惠后约 ¥8 利润仍放行）。
// 环境变量可调（两站各自配置、互不影响）：
//
//	LOSS_GUARD_ENABLED            默认 true，false 关闭
//	LOSS_GUARD_MIN_PROFIT_AMOUNT  默认 1（元）
//	LOSS_GUARD_MIN_PROFIT_PERCENT 默认 3（%）
//	LOSS_GUARD_FEE_PERCENT        默认 0.6（通道费预估 %，支付宝口径；
//	                              付款后有实际商家承担手续费快照时取较大者）
package lossguard

import (
	"os"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

type Config struct {
	Enabled          bool
	MinProfitAmount  decimal.Decimal
	MinProfitPercent decimal.Decimal
	FeePercent       decimal.Decimal
}

func DefaultConfig() Config {
	return Config{
		Enabled:          true,
		MinProfitAmount:  decimal.NewFromInt(1),
		MinProfitPercent: decimal.NewFromInt(3),
		FeePercent:       decimal.NewFromFloat(0.6),
	}
}

func FromEnv() Config {
	cfg := DefaultConfig()
	if v := strings.TrimSpace(os.Getenv("LOSS_GUARD_ENABLED")); v != "" {
		cfg.Enabled = v != "false" && v != "0" && !strings.EqualFold(v, "off")
	}
	cfg.MinProfitAmount = envDecimal("LOSS_GUARD_MIN_PROFIT_AMOUNT", cfg.MinProfitAmount)
	cfg.MinProfitPercent = envDecimal("LOSS_GUARD_MIN_PROFIT_PERCENT", cfg.MinProfitPercent)
	cfg.FeePercent = envDecimal("LOSS_GUARD_FEE_PERCENT", cfg.FeePercent)
	return cfg
}

func envDecimal(key string, fallback decimal.Decimal) decimal.Decimal {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	if _, err := strconv.ParseFloat(v, 64); err != nil {
		return fallback
	}
	d, err := decimal.NewFromString(v)
	if err != nil || d.IsNegative() {
		return fallback
	}
	return d
}

// FeeEstimate 按预估费率算通道费。
func (c Config) FeeEstimate(paid decimal.Decimal) decimal.Decimal {
	if paid.LessThanOrEqual(decimal.Zero) || c.FeePercent.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero
	}
	return paid.Mul(c.FeePercent).Div(decimal.NewFromInt(100)).Round(2)
}

type Result struct {
	Paid       decimal.Decimal
	Cost       decimal.Decimal
	Commission decimal.Decimal
	Fee        decimal.Decimal
	Profit     decimal.Decimal
	Threshold  decimal.Decimal
	Blocked    bool
}

// Evaluate 计算利润并判断是否拦截。成本未知（<=0）时不拦截：
// 无成本口径的商品（人工服务等）不能凭空判亏，靠定价纪律。
func (c Config) Evaluate(paid, cost, commission, fee decimal.Decimal) Result {
	profit := paid.Sub(cost).Sub(commission).Sub(fee).Round(2)
	threshold := c.MinProfitAmount
	if pct := paid.Mul(c.MinProfitPercent).Div(decimal.NewFromInt(100)).Round(2); pct.GreaterThan(threshold) {
		threshold = pct
	}
	res := Result{
		Paid: paid.Round(2), Cost: cost.Round(2), Commission: commission.Round(2),
		Fee: fee.Round(2), Profit: profit, Threshold: threshold.Round(2),
	}
	if c.Enabled && cost.GreaterThan(decimal.Zero) && profit.LessThan(threshold) {
		res.Blocked = true
	}
	return res
}
