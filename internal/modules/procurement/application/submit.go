package application

import (
	"context"
	"fmt"
	"maps"
	"strconv"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/logger"
	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
	"github.com/dujiao-next/internal/shared/lossguard"

	"github.com/shopspring/decimal"
)

// 上游钱包余额不足的等待上限与最小重试间隔：充值多为人工操作，给足约 48 小时
// 窗口（576 次 × 至少 5 分钟），到账后下一次重试自动成单；超限转 rejected
// 并告警人工。间隔取连接重试配置与最小间隔的较大者，避免高频打上游。
const (
	waitingBalanceMaxRetries = 576
	waitingBalanceMinDelay   = 5 * time.Minute
)

// SubmitToUpstream Worker 调用：向上游站点提交采购单
func (s *Service) SubmitToUpstream(procurementOrderID uint) error {
	procOrder, err := s.procRepo.GetByID(procurementOrderID)
	if err != nil {
		return fmt.Errorf("load procurement order: %w", err)
	}
	if procOrder == nil {
		return procurementcontract.ErrNotFound
	}

	// 校验状态（waiting_balance 为余额不足等待充值，非终态，可重新提交）
	if procOrder.Status != constants.ProcurementStatusPending &&
		procOrder.Status != constants.ProcurementStatusFailed &&
		procOrder.Status != constants.ProcurementStatusWaitingBalance {
		return procurementcontract.ErrStatusInvalid
	}

	// 获取连接和适配器
	connection, err := s.connections.Open(procOrder.ConnectionID)
	if err != nil {
		s.markProcurementError(procOrder, fmt.Sprintf("load connection failed: %v", err))
		return fmt.Errorf("load connection: %w", err)
	}
	if connection == nil {
		s.rejectProcurement(procOrder, fmt.Sprintf("connection %d not found", procOrder.ConnectionID))
		return nil // 永久性错误，不重试
	}

	// 加载本地订单获取 SKU 信息
	localOrder, err := s.orderRepo.GetByID(procOrder.LocalOrderID)
	if err != nil {
		s.markProcurementError(procOrder, fmt.Sprintf("load local order failed: %v", err))
		return fmt.Errorf("load local order: %w", err)
	}
	if localOrder == nil {
		s.rejectProcurement(procOrder, fmt.Sprintf("local order %d not found", procOrder.LocalOrderID))
		return nil // 永久性错误，不重试
	}
	// 本地订单已退款/取消等不再需要采购（如巡检补投的历史积压单），不能再去上游扣款
	if localOrder.Status != constants.OrderStatusPaid && localOrder.Status != constants.OrderStatusFulfilling {
		s.rejectProcurement(procOrder, fmt.Sprintf("local order %d status %s no longer needs procurement", localOrder.ID, localOrder.Status))
		return nil // 永久性错误，不重试
	}
	if len(localOrder.Items) == 0 {
		s.rejectProcurement(procOrder, fmt.Sprintf("local order %d has no items", localOrder.ID))
		return nil // 永久性错误，不重试
	}
	item := localOrder.Items[0]

	// 亏损护栏：尚未在上游成单时，实付扣成本/返利/通道费后利润低于阈值
	// 禁止采购（不扣上游），转人工：客服告知没货，退款由管理员确认
	// （站内余额或人工原路，不自动退支付宝）。已成上游单的不拦，避免已扣款搁浅。
	if procOrder.UpstreamOrderID == 0 {
		if blocked, msg := s.lossGuardBlocked(localOrder, item); blocked {
			s.rejectProcurement(procOrder, msg)
			return nil
		}
	}

	// acceptUpstreamOrder 把已在上游成单的采购单推进到 accepted 并入队轮询。
	// 下单成功、上游已有活单（重投前核实 / 失败响应带活单）三路共用。
	acceptUpstreamOrder := func(upstreamOrderID uint, upstreamOrderNo, amount, currency string) (bool, error) {
		now := time.Now()
		upstreamFields := map[string]interface{}{
			"upstream_order_id": upstreamOrderID,
			"upstream_order_no": upstreamOrderNo,
			"updated_at":        now,
		}
		// 金额/币别为空时不写：空串落进 decimal 列会让后续读取扫描失败
		if strings.TrimSpace(amount) != "" {
			upstreamFields["upstream_amount"] = amount
		}
		if strings.TrimSpace(currency) != "" {
			upstreamFields["upstream_currency"] = currency
		}
		updates := maps.Clone(upstreamFields)
		updates["error_message"] = ""
		updates["retry_count"] = 0
		accepted, err := s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, constants.ProcurementStatusAccepted, updates)
		if err != nil {
			return false, fmt.Errorf("update procurement status: %w", err)
		}
		if !accepted {
			return false, s.recordUpstreamOrderAfterStatusChanged(procOrder.ID, upstreamOrderNo, upstreamFields)
		}
		logger.Infow("procurement_order_accepted",
			"procurement_order_id", procOrder.ID,
			"upstream_order_id", upstreamOrderID,
			"upstream_order_no", upstreamOrderNo,
		)
		// 更新本地订单状态为 fulfilling（并发窗口说明见原成功路径注释：
		// 回调恰好落在两步之间时仍可能回退为 fulfilling，窗口仅两条语句）。
		_ = s.orderRepo.UpdateStatus(localOrder.ID, constants.OrderStatusFulfilling, map[string]interface{}{
			"updated_at": now,
		})
		// 入队轮询任务（30s 延迟，作为回调的 fallback）
		if s.queue != nil {
			_ = s.queue.EnqueuePoll(procOrder.ID, 30*time.Second)
		}
		return true, nil
	}

	// 重投前幂等核实：采购单已记录上游订单号（余额不足时上游建单后自动取消
	// 的单号，或响应丢失的活单）时，先查上游订单状态再决定是否重新下单。
	// 上游下单本身以 downstream_order_no + trace_id 为幂等键（同键重复提交
	// 返回已有单、已取消旧单允许同号重下），这里再加一层显式核实防双扣：
	// 活单直接接管轮询，绝不新建第二单；查不到状态时宁可重试也不盲目下单。
	if procOrder.UpstreamOrderID != 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		detail, err := connection.GetOrder(ctx, procOrder.UpstreamOrderID)
		cancel()
		if err != nil {
			return s.handleSubmitFailure(procOrder, connection,
				fmt.Sprintf("verify existing upstream order failed: %v", err), true,
				procOrder.Status == constants.ProcurementStatusWaitingBalance, nil)
		}
		upstreamOrderID := detail.OrderID
		if upstreamOrderID == 0 {
			upstreamOrderID = procOrder.UpstreamOrderID
		}
		upstreamOrderNo := detail.OrderNo
		if upstreamOrderNo == "" {
			upstreamOrderNo = procOrder.UpstreamOrderNo
		}
		switch strings.ToLower(strings.TrimSpace(detail.Status)) {
		case "canceled", "cancelled", "refunded":
			// 上游旧单已取消/已退款，不会再扣款，继续用同一幂等键重新下单
		case "delivered", "completed", "fulfilled":
			accepted, err := acceptUpstreamOrder(upstreamOrderID, upstreamOrderNo, detail.Amount, detail.Currency)
			if err != nil || !accepted {
				return err
			}
			// 轮询已入队；空交付被护栏拦下时轮询链仍在，错误照常返回
			return s.HandleUpstreamCallback(procOrder.ID, "delivered", detail.Fulfillment)
		case "paid", "fulfilling", "pending_payment", "partially_delivered",
			"partially_refunded", "accepted", "submitted", "processing":
			_, err := acceptUpstreamOrder(upstreamOrderID, upstreamOrderNo, detail.Amount, detail.Currency)
			return err
		default:
			return s.handleSubmitFailure(procOrder, connection,
				fmt.Sprintf("existing upstream order %d in unknown status %q; not resubmitting", procOrder.UpstreamOrderID, detail.Status),
				true, procOrder.Status == constants.ProcurementStatusWaitingBalance, nil)
		}
	}

	// 查找 SKU 映射
	upstreamSKUID, found, err := s.skuMapRepo.FindUpstreamSKUID(item.SKUID)
	if err != nil {
		s.markProcurementError(procOrder, fmt.Sprintf("lookup sku mapping failed: %v", err))
		return fmt.Errorf("lookup sku mapping: %w", err)
	}
	if !found {
		s.rejectProcurement(procOrder, fmt.Sprintf("no sku mapping for local sku %d", item.SKUID))
		return nil // 永久性错误，不重试
	}

	// 构建上游请求
	req := procurementcontract.CreateOrderRequest{
		SKUID:             upstreamSKUID,
		Quantity:          item.Quantity,
		DownstreamOrderNo: localOrder.OrderNo,
		TraceID:           procOrder.TraceID,
		CallbackURL:       connection.CallbackURL(),
	}

	// 传递人工表单数据（如有）
	if len(item.ManualFormSubmissionJSON) > 0 {
		req.ManualFormData = item.ManualFormSubmissionJSON
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := connection.CreateOrder(ctx, req)
	if err != nil {
		return s.handleSubmitFailure(procOrder, connection, fmt.Sprintf("upstream request error: %v", err), true,
			procOrder.Status == constants.ProcurementStatusWaitingBalance, nil)
	}

	if !resp.OK {
		errMsg := resp.ErrorMessage
		if errMsg == "" {
			errMsg = resp.ErrorCode
		}
		// 余额不足两形态：建单前校验失败（402 insufficient_balance，无上游单号）
		// 与建单后钱包扣款失败（ok=false payment_failed，带已自动取消的上游单号）。
		// 两者都进 waiting_balance 等待充值后自动重试，不再直接 rejected 终态。
		code := strings.ToLower(strings.TrimSpace(resp.ErrorCode))
		waitingBalance := code == "insufficient_balance" || code == "payment_failed"
		// 失败响应带上游单号时一并落库：重投前靠它核实上游状态防双扣，也便于对账
		var extra map[string]interface{}
		if resp.OrderID != 0 {
			extra = map[string]interface{}{
				"upstream_order_id": resp.OrderID,
				"upstream_order_no": resp.OrderNo,
			}
			if strings.TrimSpace(resp.Amount) != "" {
				extra["upstream_amount"] = resp.Amount
			}
			if strings.TrimSpace(resp.Currency) != "" {
				extra["upstream_currency"] = resp.Currency
			}
			// 失败响应却带活单（已付款/已交付）：上游其实已成单，直接接管轮询，
			// 绝不重新下单造成重复采购/重复扣款
			switch strings.ToLower(strings.TrimSpace(resp.Status)) {
			case "paid", "fulfilling", "pending_payment", "partially_delivered",
				"partially_refunded", "accepted", "submitted", "processing",
				"delivered", "completed", "fulfilled":
				_, err := acceptUpstreamOrder(resp.OrderID, resp.OrderNo, resp.Amount, resp.Currency)
				return err
			}
		}
		return s.handleSubmitFailure(procOrder, connection, errMsg, isRetryableErrorCode(resp.ErrorCode), waitingBalance, extra)
	}

	// 成功：更新状态，重置 retry_count 用于轮询阶段
	_, err = acceptUpstreamOrder(resp.OrderID, resp.OrderNo, resp.Amount, resp.Currency)
	return err
}

