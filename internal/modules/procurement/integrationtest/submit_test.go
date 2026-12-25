package procurement_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"

	mappingdomain "github.com/dujiao-next/internal/modules/catalog/mapping/domain"

	"github.com/dujiao-next/internal/constants"
	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	siteconnectionapp "github.com/dujiao-next/internal/modules/siteconnection/application"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/shopspring/decimal"
)

// ── SubmitToUpstream tests ──

func TestSubmitToUpstream_Success(t *testing.T) {
	db := setupProcurementTestDB(t)

	order := createProcTestOrder(t, db, "PROC-SUBMIT-001", constants.OrderStatusPaid, constants.FulfillmentTypeUpstream)
	// 创建 product mapping 和 sku mapping
	pm := &mappingdomain.Mapping{
		ConnectionID:      1,
		LocalProductID:    1,
		UpstreamProductID: 101,
		IsActive:          true,
	}
	db.Create(pm)
	sm := &mappingdomain.SKUMapping{
		ProductMappingID: pm.ID,
		LocalSKUID:       1,
		UpstreamSKUID:    201,
		UpstreamIsActive: true,
	}
	db.Create(sm)

	// mock upstream server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"ok":       true,
			"order_id": 999,
			"order_no": "UP-999",
			"status":   "accepted",
			"amount":   "50.00",
			"currency": "CNY",
		})
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn, err := connSvc.Create(siteconnectionapp.CreateInput{
		Name:      "test-upstream",
		BaseURL:   server.URL,
		ApiKey:    "key",
		ApiSecret: "secret",
		Protocol:  constants.ConnectionProtocolDujiaoNext,
	})
	if err != nil {
		t.Fatalf("create connection: %v", err)
	}

	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "pending")

	svc := newTestProcurementService(db, connSvc)

	if err := svc.SubmitToUpstream(proc.ID); err != nil {
		t.Fatalf("SubmitToUpstream: %v", err)
	}

	// 验证采购单状态 = accepted
	var updatedProc ProcurementOrder
	db.First(&updatedProc, proc.ID)
	if updatedProc.Status != "accepted" {
		t.Errorf("expected procurement status 'accepted', got %q", updatedProc.Status)
	}
	if updatedProc.UpstreamOrderID != 999 {
		t.Errorf("expected upstream_order_id=999, got %d", updatedProc.UpstreamOrderID)
	}

	// 验证本地订单状态 = fulfilling
	var updatedOrder orderdomain.Order
	db.First(&updatedOrder, order.ID)
	if updatedOrder.Status != constants.OrderStatusFulfilling {
		t.Errorf("expected order status %q, got %q", constants.OrderStatusFulfilling, updatedOrder.Status)
	}
}

func TestSubmitToUpstream_NonRetryableError_Rejects(t *testing.T) {
	db := setupProcurementTestDB(t)

	order := createProcTestOrder(t, db, "PROC-NONRETRY-001", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
	pm := &mappingdomain.Mapping{ConnectionID: 1, LocalProductID: 1, UpstreamProductID: 101, IsActive: true}
	db.Create(pm)
	sm := &mappingdomain.SKUMapping{ProductMappingID: pm.ID, LocalSKUID: 1, UpstreamSKUID: 201, UpstreamIsActive: true}
	db.Create(sm)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"ok":            false,
			"error_code":    "product_out_of_stock",
			"error_message": "product out of stock",
		})
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn, _ := connSvc.Create(siteconnectionapp.CreateInput{
		Name: "test-upstream", BaseURL: server.URL,
		ApiKey: "key", ApiSecret: "secret", Protocol: constants.ConnectionProtocolDujiaoNext,
	})

	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "pending")
	svc := newTestProcurementService(db, connSvc)

	// 不可重试错误应返回 error
	_ = svc.SubmitToUpstream(proc.ID)

	// 验证采购单状态 = rejected
	var updatedProc ProcurementOrder
	db.First(&updatedProc, proc.ID)
	if updatedProc.Status != "rejected" {
		t.Errorf("expected procurement status 'rejected', got %q", updatedProc.Status)
	}

	// 验证本地订单状态回退到 paid
	var updatedOrder orderdomain.Order
	db.First(&updatedOrder, order.ID)
	if updatedOrder.Status != constants.OrderStatusPaid {
		t.Errorf("expected order status %q after rejection, got %q", constants.OrderStatusPaid, updatedOrder.Status)
	}
}

