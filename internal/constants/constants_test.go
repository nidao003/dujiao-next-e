package constants

import "testing"

func TestOrderStatusEmailAllowed(t *testing.T) {
	allowed := []string{OrderStatusDelivered, OrderStatusCompleted, OrderStatusRefunded, OrderStatusPartiallyRefunded}
	for _, st := range allowed {
		if !OrderStatusEmailAllowed(st) {
			t.Errorf("%s 应允许发送状态邮件", st)
		}
	}
	blocked := []string{OrderStatusPaid, OrderStatusFulfilling, OrderStatusPartiallyDelivered, OrderStatusPendingPayment, OrderStatusCanceled, ""}
	for _, st := range blocked {
		if OrderStatusEmailAllowed(st) {
			t.Errorf("%s 不应发送状态邮件", st)
		}
	}
}