// markProcurementError 记录错误信息但不改变状态（用于瞬态错误，asynq 可重试）
func (s *Service) markProcurementError(procOrder *procurementdomain.Order, errMsg string) {
	now := time.Now()
	_, _ = s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, procOrder.Status, map[string]interface{}{
		"error_message": errMsg,
		"updated_at":    now,
	})
	logger.Warnw("procurement_prepare_error",
		"procurement_order_id", procOrder.ID,
		"error", errMsg,
	)
}

// rejectProcurement 将采购单标记为 rejected（用于永久性配置错误，不值得重试）
// 同时回退本地订单状态并通知管理员
func (s *Service) rejectProcurement(procOrder *procurementdomain.Order, errMsg string) {
	now := time.Now()
	rejected, _ := s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, constants.ProcurementStatusRejected, map[string]interface{}{
		"error_message": errMsg,
		"updated_at":    now,
	})
	if !rejected {
		return
	}
	logger.Warnw("procurement_rejected_config_error",
		"procurement_order_id", procOrder.ID,
		"error", errMsg,
	)
	s.rollbackLocalOrderOnProcurementFailure(procOrder, errMsg)
}

// recordUpstreamOrderAfterStatusChanged 上游已成单，但采购单在请求途中被回调推进（如秒发卡密）或被管理员取消：
// 不回退状态，只补记上游订单号，否则对账与上游退款同步会跳过这单；被取消的需告警人工处理。
func (s *Service) recordUpstreamOrderAfterStatusChanged(id uint, upstreamOrderNo string, fields map[string]interface{}) error {
	current, err := s.procRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("reload procurement order: %w", err)
	}
	if current == nil {
		return procurementcontract.ErrNotFound
	}
	if _, err := s.procRepo.UpdateStatus(id, current.Status, current.Status, fields); err != nil {
		return fmt.Errorf("record upstream order: %w", err)
	}
	if current.Status == constants.ProcurementStatusCanceled {
		logger.Errorw("procurement_canceled_but_upstream_created",
			"procurement_order_id", id,
			"upstream_order_no", upstreamOrderNo,
		)
		s.notifyProcurementFailure(current, fmt.Sprintf("procurement canceled locally but upstream order %s was created and paid", upstreamOrderNo))
		return nil
	}
	logger.Infow("procurement_accept_skipped_status_changed", "procurement_order_id", id, "status", current.Status)
	return nil
}