func TestSubmitToUpstream_RetryableError_Retries(t *testing.T) {
	db := setupProcurementTestDB(t)

	order := createProcTestOrder(t, db, "PROC-RETRY-001", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
	pm := &mappingdomain.Mapping{ConnectionID: 1, LocalProductID: 1, UpstreamProductID: 101, IsActive: true}
	db.Create(pm)
	sm := &mappingdomain.SKUMapping{ProductMappingID: pm.ID, LocalSKUID: 1, UpstreamSKUID: 201, UpstreamIsActive: true}
	db.Create(sm)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"ok":            false,
			"error_code":    "server_error",
			"error_message": "temporary failure",
		})
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn, _ := connSvc.Create(siteconnectionapp.CreateInput{
		Name: "test-upstream", BaseURL: server.URL,
		ApiKey: "key", ApiSecret: "secret", Protocol: constants.ConnectionProtocolDujiaoNext,
		RetryMax: 3,
	})

	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "pending")
	svc := newTestProcurementService(db, connSvc)

	// 可重试错误不应返回 error（已入队重试）
	if err := svc.SubmitToUpstream(proc.ID); err != nil {
		t.Fatalf("expected no error for retryable failure, got: %v", err)
	}

	// 验证采购单状态 = failed（而非 rejected）
	var updatedProc ProcurementOrder
	db.First(&updatedProc, proc.ID)
	if updatedProc.Status != "failed" {
		t.Errorf("expected procurement status 'failed', got %q", updatedProc.Status)
	}
	if updatedProc.RetryCount != 1 {
		t.Errorf("expected retry_count=1, got %d", updatedProc.RetryCount)
	}
}

func TestHandleSubmitFailure_MaxRetriesExhausted(t *testing.T) {
	db := setupProcurementTestDB(t)

	order := createProcTestOrder(t, db, "PROC-MAXRETRY-001", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
	productMapping := &mappingdomain.Mapping{ConnectionID: 1, LocalProductID: 1, UpstreamProductID: 101, IsActive: true}
	db.Create(productMapping)
	db.Create(&mappingdomain.SKUMapping{
		ProductMappingID: productMapping.ID,
		LocalSKUID:       1,
		UpstreamSKUID:    201,
		UpstreamIsActive: true,
	})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":            false,
			"error_code":    "server_error",
			"error_message": "timeout after retries",
		})
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn, err := connSvc.Create(siteconnectionapp.CreateInput{
		Name: "test-upstream", BaseURL: server.URL,
		ApiKey: "key", ApiSecret: "secret", Protocol: constants.ConnectionProtocolDujiaoNext,
		RetryMax: 2, RetryIntervals: "[30,60]",
	})
	if err != nil {
		t.Fatalf("create connection: %v", err)
	}

	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "failed")
	// 设置 retry_count 已达上限
	db.Model(proc).Update("retry_count", 2)

	svc := newTestProcurementService(db, connSvc)

	// 通过公开提交入口验证：可重试错误在次数耗尽后仍必须转为 rejected。
	_ = svc.SubmitToUpstream(proc.ID)

	// 验证采购单状态 = rejected
	var updatedProc ProcurementOrder
	db.First(&updatedProc, proc.ID)
	if updatedProc.Status != "rejected" {
		t.Errorf("expected procurement status 'rejected', got %q", updatedProc.Status)
	}

	// 验证本地订单回退到 paid
	var updatedOrder orderdomain.Order
	db.First(&updatedOrder, order.ID)
	if updatedOrder.Status != constants.OrderStatusPaid {
		t.Errorf("expected order status %q, got %q", constants.OrderStatusPaid, updatedOrder.Status)
	}
}

func TestCancelManual_AcceptedKeepsStatusWhenUpstreamRefuses(t *testing.T) {
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, "PROC-CANCEL-001", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)

	// 上游已支付的订单不允许取消
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error_code": "cancel_not_allowed"})
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn, err := connSvc.Create(siteconnectionapp.CreateInput{
		Name: "test-upstream", BaseURL: server.URL, ApiKey: "key", ApiSecret: "secret",
		Protocol: constants.ConnectionProtocolDujiaoNext,
	})
	if err != nil {
		t.Fatalf("create connection: %v", err)
	}
	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, constants.ProcurementStatusAccepted)
	db.Model(proc).Update("upstream_order_id", 999)

	svc := newTestProcurementService(db, connSvc)
	if err := svc.CancelManual(proc.ID); !errors.Is(err, procurementcontract.ErrUpstreamCancelRefused) {
		t.Fatalf("expected ErrUpstreamCancelRefused, got %v", err)
	}
	var reloaded ProcurementOrder
	db.First(&reloaded, proc.ID)
	if reloaded.Status != constants.ProcurementStatusAccepted {
		t.Fatalf("expected procurement to stay accepted, got %q", reloaded.Status)
	}
}

