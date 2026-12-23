package application

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/dujiao-next/internal/cache"
	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/logger"
	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
)

// HandleUpstreamCallback 处理上游回调通知
func (s *Service) HandleUpstreamCallback(procurementOrderID uint, upstreamStatus string, fulfillment *procurementcontract.Fulfillment) error {
	procOrder, err := s.procRepo.GetByID(procurementOrderID)
	if err != nil {
		return fmt.Errorf("load procurement order: %w", err)
	}
	if procOrder == nil {
		return procurementcontract.ErrNotFound
	}

	now := time.Now()
	upstreamStatus = strings.ToLower(strings.TrimSpace(upstreamStatus))

	// 状态机守卫：已进入终态的采购单不再接受交付 / 取消回调
	if !isUpstreamTransitionAllowed(procOrder.Status, upstreamStatus) {
		// 例外：已 fulfilled 的采购单收到带真实内容的交付时，只做空行回填
		// （历史空交付行自愈），不改状态、不重复通知。已有非空内容时
		// DeliverUpstreamOrder 不覆盖，本地订单已退款/取消时不写入。
		if (procOrder.Status == constants.ProcurementStatusFulfilled ||
			procOrder.Status == constants.ProcurementStatusCompleted) &&
			(upstreamStatus == "delivered" || upstreamStatus == "completed" || upstreamStatus == "fulfilled") &&
			!fulfillment.IsEmpty() && s.orderLifecycle != nil {
			if _, err := s.createUpstreamFulfillment(procOrder.LocalOrderID, fulfillment, now); err != nil {
				return err
			}
			if strings.TrimSpace(procOrder.UpstreamPayload) == "" {
				_, _ = s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, procOrder.Status, map[string]interface{}{
					"upstream_payload": fulfillment.StoredPayload(),
					"updated_at":       now,
				})
			}
			logger.Infow("procurement_empty_fulfillment_backfilled",
				"procurement_order_id", procOrder.ID,
				"local_order_id", procOrder.LocalOrderID,
			)
			return nil
		}
		logger.Warnw("procurement_callback_transition_rejected",
			"procurement_order_id", procOrder.ID,
			"current_status", procOrder.Status,
			"upstream_status", upstreamStatus,
		)
		return nil
	}

	switch upstreamStatus {
	case "delivered", "completed", "fulfilled":
		// 空交付护栏（回调 / 轮询 / 巡检三路共用入口）：上游报已交付但交付内容
		// 为空时不置订单 delivered、不置采购单 fulfilled——一旦进入终态，状态机
		// 会拒绝后续带真实数据的交付，空交付将被永久钉死。保持当前状态等待重拉，
		// 返回错误让回调方回 ok=false 触发上游重试；轮询路径据此显式 requeue。
		if fulfillment.IsEmpty() {
			age := now.Sub(procOrder.CreatedAt)
			escalated := age > 24*time.Hour
			logger.Warnw("procurement_empty_delivery_blocked",
				"procurement_order_id", procOrder.ID,
				"local_order_id", procOrder.LocalOrderID,
				"upstream_order_no", procOrder.UpstreamOrderNo,
				"current_status", procOrder.Status,
				"age", age.String(),
				"escalated", escalated,
			)
			_, _ = s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, procOrder.Status, map[string]interface{}{
				"error_message": "upstream reported delivered with empty fulfillment; waiting for redelivery",
				"updated_at":    now,
			})
			// 告警节流：同单每小时至多一条，超 24 小时升级为需人工介入（独立节流键，
			// 不被先前的普通告警吞掉）。年龄以采购单创建时间计，避免每次重拉刷新
			// updated_at 让超时永远达不到。
			alertKind := "empty_delivery"
			alertMessage := "upstream reported delivered with empty fulfillment; order kept open and will be re-polled automatically"
			if escalated {
				alertKind = "empty_delivery_escalated"
				alertMessage = fmt.Sprintf("upstream fulfillment still empty %s after procurement creation; manual intervention required", age.Round(time.Hour))
			}
			alertKey := fmt.Sprintf("procurement:%s_alert:%d", alertKind, procOrder.ID)
			throttled := false
			if last, ok := s.alertLastSent.Load(alertKey); ok {
				if lastSent, ok := last.(time.Time); ok && now.Sub(lastSent) < time.Hour {
					throttled = true
				}
			}
			if !throttled {
				if first, cacheErr := cache.SetNX(context.Background(), alertKey, "1", time.Hour); cacheErr != nil || first {
					s.alertLastSent.Store(alertKey, now)
					s.notifyProcurementFailure(procOrder, alertMessage)
				}
			}
			return fmt.Errorf("%w: procurement %d", procurementcontract.ErrEmptyDelivery, procOrder.ID)
		}
		// 先在一个事务里复核本地订单、写交付记录并置为已交付（幂等），再推进采购单状态；
		// 写入失败时采购单保持非终态以便上游重试
		delivered := true
		if s.orderLifecycle != nil {
			var err error
			delivered, err = s.createUpstreamFulfillment(procOrder.LocalOrderID, fulfillment, now)
			if err != nil {
				logger.Warnw("procurement_create_fulfillment_failed",
					"procurement_order_id", procOrder.ID,
					"local_order_id", procOrder.LocalOrderID,
					"error", err,
				)
				return err
			}
		}

		// 更新采购单状态。upstream_payload 存 StoredPayload：payload 为空白而
		// delivery_data 非空时同步其 JSON，避免交付内容只剩一份拷贝。
		updates := map[string]interface{}{
			"updated_at":    now,
			"error_message": "",
		}
		if fulfillment != nil {
			updates["upstream_payload"] = fulfillment.StoredPayload()
		}
		fulfilled, err := s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, constants.ProcurementStatusFulfilled, updates)
		if err != nil {
			return fmt.Errorf("update procurement status: %w", err)
		}
		if !fulfilled {
			// 回调与轮询/巡检并发：已由另一路径完成交付，避免重复通知
			return nil
		}

		if !delivered {
			// 本地订单已全额退款或取消：上游货已到但不能再发给买家。
			// 交付内容只留在采购单上，交给管理员人工处理（向上游申请退款等）。
			logger.Warnw("procurement_fulfilled_after_local_refund",
				"procurement_order_id", procOrder.ID,
				"local_order_id", procOrder.LocalOrderID,
			)
			s.notifyProcurementFailure(procOrder, "upstream delivered after local order was refunded or canceled")
			return nil
		}

		// 如果有父订单，同步父订单状态
		localOrder, _ := s.orderRepo.GetByID(procOrder.LocalOrderID)
		if localOrder != nil && localOrder.ParentID != nil && s.orderLifecycle != nil {
			if status, syncErr := s.orderLifecycle.SyncParentStatus(*localOrder.ParentID, now); syncErr != nil {
				logger.Warnw("procurement_sync_parent_status_failed",
					"procurement_order_id", procOrder.ID,
					"parent_order_id", *localOrder.ParentID,
					"error", syncErr,
				)
			} else {
				if status == "" {
					status = constants.OrderStatusDelivered
				}
				if status != constants.OrderStatusCanceled {
					_, _ = s.orderLifecycle.EnqueueStatusEmail(*localOrder.ParentID, status)
				}
			}
		} else if localOrder != nil && s.orderLifecycle != nil {
			_, _ = s.orderLifecycle.EnqueueStatusEmail(localOrder.ID, constants.OrderStatusDelivered)
		}

		// 触发下游回调（多级连跳：本站作为中间节点，通知下游交付完成）
		if s.downstreamCallback != nil {
			s.downstreamCallback.EnqueueCallback(procOrder.LocalOrderID)
			// 如果有父订单，也通知父订单的下游
			if localOrder != nil && localOrder.ParentID != nil {
				s.downstreamCallback.EnqueueCallback(*localOrder.ParentID)
			}
		}

		// 通知 Bot 订单已交付
		if s.botNotifier != nil && localOrder != nil {
			notifyOrderID := localOrder.ID
			if localOrder.ParentID != nil {
				notifyOrderID = *localOrder.ParentID
			}
			go s.botNotifier.NotifyBotOrderFulfilled(localOrder.UserID, notifyOrderID)
		}

		logger.Infow("procurement_order_fulfilled",
			"procurement_order_id", procOrder.ID,
			"local_order_id", procOrder.LocalOrderID,
		)

	case "canceled":
		updates := map[string]interface{}{
			"updated_at": now,
		}
		canceled, err := s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, constants.ProcurementStatusCanceled, updates)
		if err != nil {
			return fmt.Errorf("update procurement status: %w", err)
		}
		if !canceled {
			return nil
		}

		// 回退本地订单状态并通知管理员
		s.rollbackLocalOrderOnProcurementFailure(procOrder, "upstream canceled order")

		logger.Infow("procurement_order_canceled_by_upstream",
			"procurement_order_id", procOrder.ID,
			"local_order_id", procOrder.LocalOrderID,
		)
	case "refunded", "partially_refunded":
		updates := map[string]interface{}{
			"updated_at": now,
		}
		if fulfillment != nil && !fulfillment.IsEmpty() {
			updates["upstream_payload"] = fulfillment.StoredPayload()
		}
		targetStatus := constants.ProcurementStatusPartiallyRefunded
		if upstreamStatus == "refunded" {
			targetStatus = constants.ProcurementStatusRefunded
		}
		if _, err := s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, targetStatus, updates); err != nil {
			return fmt.Errorf("update procurement status: %w", err)
		}
		logger.Infow("procurement_order_refunded",
			"procurement_order_id", procOrder.ID,
			"local_order_id", procOrder.LocalOrderID,
			"upstream_status", upstreamStatus,
			"local_status", targetStatus,
		)

	default:
		logger.Warnw("procurement_unknown_upstream_status",
			"procurement_order_id", procOrder.ID,
			"upstream_status", upstreamStatus,
		)
	}

	return nil
}

// createUpstreamFulfillment 复核本地订单后写入上游交付记录并置为已交付；订单已退款/取消时返回 false
func (s *Service) createUpstreamFulfillment(orderID uint, uf *procurementcontract.Fulfillment, now time.Time) (bool, error) {
	return s.orderLifecycle.DeliverUpstreamOrder(orderID, uf, now)
}

// isUpstreamTransitionAllowed 上游回调允许的采购单状态转换：
// 已交付、已全额退款、已取消的采购单不再接受 delivered / canceled；
// 退款类回调基本不受限（部分退款可能先于交付到达），但全额退款是终态，
// 迟到的部分退款通知不能把它降级，否则采购单又能接收交付。
func isUpstreamTransitionAllowed(current, upstreamStatus string) bool {
	switch upstreamStatus {
	case "partially_refunded":
		return current != constants.ProcurementStatusRefunded
	case "delivered", "completed", "fulfilled", "canceled":
		switch current {
		case constants.ProcurementStatusFulfilled, constants.ProcurementStatusCompleted,
			constants.ProcurementStatusRefunded, constants.ProcurementStatusCanceled:
			return false
		}
	}
	return true
}
