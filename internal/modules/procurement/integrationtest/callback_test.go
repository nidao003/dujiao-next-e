package procurement_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dujiao-next/internal/shared/jsonmap"

	fulfillmentdomain "github.com/dujiao-next/internal/modules/fulfillment/domain"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"

	"github.com/dujiao-next/internal/constants"
	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	procurementgormstore "github.com/dujiao-next/internal/modules/procurement/infrastructure/gormstore"
)

type procurementCallbackStatusFixture struct {
	orderNo                   string
	initialOrderStatus        string
	initialProcurementStatus  string
	callbackStatus            string
	expectedProcurementStatus string
	expectedOrderStatus       string
}

func assertProcurementCallbackStatus(t *testing.T, fixture procurementCallbackStatusFixture) {
	t.Helper()
	db := setupProcurementTestDB(t)

	order := createProcTestOrder(t, db, fixture.orderNo, fixture.initialOrderStatus, constants.FulfillmentTypeUpstream)
	proc := createTestProcurementOrder(t, db, 1, order.ID, order.OrderNo, fixture.initialProcurementStatus)

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	svc := newTestProcurementService(db, connSvc)

	if err := svc.HandleUpstreamCallback(proc.ID, fixture.callbackStatus, nil); err != nil {
		t.Fatalf("HandleUpstreamCallback: %v", err)
	}

	var updatedProc ProcurementOrder
	if err := db.First(&updatedProc, proc.ID).Error; err != nil {
		t.Fatalf("load procurement: %v", err)
	}
	if updatedProc.Status != fixture.expectedProcurementStatus {
		t.Errorf("expected procurement status %q, got %q", fixture.expectedProcurementStatus, updatedProc.Status)
	}

	var updatedOrder orderdomain.Order
	if err := db.First(&updatedOrder, order.ID).Error; err != nil {
		t.Fatalf("load order: %v", err)
	}
	if updatedOrder.Status != fixture.expectedOrderStatus {
		t.Errorf("expected order status %q, got %q", fixture.expectedOrderStatus, updatedOrder.Status)
	}
}

// ── Phase 1 tests: order rollback on procurement failure ──