// 上游以非 200 + insufficient_balance 拒单（402 形态）：进 waiting_balance
// 等待充值自动重试，不再 rejected 终态，本地订单不回退。
func TestSubmitToUpstream_InsufficientBalance_WaitsForTopUp(t *testing.T) {
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, "PROC-HTTP402-001", constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
	pm := &mappingdomain.Mapping{ConnectionID: 1, LocalProductID: 1, UpstreamProductID: 101, IsActive: true}
	db.Create(pm)
	db.Create(&mappingdomain.SKUMapping{ProductMappingID: pm.ID, LocalSKUID: 1, UpstreamSKUID: 201, UpstreamIsActive: true})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error_code": "insufficient_balance", "error_message": "balance not enough"})
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn, _ := connSvc.Create(siteconnectionapp.CreateInput{
		Name: "test-upstream", BaseURL: server.URL,
		ApiKey: "key", ApiSecret: "secret", Protocol: constants.ConnectionProtocolDujiaoNext,
	})
	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "pending")
	queue := &stubProcurementQueue{}
	notifier := &stubFailureNotifier{}
	svc := newTestProcurementServiceWithStubs(db, connSvc, queue, notifier)
	if err := svc.SubmitToUpstream(proc.ID); err != nil {
		t.Fatalf("SubmitToUpstream: %v", err)
	}

	var updated ProcurementOrder
	db.First(&updated, proc.ID)
	if updated.Status != constants.ProcurementStatusWaitingBalance || updated.RetryCount != 1 || updated.NextRetryAt == nil {
		t.Fatalf("expected waiting_balance with scheduled retry, got status=%q retry_count=%d next_retry_at=%v",
			updated.Status, updated.RetryCount, updated.NextRetryAt)
	}
	if len(queue.submits) != 1 {
		t.Fatalf("expected retry enqueued once, got %v", queue.submits)
	}
	// 告警文案与实际行为一致：自动续跑
	if len(notifier.messages) != 1 || !strings.Contains(notifier.messages[0], "will retry automatically") {
		t.Fatalf("expected one auto-retry alert, got %v", notifier.messages)
	}
	var updatedOrder orderdomain.Order
	db.First(&updatedOrder, order.ID)
	if updatedOrder.Status != constants.OrderStatusFulfilling {
		t.Fatalf("order must not roll back while waiting, got %q", updatedOrder.Status)
	}
}

// 本地订单已退款时（如巡检补投历史积压单），不能再去上游下单扣款。
func TestSubmitToUpstream_LocalOrderRefunded_RejectsWithoutCallingUpstream(t *testing.T) {
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, "PROC-REFUNDED-001", constants.OrderStatusRefunded, constants.FulfillmentTypeUpstream)
	pm := &mappingdomain.Mapping{ConnectionID: 1, LocalProductID: 1, UpstreamProductID: 101, IsActive: true}
	db.Create(pm)
	db.Create(&mappingdomain.SKUMapping{ProductMappingID: pm.ID, LocalSKUID: 1, UpstreamSKUID: 201, UpstreamIsActive: true})

	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "order_id": 999, "order_no": "UP-999"})
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn, _ := connSvc.Create(siteconnectionapp.CreateInput{
		Name: "test-upstream", BaseURL: server.URL,
		ApiKey: "key", ApiSecret: "secret", Protocol: constants.ConnectionProtocolDujiaoNext,
	})
	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "failed")
	if err := newTestProcurementService(db, connSvc).SubmitToUpstream(proc.ID); err != nil {
		t.Fatalf("SubmitToUpstream: %v", err)
	}

	var updated ProcurementOrder
	db.First(&updated, proc.ID)
	if called || updated.Status != constants.ProcurementStatusRejected {
		t.Fatalf("expected rejected without upstream call, got called=%v status=%q", called, updated.Status)
	}
}