// rollbackLocalOrderOnProcurementFailure 采购单终态失败时回退本地订单状态并通知管理员
func (s *Service) rollbackLocalOrderOnProcurementFailure(procOrder *procurementdomain.Order, errMsg string) {
	localOrder, err := s.orderRepo.GetByID(procOrder.LocalOrderID)
	if err != nil || localOrder == nil {
		return
	}
	if localOrder.Status == constants.OrderStatusFulfilling {
		now := time.Now()
		_ = s.orderRepo.UpdateStatus(localOrder.ID, constants.OrderStatusPaid, map[string]interface{}{
			"updated_at": now,
		})
		// 如果是子订单，同步父订单状态
		if localOrder.ParentID != nil && s.orderLifecycle != nil {
			_, _ = s.orderLifecycle.SyncParentStatus(*localOrder.ParentID, now)
		}
		logger.Infow("procurement_failure_order_rolled_back",
			"procurement_order_id", procOrder.ID,
			"local_order_id", localOrder.ID,
			"from_status", constants.OrderStatusFulfilling,
			"to_status", constants.OrderStatusPaid,
		)
	}
	s.notifyProcurementFailure(procOrder, errMsg)
}

// notifyProcurementFailure 发送采购失败异常告警
func (s *Service) notifyProcurementFailure(procOrder *procurementdomain.Order, errMsg string) {
	if s.notifications == nil {
		return
	}
	_ = s.notifications.NotifyFailure(procOrder, errMsg)
}