func TestRejectProcurement_RollsBackOrderStatus(t *testing.T) {
	db := setupProcurementTestDB(t)

	order := createProcTestOrder(t, db, "PROC-REJECT-001", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
	proc := createTestProcurementOrder(t, db, 1, order.ID, order.OrderNo, "pending")

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	svc := newTestProcurementService(db, connSvc)

	if err := svc.SubmitToUpstream(proc.ID); err != nil {
		t.Fatalf("SubmitToUpstream with missing connection: %v", err)
	}

	// 验证采购单状态 = rejected
	var updatedProc ProcurementOrder
	if err := db.First(&updatedProc, proc.ID).Error; err != nil {
		t.Fatalf("load procurement: %v", err)
	}
	if updatedProc.Status != "rejected" {
		t.Errorf("expected procurement status 'rejected', got %q", updatedProc.Status)
	}

	// 验证本地订单状态从 fulfilling 回退到 paid
	var updatedOrder orderdomain.Order
	if err := db.First(&updatedOrder, order.ID).Error; err != nil {
		t.Fatalf("load order: %v", err)
	}
	if updatedOrder.Status != constants.OrderStatusPaid {
		t.Errorf("expected order status %q, got %q", constants.OrderStatusPaid, updatedOrder.Status)
	}
}

func TestHandleUpstreamCallback_Canceled_RollsBackOrder(t *testing.T) {
	db := setupProcurementTestDB(t)

	order := createProcTestOrder(t, db, "PROC-CANCEL-001", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
	proc := createTestProcurementOrder(t, db, 1, order.ID, order.OrderNo, "accepted")

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	svc := newTestProcurementService(db, connSvc)

	if err := svc.HandleUpstreamCallback(proc.ID, "canceled", nil); err != nil {
		t.Fatalf("HandleUpstreamCallback: %v", err)
	}

	// 验证采购单状态 = canceled
	var updatedProc ProcurementOrder
	if err := db.First(&updatedProc, proc.ID).Error; err != nil {
		t.Fatalf("load procurement: %v", err)
	}
	if updatedProc.Status != "canceled" {
		t.Errorf("expected procurement status 'canceled', got %q", updatedProc.Status)
	}

	// 验证本地订单状态从 fulfilling 回退到 paid
	var updatedOrder orderdomain.Order
	if err := db.First(&updatedOrder, order.ID).Error; err != nil {
		t.Fatalf("load order: %v", err)
	}
	if updatedOrder.Status != constants.OrderStatusPaid {
		t.Errorf("expected order status %q, got %q", constants.OrderStatusPaid, updatedOrder.Status)
	}
}

func TestHandleUpstreamCallback_Delivered_CreatesFulfillment(t *testing.T) {
	db := setupProcurementTestDB(t)

	order := createProcTestOrder(t, db, "PROC-DELIVER-001", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
	proc := createTestProcurementOrder(t, db, 1, order.ID, order.OrderNo, "accepted")

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	svc := newTestProcurementService(db, connSvc)

	now := time.Now()
	fulfillment := &procurementcontract.Fulfillment{
		Type:        constants.FulfillmentTypeUpstream,
		Status:      constants.FulfillmentStatusDelivered,
		Payload:     "CDK-001\nCDK-002",
		DeliveredAt: &now,
	}

	if err := svc.HandleUpstreamCallback(proc.ID, "delivered", fulfillment); err != nil {
		t.Fatalf("HandleUpstreamCallback: %v", err)
	}

	// 验证采购单状态 = fulfilled
	var updatedProc ProcurementOrder
	if err := db.First(&updatedProc, proc.ID).Error; err != nil {
		t.Fatalf("load procurement: %v", err)
	}
	if updatedProc.Status != "fulfilled" {
		t.Errorf("expected procurement status 'fulfilled', got %q", updatedProc.Status)
	}

	// 验证本地订单状态 = delivered
	var updatedOrder orderdomain.Order
	if err := db.First(&updatedOrder, order.ID).Error; err != nil {
		t.Fatalf("load order: %v", err)
	}
	if updatedOrder.Status != constants.OrderStatusDelivered {
		t.Errorf("expected order status %q, got %q", constants.OrderStatusDelivered, updatedOrder.Status)
	}

	// 验证 Fulfillment 记录已创建
	var ff fulfillmentdomain.Fulfillment
	if err := db.Where("order_id = ?", order.ID).First(&ff).Error; err != nil {
		t.Fatalf("expected fulfillment record to exist: %v", err)
	}
	if ff.Payload != "CDK-001\nCDK-002" {
		t.Errorf("unexpected fulfillment payload: %q", ff.Payload)
	}
	if ff.Type != constants.FulfillmentTypeUpstream {
		t.Errorf("expected fulfillment type %q, got %q", constants.FulfillmentTypeUpstream, ff.Type)
	}
}

func TestHandleUpstreamCallback_Delivered_SynchronizesParentStatus(t *testing.T) {
	db := setupProcurementTestDB(t)
	parent := createProcTestOrder(t, db, "PROC-PARENT-DELIVERED", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
	child := createProcTestOrder(t, db, "PROC-CHILD-DELIVERED", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
	if err := db.Model(&child).Update("parent_id", parent.ID).Error; err != nil {
		t.Fatalf("set child parent: %v", err)
	}
	proc := createTestProcurementOrder(t, db, 1, child.ID, child.OrderNo, constants.ProcurementStatusAccepted)

	svc := newTestProcurementService(db, newTestSiteConnectionService(db, "test-key", t.TempDir()))
	if err := svc.HandleUpstreamCallback(proc.ID, "delivered", &procurementcontract.Fulfillment{
		Type: constants.FulfillmentTypeUpstream, Status: constants.FulfillmentStatusDelivered, Payload: "CDK-001",
	}); err != nil {
		t.Fatalf("HandleUpstreamCallback: %v", err)
	}

	var updatedParent orderdomain.Order
	if err := db.First(&updatedParent, parent.ID).Error; err != nil {
		t.Fatalf("load parent order: %v", err)
	}
	if updatedParent.Status != constants.OrderStatusDelivered {
		t.Fatalf("parent status = %q, want %q", updatedParent.Status, constants.OrderStatusDelivered)
	}
}

func TestHandleUpstreamCallback_PartiallyRefunded_AfterFulfilledUpdatesProcurementStatus(t *testing.T) {
	assertProcurementCallbackStatus(t, procurementCallbackStatusFixture{
		orderNo:                   "PROC-REFUND-KEEP-001",
		initialOrderStatus:        constants.OrderStatusDelivered,
		initialProcurementStatus:  constants.ProcurementStatusFulfilled,
		callbackStatus:            "partially_refunded",
		expectedProcurementStatus: constants.ProcurementStatusPartiallyRefunded,
		expectedOrderStatus:       constants.OrderStatusDelivered,
	})
}

func TestHandleUpstreamCallback_PartiallyRefunded_WhileFulfillingKeepsOrderStatus(t *testing.T) {
	assertProcurementCallbackStatus(t, procurementCallbackStatusFixture{
		orderNo:                   "PROC-REFUND-FULFILLING-001",
		initialOrderStatus:        constants.OrderStatusFulfilling,
		initialProcurementStatus:  constants.ProcurementStatusAccepted,
		callbackStatus:            "partially_refunded",
		expectedProcurementStatus: constants.ProcurementStatusPartiallyRefunded,
		expectedOrderStatus:       constants.OrderStatusFulfilling,
	})
}

func TestHandleUpstreamCallback_Refunded_AfterCompletedKeepsOrderStatus(t *testing.T) {
	assertProcurementCallbackStatus(t, procurementCallbackStatusFixture{
		orderNo:                   "PROC-REFUND-COMPLETED-001",
		initialOrderStatus:        constants.OrderStatusCompleted,
		initialProcurementStatus:  constants.ProcurementStatusFulfilled,
		callbackStatus:            "refunded",
		expectedProcurementStatus: constants.ProcurementStatusRefunded,
		expectedOrderStatus:       constants.OrderStatusCompleted,
	})
}

// 秒发货的回调可能先于下单响应把采购单推进到 fulfilled；随后的提交 / 轮询写入
// 必须基于读到的旧状态做比较后再写，不能把状态回退为 accepted。
func TestProcurementStoreUpdateStatusIsCompareAndSet(t *testing.T) {
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, "PROC-CAS-001", constants.OrderStatusDelivered, constants.FulfillmentTypeUpstream)
	proc := createTestProcurementOrder(t, db, 1, order.ID, order.OrderNo, constants.ProcurementStatusFulfilled)

	store := procurementgormstore.New(db)
	written, err := store.UpdateStatus(proc.ID, constants.ProcurementStatusPending, constants.ProcurementStatusAccepted, nil)
	if err != nil || written {
		t.Fatalf("stale transition must not be written: written=%v err=%v", written, err)
	}
	var reloaded ProcurementOrder
	db.First(&reloaded, proc.ID)
	if reloaded.Status != constants.ProcurementStatusFulfilled {
		t.Fatalf("expected status to stay fulfilled, got %q", reloaded.Status)
	}
}

// 本地订单已全额退款后，上游交付回调不能再生成交付记录，也不能把退款状态覆盖成已交付。
func TestHandleUpstreamCallback_Delivered_AfterLocalRefundDoesNotDeliver(t *testing.T) {
	db := setupProcurementTestDB(t)

	order := createProcTestOrder(t, db, "PROC-REFUNDED-DELIVER-001", constants.OrderStatusRefunded, constants.FulfillmentTypeUpstream)
	proc := createTestProcurementOrder(t, db, 1, order.ID, order.OrderNo, "accepted")
	svc := newTestProcurementService(db, newTestSiteConnectionService(db, "test-key", t.TempDir()))

	fulfillment := &procurementcontract.Fulfillment{
		Type: constants.FulfillmentTypeUpstream, Status: constants.FulfillmentStatusDelivered, Payload: "CDK-001",
	}
	if err := svc.HandleUpstreamCallback(proc.ID, "delivered", fulfillment); err != nil {
		t.Fatalf("HandleUpstreamCallback: %v", err)
	}

	var updatedOrder orderdomain.Order
	if err := db.First(&updatedOrder, order.ID).Error; err != nil {
		t.Fatalf("load order: %v", err)
	}
	if updatedOrder.Status != constants.OrderStatusRefunded {
		t.Errorf("expected order to stay refunded, got %q", updatedOrder.Status)
	}
	var count int64
	if err := db.Model(&fulfillmentdomain.Fulfillment{}).Where("order_id = ?", order.ID).Count(&count).Error; err != nil {
		t.Fatalf("count fulfillments: %v", err)
	}
	if count != 0 {
		t.Errorf("expected no fulfillment for a refunded order, got %d", count)
	}
	// 采购单进入终态，上游重发的交付回调不会再被处理
	var updatedProc ProcurementOrder
	if err := db.First(&updatedProc, proc.ID).Error; err != nil {
		t.Fatalf("load procurement: %v", err)
	}
	if updatedProc.Status != constants.ProcurementStatusFulfilled {
		t.Errorf("expected procurement status fulfilled, got %q", updatedProc.Status)
	}
}

// 全额退款是终态：迟到的部分退款通知不能把它降级，随后的交付通知也不能再发货。
func TestHandleUpstreamCallback_StalePartialRefundCannotDowngradeRefunded(t *testing.T) {
	db := setupProcurementTestDB(t)

	order := createProcTestOrder(t, db, "PROC-REFUND-ORDER-001", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
	proc := createTestProcurementOrder(t, db, 1, order.ID, order.OrderNo, "accepted")
	svc := newTestProcurementService(db, newTestSiteConnectionService(db, "test-key", t.TempDir()))

	fulfillment := &procurementcontract.Fulfillment{
		Type: constants.FulfillmentTypeUpstream, Status: constants.FulfillmentStatusDelivered, Payload: "CDK-001",
	}
	for _, status := range []string{"refunded", "partially_refunded", "delivered"} {
		var payload *procurementcontract.Fulfillment
		if status == "delivered" {
			payload = fulfillment
		}
		if err := svc.HandleUpstreamCallback(proc.ID, status, payload); err != nil {
			t.Fatalf("HandleUpstreamCallback(%s): %v", status, err)
		}
	}

	var updatedProc ProcurementOrder
	if err := db.First(&updatedProc, proc.ID).Error; err != nil {
		t.Fatalf("load procurement: %v", err)
	}
	if updatedProc.Status != constants.ProcurementStatusRefunded {
		t.Errorf("expected procurement to stay refunded, got %q", updatedProc.Status)
	}
	var count int64
	if err := db.Model(&fulfillmentdomain.Fulfillment{}).Where("order_id = ?", order.ID).Count(&count).Error; err != nil {
		t.Fatalf("count fulfillments: %v", err)
	}
	if count != 0 {
		t.Errorf("expected no fulfillment after full refund, got %d", count)
	}
}

// 空交付护栏三形态：fulfillment 为 nil、payload 空 + delivery_data 为 null、
// payload 空 + delivery_data 形式非空但实质全空。都不得置订单 delivered、
// 不得置采购单 fulfilled（否则状态机拒绝后续真实交付、空交付被钉死），
// 且返回 ErrEmptyDelivery 让回调方回 ok=false 触发上游重试；随后真实交付
// 到达必须能正常完成。
func TestHandleUpstreamCallback_EmptyDelivery_BlockedThenRealDeliverySucceeds(t *testing.T) {
	for _, tc := range []struct {
		name        string
		fulfillment *procurementcontract.Fulfillment
	}{
		{"nil fulfillment", nil},
		{"payload empty delivery_data nil", &procurementcontract.Fulfillment{
			Type: constants.FulfillmentTypeUpstream, Status: constants.FulfillmentStatusDelivered,
		}},
		{"payload blank delivery_data all blank", &procurementcontract.Fulfillment{
			Type: constants.FulfillmentTypeUpstream, Status: constants.FulfillmentStatusDelivered,
			Payload: " \n", DeliveryData: jsonmap.JSON{"note": ""},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := setupProcurementTestDB(t)
			order := createProcTestOrder(t, db, "PROC-EMPTY-"+tc.name, constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
			proc := createTestProcurementOrder(t, db, 1, order.ID, order.OrderNo, constants.ProcurementStatusAccepted)
			notifier := &stubFailureNotifier{}
			svc := newTestProcurementServiceWithStubs(db, newTestSiteConnectionService(db, "test-key", t.TempDir()), nil, notifier)

			err := svc.HandleUpstreamCallback(proc.ID, "delivered", tc.fulfillment)
			if !errors.Is(err, procurementcontract.ErrEmptyDelivery) {
				t.Fatalf("expected ErrEmptyDelivery, got %v", err)
			}
			// 告警节流：同单重复空交付一小时内只告警一次
			_ = svc.HandleUpstreamCallback(proc.ID, "delivered", tc.fulfillment)
			if len(notifier.messages) != 1 {
				t.Fatalf("expected 1 throttled alert, got %d: %v", len(notifier.messages), notifier.messages)
			}

			var updatedProc ProcurementOrder
			db.First(&updatedProc, proc.ID)
			if updatedProc.Status != constants.ProcurementStatusAccepted {
				t.Fatalf("procurement must stay accepted, got %q", updatedProc.Status)
			}
			var updatedOrder orderdomain.Order
			db.First(&updatedOrder, order.ID)
			if updatedOrder.Status != constants.OrderStatusFulfilling {
				t.Fatalf("order must stay fulfilling, got %q", updatedOrder.Status)
			}
			var count int64
			db.Model(&fulfillmentdomain.Fulfillment{}).Where("order_id = ?", order.ID).Count(&count)
			if count != 0 {
				t.Fatalf("no fulfillment row may be created for empty delivery, got %d", count)
			}

			// 真实交付随后到达：正常完成
			if err := svc.HandleUpstreamCallback(proc.ID, "delivered", &procurementcontract.Fulfillment{
				Type: constants.FulfillmentTypeUpstream, Status: constants.FulfillmentStatusDelivered, Payload: "CDK-001",
			}); err != nil {
				t.Fatalf("real delivery after empty: %v", err)
			}
			db.First(&updatedProc, proc.ID)
			db.First(&updatedOrder, order.ID)
			if updatedProc.Status != constants.ProcurementStatusFulfilled || updatedOrder.Status != constants.OrderStatusDelivered {
				t.Fatalf("expected fulfilled/delivered, got %q/%q", updatedProc.Status, updatedOrder.Status)
			}
			if updatedProc.UpstreamPayload != "CDK-001" || updatedProc.ErrorMessage != "" {
				t.Fatalf("expected payload stored and error cleared, got payload=%q error=%q", updatedProc.UpstreamPayload, updatedProc.ErrorMessage)
			}
		})
	}
}

// payload 空但 delivery_data 实质非空：放行交付，且 delivery_data JSON
// 同步进 procurement_orders.upstream_payload，不再只有 logistics_json 一份。
func TestHandleUpstreamCallback_PayloadEmptyDeliveryDataNonEmpty_DeliversAndSyncs(t *testing.T) {
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, "PROC-DATA-ONLY-001", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
	proc := createTestProcurementOrder(t, db, 1, order.ID, order.OrderNo, constants.ProcurementStatusAccepted)
	svc := newTestProcurementService(db, newTestSiteConnectionService(db, "test-key", t.TempDir()))

	if err := svc.HandleUpstreamCallback(proc.ID, "delivered", &procurementcontract.Fulfillment{
		Type: constants.FulfillmentTypeUpstream, Status: constants.FulfillmentStatusDelivered,
		DeliveryData: jsonmap.JSON{"note": "delivered"},
	}); err != nil {
		t.Fatalf("HandleUpstreamCallback: %v", err)
	}

	var updatedProc ProcurementOrder
	db.First(&updatedProc, proc.ID)
	if updatedProc.Status != constants.ProcurementStatusFulfilled {
		t.Fatalf("expected fulfilled, got %q", updatedProc.Status)
	}
	if !strings.Contains(updatedProc.UpstreamPayload, `"note":"delivered"`) {
		t.Fatalf("delivery_data must sync into upstream_payload, got %q", updatedProc.UpstreamPayload)
	}
	var ff fulfillmentdomain.Fulfillment
	if err := db.Where("order_id = ?", order.ID).First(&ff).Error; err != nil {
		t.Fatalf("fulfillment row: %v", err)
	}
	if ff.LogisticsJSON["note"] != "delivered" {
		t.Fatalf("logistics_json must keep delivery_data, got %v", ff.LogisticsJSON)
	}
}

// 已有 fulfillments 行双空时后续真实交付回填补写；已有非空内容不覆盖。
func TestHandleUpstreamCallback_ExistingEmptyFulfillmentRow_BackfilledNotOverwritten(t *testing.T) {
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, "PROC-BACKFILL-001", constants.OrderStatusDelivered, constants.FulfillmentTypeUpstream)
	proc := createTestProcurementOrder(t, db, 1, order.ID, order.OrderNo, constants.ProcurementStatusFulfilled)
	emptyRow := &fulfillmentdomain.Fulfillment{
		OrderID: order.ID, Type: constants.FulfillmentTypeUpstream,
		Status: constants.FulfillmentStatusDelivered, Payload: "",
	}
	if err := db.Create(emptyRow).Error; err != nil {
		t.Fatalf("create empty fulfillment row: %v", err)
	}
	svc := newTestProcurementService(db, newTestSiteConnectionService(db, "test-key", t.TempDir()))

	// 采购单已 fulfilled（历史空交付），带真实内容的回调只回填不改状态
	if err := svc.HandleUpstreamCallback(proc.ID, "delivered", &procurementcontract.Fulfillment{
		Type: constants.FulfillmentTypeUpstream, Status: constants.FulfillmentStatusDelivered, Payload: "CDK-REAL",
	}); err != nil {
		t.Fatalf("backfill callback: %v", err)
	}
	var ff fulfillmentdomain.Fulfillment
	db.Where("order_id = ?", order.ID).First(&ff)
	if ff.Payload != "CDK-REAL" {
		t.Fatalf("empty row must be backfilled, got payload %q", ff.Payload)
	}
	var updatedProc ProcurementOrder
	db.First(&updatedProc, proc.ID)
	if updatedProc.UpstreamPayload != "CDK-REAL" {
		t.Fatalf("upstream_payload must be backfilled, got %q", updatedProc.UpstreamPayload)
	}

	// 迟到的另一份交付不得覆盖已有非空内容
	if err := svc.HandleUpstreamCallback(proc.ID, "delivered", &procurementcontract.Fulfillment{
		Type: constants.FulfillmentTypeUpstream, Status: constants.FulfillmentStatusDelivered, Payload: "CDK-OTHER",
	}); err != nil {
		t.Fatalf("late callback: %v", err)
	}
	db.Where("order_id = ?", order.ID).First(&ff)
	db.First(&updatedProc, proc.ID)
	if ff.Payload != "CDK-REAL" || updatedProc.UpstreamPayload != "CDK-REAL" {
		t.Fatalf("non-empty delivery must not be overwritten, got row=%q proc=%q", ff.Payload, updatedProc.UpstreamPayload)
	}
}
