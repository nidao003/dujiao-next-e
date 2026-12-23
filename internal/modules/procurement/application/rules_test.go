package application

import (
	"github.com/dujiao-next/internal/constants"
	"testing"
	"time"

	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

// ── Unit tests for pure functions ──

func TestParseRetryIntervals(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []time.Duration
	}{
		{
			name:     "empty string returns defaults",
			input:    "",
			expected: []time.Duration{30 * time.Second, 60 * time.Second, 300 * time.Second},
		},
		{
			name:     "valid array",
			input:    "[10,20,30]",
			expected: []time.Duration{10 * time.Second, 20 * time.Second, 30 * time.Second},
		},
		{
			name:     "with spaces",
			input:    "[ 10 , 20 , 30 ]",
			expected: []time.Duration{10 * time.Second, 20 * time.Second, 30 * time.Second},
		},
		{
			name:     "invalid entries skipped",
			input:    "[10,abc,30]",
			expected: []time.Duration{10 * time.Second, 30 * time.Second},
		},
		{
			name:     "all invalid returns defaults",
			input:    "[abc,def]",
			expected: []time.Duration{30 * time.Second, 60 * time.Second, 300 * time.Second},
		},
		{
			name:     "negative values skipped",
			input:    "[10,-5,30]",
			expected: []time.Duration{10 * time.Second, 30 * time.Second},
		},
		{
			name:     "zero values skipped",
			input:    "[0,10]",
			expected: []time.Duration{10 * time.Second},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseRetryIntervals(tt.input)
			if len(result) != len(tt.expected) {
				t.Fatalf("expected %d intervals, got %d: %v", len(tt.expected), len(result), result)
			}
			for i, d := range result {
				if d != tt.expected[i] {
					t.Errorf("interval[%d]: expected %v, got %v", i, tt.expected[i], d)
				}
			}
		})
	}
}

func TestBuildUpstreamRefundRecords_SortsByCreatedAtAscAndRenumbersID(t *testing.T) {
	records := []jsonmap.JSON{
		{
			"id":         99,
			"type":       "wallet",
			"amount":     "20.00",
			"created_at": "2026-04-12T10:00:00Z",
		},
		{
			"id":         100,
			"type":       "wallet",
			"amount":     "10.00",
			"created_at": "2026-04-12T09:00:00Z",
		},
	}

	got := buildUpstreamRefundRecords(records)
	if len(got) != 2 {
		t.Fatalf("expected 2 records, got %d", len(got))
	}
	if amount, _ := got[0]["amount"].(string); amount != "10.00" {
		t.Fatalf("expected first amount 10.00, got %#v", got[0]["amount"])
	}
	if amount, _ := got[1]["amount"].(string); amount != "20.00" {
		t.Fatalf("expected second amount 20.00, got %#v", got[1]["amount"])
	}
	if id, ok := got[0]["id"].(int); !ok || id != 1 {
		t.Fatalf("expected first id 1, got %#v", got[0]["id"])
	}
	if id, ok := got[1]["id"].(int); !ok || id != 2 {
		t.Fatalf("expected second id 2, got %#v", got[1]["id"])
	}
}

func TestIsRetryableErrorCode(t *testing.T) {
	nonRetryable := []string{
		"product_unavailable",
		"sku_unavailable",
		"invalid_request",
		"unauthorized",
		"forbidden",
		"duplicate_order",
		"product_out_of_stock",
	}
	for _, code := range nonRetryable {
		if isRetryableErrorCode(code) {
			t.Errorf("expected %q to be non-retryable", code)
		}
	}

	// 余额不足两码走 waiting_balance 等待充值自动重试，不再是不可重试终态
	retryable := []string{
		"insufficient_balance",
		"payment_failed",
		"server_error",
		"timeout",
		"network_error",
		"unknown_error",
		"",
	}
	for _, code := range retryable {
		if !isRetryableErrorCode(code) {
			t.Errorf("expected %q to be retryable", code)
		}
	}

	// 测试带空格的情况
	if isRetryableErrorCode("  unauthorized  ") {
		t.Error("expected trimmed 'unauthorized' to be non-retryable")
	}
}

func TestIsUpstreamTransitionAllowed(t *testing.T) {
	for _, tc := range []struct {
		current, upstream string
		want              bool
	}{
		{constants.ProcurementStatusAccepted, "delivered", true},
		{constants.ProcurementStatusPartiallyRefunded, "delivered", true},
		{constants.ProcurementStatusFulfilled, "delivered", false},
		{constants.ProcurementStatusRefunded, "delivered", false},
		{constants.ProcurementStatusCanceled, "delivered", false},
		{constants.ProcurementStatusFulfilled, "canceled", false},
		{constants.ProcurementStatusAccepted, "canceled", true},
		{constants.ProcurementStatusAccepted, "partially_refunded", true},
		{constants.ProcurementStatusFulfilled, "refunded", true},
	} {
		if got := isUpstreamTransitionAllowed(tc.current, tc.upstream); got != tc.want {
			t.Errorf("(%s -> %s) = %v, want %v", tc.current, tc.upstream, got, tc.want)
		}
	}
}

// 空交付判定按真实协议字段：fulfillment.payload（string）+
// fulfillment.delivery_data（object 可 null，自动交付品预期为 null）。
func TestFulfillmentIsEmpty(t *testing.T) {
	for _, tc := range []struct {
		name string
		f    *procurementcontract.Fulfillment
		want bool
	}{
		{"nil fulfillment", nil, true},
		{"payload empty, delivery_data nil", &procurementcontract.Fulfillment{}, true},
		{"payload blank, delivery_data empty object", &procurementcontract.Fulfillment{
			Payload: "  \n ", DeliveryData: jsonmap.JSON{},
		}, true},
		{"payload empty, delivery_data formally non-empty but all blank", &procurementcontract.Fulfillment{
			DeliveryData: jsonmap.JSON{"note": "", "entries": []interface{}{
				map[string]interface{}{"key": "", "value": nil},
			}},
		}, true},
		{"payload non-empty, delivery_data nil (auto product shape)", &procurementcontract.Fulfillment{
			Payload: "account-line",
		}, false},
		{"payload empty, delivery_data non-empty", &procurementcontract.Fulfillment{
			DeliveryData: jsonmap.JSON{"note": "delivered"},
		}, false},
		{"payload empty, delivery_data nested value", &procurementcontract.Fulfillment{
			DeliveryData: jsonmap.JSON{"entries": []interface{}{
				map[string]interface{}{"key": "code", "value": "x"},
			}},
		}, false},
		{"payload empty, delivery_data numeric zero is content", &procurementcontract.Fulfillment{
			DeliveryData: jsonmap.JSON{"count": float64(0)},
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.f.IsEmpty(); got != tc.want {
				t.Errorf("IsEmpty() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFulfillmentStoredPayload(t *testing.T) {
	if got := (&procurementcontract.Fulfillment{Payload: "line"}).StoredPayload(); got != "line" {
		t.Errorf("payload preferred, got %q", got)
	}
	// payload 空但 delivery_data 非空：序列化同步进采购单，避免单副本
	got := (&procurementcontract.Fulfillment{
		DeliveryData: jsonmap.JSON{"note": "delivered"},
	}).StoredPayload()
	if got != `{"note":"delivered"}` {
		t.Errorf("delivery_data serialized, got %q", got)
	}
	var nilFulfillment *procurementcontract.Fulfillment
	if got := nilFulfillment.StoredPayload(); got != "" {
		t.Errorf("nil fulfillment stored payload = %q, want empty", got)
	}
}
