package lossguard

import (
	"testing"

	"github.com/shopspring/decimal"
)

func d(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func TestEvaluate(t *testing.T) {
	cfg := DefaultConfig()
	cases := []struct {
		name                        string
		paid, cost, commission, fee string
		blocked                     bool
	}{
		// Plus 叠满：136*0.94-5=122.84，成本108，返利5%=6.14，费0.6%=0.74，利润7.96 放行
		{"plus stacked ok", "122.84", "108", "6.14", "0.74", false},
		{"loss blocked", "100", "108", "0", "0.60", true},
		{"thin profit blocked", "110", "108", "0", "0.66", true},  // 利润1.34 < 3.30
		{"small item ok", "2.90", "0.17", "0.29", "0.02", false},  // 利润2.42 > 1
		{"small thin blocked", "3.90", "3.50", "0", "0.02", true}, // 利润0.38 < 1
		{"unknown cost passes", "0.01", "0", "0", "0", false},
		{"agent share ok", "136", "108", "14", "0.82", false},
	}
	for _, tc := range cases {
		res := cfg.Evaluate(d(tc.paid), d(tc.cost), d(tc.commission), d(tc.fee))
		if res.Blocked != tc.blocked {
			t.Errorf("%s: blocked=%v want %v profit=%s threshold=%s", tc.name, res.Blocked, tc.blocked, res.Profit, res.Threshold)
		}
	}
}

func TestDisabled(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Enabled = false
	if cfg.Evaluate(d("1"), d("100"), d("0"), d("0")).Blocked {
		t.Fatal("disabled guard must not block")
	}
}