// 下单响应回来前采购单已被回调推进或被管理员取消：不回退状态，但必须补记上游订单号供对账与退款同步。
func TestSubmitToUpstream_StatusChangedDuringRequest_KeepsStatusAndRecordsUpstreamOrder(t *testing.T) {
	for _, concurrent := range []string{constants.ProcurementStatusFulfilled, constants.ProcurementStatusCanceled} {
		t.Run(concurrent, func(t *testing.T) {
			db := setupProcurementTestDB(t)
			order := createProcTestOrder(t, db, "PROC-RACE-"+concurrent, constants.OrderStatusPaid, constants.FulfillmentTypeUpstream)
			pm := &mappingdomain.Mapping{ConnectionID: 1, LocalProductID: 1, UpstreamProductID: 101, IsActive: true}
			db.Create(pm)
			db.Create(&mappingdomain.SKUMapping{ProductMappingID: pm.ID, LocalSKUID: 1, UpstreamSKUID: 201, UpstreamIsActive: true})

			var procID uint
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				db.Model(&ProcurementOrder{}).Where("id = ?", procID).Update("status", concurrent)
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]any{"ok": true, "order_id": 999, "order_no": "UP-999", "amount": "50.00", "currency": "CNY"})
			}))
			defer server.Close()

			connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
			conn, _ := connSvc.Create(siteconnectionapp.CreateInput{
				Name: "test-upstream", BaseURL: server.URL,
				ApiKey: "key", ApiSecret: "secret", Protocol: constants.ConnectionProtocolDujiaoNext,
			})
			procID = createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "pending").ID
			if err := newTestProcurementService(db, connSvc).SubmitToUpstream(procID); err != nil {
				t.Fatalf("SubmitToUpstream: %v", err)
			}

			var updated ProcurementOrder
			db.First(&updated, procID)
			if updated.Status != concurrent || updated.UpstreamOrderID != 999 || updated.UpstreamOrderNo != "UP-999" {
				t.Fatalf("expected status=%q with upstream order recorded, got status=%q upstream_order_id=%d no=%q",
					concurrent, updated.Status, updated.UpstreamOrderID, updated.UpstreamOrderNo)
			}
		})
	}
}

// setupBalanceTestProcurement 建好映射与连接，返回可直接提交的采购单。
func setupBalanceTestProcurement(t *testing.T, orderNo string, handler http.HandlerFunc) (*procurementTestFixture, func()) {
	t.Helper()
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, orderNo, constants.OrderStatusFulfilling, constants.FulfillmentTypeUpstream)
	pm := &mappingdomain.Mapping{ConnectionID: 1, LocalProductID: 1, UpstreamProductID: 101, IsActive: true}
	db.Create(pm)
	db.Create(&mappingdomain.SKUMapping{ProductMappingID: pm.ID, LocalSKUID: 1, UpstreamSKUID: 201, UpstreamIsActive: true})
	server := httptest.NewServer(handler)
	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn, err := connSvc.Create(siteconnectionapp.CreateInput{
		Name: "test-upstream", BaseURL: server.URL,
		ApiKey: "key", ApiSecret: "secret", Protocol: constants.ConnectionProtocolDujiaoNext,
	})
	if err != nil {
		server.Close()
		t.Fatalf("create connection: %v", err)
	}
	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "pending")
	return &procurementTestFixture{db: db, order: order, proc: proc, connSvc: connSvc}, server.Close
}

