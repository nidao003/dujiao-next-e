package contract

import "errors"

var (
	ErrNotFound           = errors.New("procurement order not found")
	ErrExists             = errors.New("procurement order already exists")
	ErrStatusInvalid      = errors.New("procurement order status invalid")
	ErrOrderNotFound      = errors.New("order not found")
	ErrConnectionNotFound = errors.New("site connection not found")
	// ErrUpstreamCancelRefused 上游拒绝取消（订单已在上游付款），需到上游申请退款
	ErrUpstreamCancelRefused = errors.New("upstream refused to cancel order")
	// ErrEmptyDelivery 上游报告已交付但交付内容为空（payload 与 delivery_data 皆空）：
	// 采购单保持非终态等待重拉，回调方据此回 ok=false 触发上游重试
	ErrEmptyDelivery = errors.New("upstream reported delivered with empty fulfillment")
)