// handleSubmitFailure 处理提交失败。waitingBalance 为真时（上游钱包余额不足）
// 进 waiting_balance 等待态：带上限与退避自动重试，充值到账后下一次重试
// 自动成单交付；超限才 rejected 并告警人工。extra 为失败响应携带的需落库
// 字段（如已取消的上游单号），各分支一并写入。
func (s *Service) handleSubmitFailure(procOrder *procurementdomain.Order, connection procurementcontract.UpstreamConnection, errMsg string, retryable bool, waitingBalance bool, extra map[string]interface{}) error {
	now := time.Now()

	if waitingBalance && procOrder.RetryCount < waitingBalanceMaxRetries {
		intervals := parseRetryIntervals(connection.RetryIntervals())
		idx := procOrder.RetryCount
		if idx >= len(intervals) {
			idx = len(intervals) - 1
		}
		delay := intervals[idx]
		if delay < waitingBalanceMinDelay {
			delay = waitingBalanceMinDelay
		}
		nextRetry := now.Add(delay)

		updates := map[string]interface{}{
			"retry_count":   procOrder.RetryCount + 1,
			"next_retry_at": &nextRetry,
			"error_message": errMsg,
			"updated_at":    now,
		}
		maps.Copy(updates, extra)
		waiting, err := s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, constants.ProcurementStatusWaitingBalance, updates)
		if err != nil {
			return fmt.Errorf("update procurement status (waiting_balance): %w", err)
		}
		if !waiting {
			return nil
		}

		logger.Warnw("procurement_waiting_balance",
			"procurement_order_id", procOrder.ID,
			"retry_count", procOrder.RetryCount+1,
			"next_retry_at", nextRetry,
			"error", errMsg,
		)

		// 首次进入等待态才告警（文案与实际行为一致：充值到账后自动续跑，
		// 无需人工重触发）；后续重试不重复告警防刷屏，超限 rejected 时再告警。
		if procOrder.Status != constants.ProcurementStatusWaitingBalance {
			s.notifyProcurementFailure(procOrder, fmt.Sprintf(
				"upstream wallet balance insufficient (%s); procurement waiting for top-up and will retry automatically", errMsg))
		}

		if s.queue != nil {
			if err := s.queue.EnqueueSubmit(procOrder.ID, delay); err != nil {
				logger.Warnw("procurement_enqueue_retry_failed", "procurement_order_id", procOrder.ID, "error", err)
			}
		}
		return nil
	}

	if !waitingBalance && retryable && procOrder.RetryCount < connection.RetryMax() {
		intervals := parseRetryIntervals(connection.RetryIntervals())
		idx := procOrder.RetryCount
		if idx >= len(intervals) {
			idx = len(intervals) - 1
		}
		delay := intervals[idx]
		nextRetry := now.Add(delay)

		updates := map[string]interface{}{
			"retry_count":   procOrder.RetryCount + 1,
			"next_retry_at": &nextRetry,
			"error_message": errMsg,
			"updated_at":    now,
		}
		maps.Copy(updates, extra)
		failed, err := s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, constants.ProcurementStatusFailed, updates)
		if err != nil {
			return fmt.Errorf("update procurement status (failed): %w", err)
		}
		if !failed {
			return nil
		}

		logger.Warnw("procurement_submit_failed_retryable",
			"procurement_order_id", procOrder.ID,
			"retry_count", procOrder.RetryCount+1,
			"next_retry_at", nextRetry,
			"error", errMsg,
		)

		// 按配置间隔延迟重试：上游超时可能仍在处理首个请求，立即重试会与之并发
		if s.queue != nil {
			if err := s.queue.EnqueueSubmit(procOrder.ID, delay); err != nil {
				logger.Warnw("procurement_enqueue_retry_failed", "procurement_order_id", procOrder.ID, "error", err)
			}
		}

		return nil
	}

	// 不可重试或已达上限：拒绝。余额等待超限的文案写明需人工介入。
	if waitingBalance {
		errMsg = fmt.Sprintf("upstream balance still insufficient after waiting window; manual intervention required: %s", errMsg)
	}
	updates := map[string]interface{}{
		"error_message": errMsg,
		"updated_at":    now,
	}
	maps.Copy(updates, extra)
	rejected, err := s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, constants.ProcurementStatusRejected, updates)
	if err != nil {
		return fmt.Errorf("update procurement status (rejected): %w", err)
	}
	if !rejected {
		return nil
	}

	logger.Warnw("procurement_submit_rejected",
		"procurement_order_id", procOrder.ID,
		"error", errMsg,
	)

	// 回退本地订单状态并通知管理员
	s.rollbackLocalOrderOnProcurementFailure(procOrder, errMsg)

	return fmt.Errorf("procurement rejected: %s", errMsg)
}