// 余额不足 → 充值到账 → 下一次重试自动成单；两次下单用同一
// downstream_order_no 幂等键，不重复采购。
func TestSubmitToUpstream_BalanceTopUp_AutoResumesIdempotently(t *testing.T) {
	var createCalls atomic.Int32
	var downstreamNos []string
	fixture, closeServer := setupBalanceTestProcurement(t, "PROC-TOPUP-001", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var payload map[string]any
		_ = json.Unmarshal(body, &payload)
		if no, _ := payload["downstream_order_no"].(string); no != "" {
			downstreamNos = append(downstreamNos, no)
		}
		w.Header().Set("Content-Type", "application/json")
		if createCalls.Add(1) == 1 {
			w.WriteHeader(http.StatusPaymentRequired)
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error_code": "insufficient_balance", "error_message": "balance not enough"})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"ok": true, "order_id": 999, "order_no": "UP-999", "status": "paid", "amount": "50.00", "currency": "CNY",
		})
	})
	defer closeServer()
	svc := newTestProcurementService(fixture.db, fixture.connSvc)

	if err := svc.SubmitToUpstream(fixture.proc.ID); err != nil {
		t.Fatalf("first submit: %v", err)
	}
	var updated ProcurementOrder
	fixture.db.First(&updated, fixture.proc.ID)
	if updated.Status != constants.ProcurementStatusWaitingBalance {
		t.Fatalf("expected waiting_balance, got %q", updated.Status)
	}

	// 模拟充值到账后队列重试触发的再次提交
	if err := svc.SubmitToUpstream(fixture.proc.ID); err != nil {
		t.Fatalf("resume submit: %v", err)
	}
	fixture.db.First(&updated, fixture.proc.ID)
	if updated.Status != constants.ProcurementStatusAccepted || updated.UpstreamOrderID != 999 {
		t.Fatalf("expected accepted with upstream 999, got status=%q upstream=%d", updated.Status, updated.UpstreamOrderID)
	}
	if len(downstreamNos) != 2 || downstreamNos[0] != fixture.order.OrderNo || downstreamNos[1] != fixture.order.OrderNo {
		t.Fatalf("idempotency key downstream_order_no must be stable, got %v", downstreamNos)
	}
}

// payment_failed 形态（建单后扣款失败、上游自动取消并回单号）：取消单号
// 落库进等待态；续跑前先查上游单状态（canceled）再用同一幂等键重下，
// 不双扣。
func TestSubmitToUpstream_PaymentFailedCanceled_RecordsAndResumes(t *testing.T) {
	var createCalls, getCalls atomic.Int32
	fixture, closeServer := setupBalanceTestProcurement(t, "PROC-PAYFAIL-001", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			getCalls.Add(1)
			json.NewEncoder(w).Encode(map[string]any{
				"ok": true, "order_id": 555, "order_no": "UP-555", "status": "canceled", "amount": "50.00", "currency": "CNY",
			})
			return
		}
		if createCalls.Add(1) == 1 {
			json.NewEncoder(w).Encode(map[string]any{
				"ok": false, "order_id": 555, "order_no": "UP-555", "status": "canceled",
				"error_code": "payment_failed", "error_message": "wallet payment failed: insufficient balance",
			})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"ok": true, "order_id": 556, "order_no": "UP-556", "status": "paid", "amount": "50.00", "currency": "CNY",
		})
	})
	defer closeServer()
	svc := newTestProcurementService(fixture.db, fixture.connSvc)

	if err := svc.SubmitToUpstream(fixture.proc.ID); err != nil {
		t.Fatalf("first submit: %v", err)
	}
	var updated ProcurementOrder
	fixture.db.First(&updated, fixture.proc.ID)
	if updated.Status != constants.ProcurementStatusWaitingBalance || updated.UpstreamOrderID != 555 {
		t.Fatalf("expected waiting_balance with canceled upstream order recorded, got status=%q upstream=%d",
			updated.Status, updated.UpstreamOrderID)
	}

	if err := svc.SubmitToUpstream(fixture.proc.ID); err != nil {
		t.Fatalf("resume submit: %v", err)
	}
	fixture.db.First(&updated, fixture.proc.ID)
	if updated.Status != constants.ProcurementStatusAccepted || updated.UpstreamOrderID != 556 {
		t.Fatalf("expected accepted with new upstream 556, got status=%q upstream=%d", updated.Status, updated.UpstreamOrderID)
	}
	if getCalls.Load() != 1 {
		t.Fatalf("resume must verify existing upstream order once, got %d GETs", getCalls.Load())
	}
}