// isRetryableErrorCode 判断上游错误码是否可重试。余额不足两码
// （insufficient_balance / payment_failed）不在此列：它们走 waiting_balance
// 等待充值自动重试，见 handleSubmitFailure。
func isRetryableErrorCode(code string) bool {
	nonRetryable := map[string]bool{
		"product_unavailable":  true,
		"sku_unavailable":      true,
		"invalid_request":      true,
		"unauthorized":         true,
		"forbidden":            true,
		"duplicate_order":      true,
		"product_out_of_stock": true,
	}
	return !nonRetryable[strings.ToLower(strings.TrimSpace(code))]
}

// parseRetryIntervals 解析重试间隔配置（JSON 数组格式如 "[30,60,300]"）
func parseRetryIntervals(raw string) []time.Duration {
	raw = strings.TrimSpace(raw)
	// 移除方括号
	raw = strings.TrimPrefix(raw, "[")
	raw = strings.TrimSuffix(raw, "]")

	if raw == "" {
		return []time.Duration{30 * time.Second, 60 * time.Second, 300 * time.Second}
	}

	parts := strings.Split(raw, ",")
	intervals := make([]time.Duration, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		seconds, err := strconv.Atoi(part)
		if err != nil || seconds <= 0 {
			continue
		}
		intervals = append(intervals, time.Duration(seconds)*time.Second)
	}

	if len(intervals) == 0 {
		return []time.Duration{30 * time.Second, 60 * time.Second, 300 * time.Second}
	}
	return intervals
}

// lossGuardBlocked 计算订单利润，低于阈值返回拦截与告警文案。
// 读取返利/通道费失败时不拦截（宁放行不误拦已付正常单），但留日志。
func (s *Service) lossGuardBlocked(order *procurementdomain.LocalOrder, item procurementdomain.LocalOrderItem) (bool, string) {
	cfg := lossguard.FromEnv()
	if !cfg.Enabled {
		return false, ""
	}
	paid := order.TotalAmount.Decimal
	qty := item.Quantity
	if qty <= 0 {
		qty = 1
	}
	cost := item.CostPrice.Decimal.Mul(decimal.NewFromInt(int64(qty)))
	commission := decimal.Zero
	fee := cfg.FeeEstimate(paid)
	if s.lossGuard != nil {
		c, f, err := s.lossGuard.CommissionAndFee(order.ID, paid)
		if err != nil {
			logger.Warnw("procurement_loss_guard_read_failed", "order_id", order.ID, "error", err)
		} else {
			commission, fee = c, f
		}
	}
	res := cfg.Evaluate(paid, cost, commission, fee)
	if !res.Blocked {
		return false, ""
	}
	msg := fmt.Sprintf("loss guard blocked procurement: order %s paid %s cost %s commission %s fee %s profit %s < threshold %s; do not procure/deliver, tell customer out of stock, refund only after admin confirmation (wallet balance or manual original-route, no auto Alipay refund)",
		order.OrderNo, res.Paid, res.Cost, res.Commission, res.Fee, res.Profit, res.Threshold)
	logger.Warnw("procurement_loss_guard_blocked",
		"order_id", order.ID, "order_no", order.OrderNo,
		"paid", res.Paid.String(), "cost", res.Cost.String(),
		"commission", res.Commission.String(), "fee", res.Fee.String(),
		"profit", res.Profit.String(), "threshold", res.Threshold.String(),
	)
	return true, msg
}