// 重投前核实发现上游已有活单（已付款）：直接接管轮询，绝不新建第二单。
func TestSubmitToUpstream_ExistingLiveUpstreamOrder_NotResubmitted(t *testing.T) {
	var createCalls atomic.Int32
	fixture, closeServer := setupBalanceTestProcurement(t, "PROC-LIVE-001", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			json.NewEncoder(w).Encode(map[string]any{
				"ok": true, "order_id": 777, "order_no": "UP-777", "status": "paid", "amount": "50.00", "currency": "CNY",
			})
			return
		}
		createCalls.Add(1)
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "order_id": 778, "order_no": "UP-778"})
	})
	defer closeServer()
	fixture.db.Model(fixture.proc).Updates(map[string]interface{}{
		"status":            constants.ProcurementStatusWaitingBalance,
		"upstream_order_id": uint(777),
		"upstream_order_no": "UP-777",
	})
	queue := &stubProcurementQueue{}
	svc := newTestProcurementServiceWithStubs(fixture.db, fixture.connSvc, queue, nil)

	if err := svc.SubmitToUpstream(fixture.proc.ID); err != nil {
		t.Fatalf("SubmitToUpstream: %v", err)
	}
	if createCalls.Load() != 0 {
		t.Fatalf("must not create a second upstream order, got %d creates", createCalls.Load())
	}
	var updated ProcurementOrder
	fixture.db.First(&updated, fixture.proc.ID)
	if updated.Status != constants.ProcurementStatusAccepted || updated.UpstreamOrderID != 777 {
		t.Fatalf("expected accepted adopting upstream 777, got status=%q upstream=%d", updated.Status, updated.UpstreamOrderID)
	}
	if len(queue.polls) != 1 {
		t.Fatalf("expected poll enqueued for adopted order, got %v", queue.polls)
	}
}

// 等待窗口超限（retry_count 达上限）：转 rejected、回退本地订单、
// 告警文案写明需人工介入。
func TestSubmitToUpstream_WaitingBalanceCapExhausted_RejectsForManual(t *testing.T) {
	fixture, closeServer := setupBalanceTestProcurement(t, "PROC-CAP-001", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error_code": "insufficient_balance", "error_message": "balance not enough"})
	})
	defer closeServer()
	// waitingBalanceMaxRetries = 576（约 48 小时窗口）
	fixture.db.Model(fixture.proc).Updates(map[string]interface{}{
		"status": constants.ProcurementStatusWaitingBalance, "retry_count": 576,
	})
	notifier := &stubFailureNotifier{}
	svc := newTestProcurementServiceWithStubs(fixture.db, fixture.connSvc, nil, notifier)

	if err := svc.SubmitToUpstream(fixture.proc.ID); err == nil {
		t.Fatal("expected rejection error after waiting cap")
	}
	var updated ProcurementOrder
	fixture.db.First(&updated, fixture.proc.ID)
	if updated.Status != constants.ProcurementStatusRejected {
		t.Fatalf("expected rejected, got %q", updated.Status)
	}
	if !strings.Contains(updated.ErrorMessage, "manual intervention required") {
		t.Fatalf("error must say manual intervention required, got %q", updated.ErrorMessage)
	}
	var updatedOrder orderdomain.Order
	fixture.db.First(&updatedOrder, fixture.order.ID)
	if updatedOrder.Status != constants.OrderStatusPaid {
		t.Fatalf("order must roll back to paid, got %q", updatedOrder.Status)
	}
}

// 亏损单（实付100 < 成本120）禁止采购：不上游、不扣款，采购单 rejected 转人工。
func TestSubmitToUpstream_LossGuardBlocks(t *testing.T) {
	db := setupProcurementTestDB(t)
	order := createProcTestOrder(t, db, "PROC-LOSS-001", constants.OrderStatusPaid, constants.FulfillmentTypeUpstream)
	db.Model(&orderdomain.OrderItem{}).Where("order_id = ?", order.ID).
		Update("cost_price", money.FromDecimal(decimal.NewFromInt(120)))

	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	connSvc := newTestSiteConnectionService(db, "test-key", t.TempDir())
	conn, err := connSvc.Create(siteconnectionapp.CreateInput{
		Name: "test-upstream", BaseURL: server.URL, ApiKey: "key", ApiSecret: "secret",
		Protocol: constants.ConnectionProtocolDujiaoNext,
	})
	if err != nil {
		t.Fatalf("create connection: %v", err)
	}
	proc := createTestProcurementOrder(t, db, conn.ID, order.ID, order.OrderNo, "pending")
	svc := newTestProcurementService(db, connSvc)
	if err := svc.SubmitToUpstream(proc.ID); err != nil {
		t.Fatalf("SubmitToUpstream: %v", err)
	}
	if hits.Load() != 0 {
		t.Fatalf("upstream must not be called for loss order, hits=%d", hits.Load())
	}
	var updated ProcurementOrder
	db.First(&updated, proc.ID)
	if updated.Status != constants.ProcurementStatusRejected {
		t.Fatalf("expected rejected, got %q", updated.Status)
	}
	if !strings.Contains(updated.ErrorMessage, "loss guard") {
		t.Fatalf("error_message should mention loss guard, got %q", updated.ErrorMessage)
	}
}
