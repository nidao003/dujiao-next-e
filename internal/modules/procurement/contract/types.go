package contract

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

type ListFilter struct {
	ConnectionID    uint
	Status          string
	LocalOrderNo    string
	UpstreamOrderNo string
	CreatedFrom     *time.Time
	CreatedTo       *time.Time
	Page            int
	PageSize        int
}

type Fulfillment struct {
	Type         string
	Status       string
	Payload      string
	DeliveryData jsonmap.JSON
	DeliveredAt  *time.Time
}

// IsEmpty 判断交付内容是否实质为空：fulfillment 缺失，或 payload 为空白且
// delivery_data 实质为空（nil / 空对象 / 递归全为空值，如 {"note":""}）。
// 自动交付品正常形态是 payload 非空、delivery_data 为 null，不算空。
func (f *Fulfillment) IsEmpty() bool {
	if f == nil {
		return true
	}
	return strings.TrimSpace(f.Payload) == "" && deliveryDataValueIsEmpty(f.DeliveryData)
}

// StoredPayload 返回落入采购单 upstream_payload 的交付文本：payload 优先；
// payload 为空白而 delivery_data 实质非空时存其 JSON 序列化，避免交付内容
// 只剩 fulfillments.logistics_json 一份拷贝。fulfillments 仍是客户面正本。
func (f *Fulfillment) StoredPayload() string {
	if f == nil {
		return ""
	}
	if strings.TrimSpace(f.Payload) != "" {
		return f.Payload
	}
	if deliveryDataValueIsEmpty(f.DeliveryData) {
		return f.Payload
	}
	encoded, err := json.Marshal(f.DeliveryData)
	if err != nil {
		return f.Payload
	}
	return string(encoded)
}

func deliveryDataValueIsEmpty(value interface{}) bool {
	switch typed := value.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(typed) == ""
	case jsonmap.JSON:
		for _, item := range typed {
			if !deliveryDataValueIsEmpty(item) {
				return false
			}
		}
		return true
	case map[string]interface{}:
		for _, item := range typed {
			if !deliveryDataValueIsEmpty(item) {
				return false
			}
		}
		return true
	case []interface{}:
		for _, item := range typed {
			if !deliveryDataValueIsEmpty(item) {
				return false
			}
		}
		return true
	default:
		// 数字、布尔等标量即实质内容
		return false
	}
}

type CreateOrderRequest struct {
	SKUID             uint
	Quantity          int
	ManualFormData    jsonmap.JSON
	DownstreamOrderNo string
	TraceID           string
	CallbackURL       string
}

type CreateOrderResult struct {
	OK           bool
	OrderID      uint
	OrderNo      string
	Status       string
	Amount       string
	Currency     string
	ErrorCode    string
	ErrorMessage string
}

type UpstreamOrder struct {
	OrderID        uint
	OrderNo        string
	Status         string
	Amount         string
	RefundedAmount string
	Currency       string
	Fulfillment    *Fulfillment
	RefundRecords  []jsonmap.JSON
}

type UpstreamConnection interface {
	CallbackURL() string
	RetryMax() int
	RetryIntervals() string
	CreateOrder(ctx context.Context, request CreateOrderRequest) (*CreateOrderResult, error)
	GetOrder(ctx context.Context, orderID uint) (*UpstreamOrder, error)
	CancelOrder(ctx context.Context, orderID uint) error
}

// UseCase 是支付、HTTP、上游回调与 Worker 共享的正式采购应用契约。
type UseCase interface {
	CreateForOrder(orderID uint) error
	SubmitToUpstream(procurementOrderID uint) error
	PollUpstreamStatus(procurementOrderID uint) error
	SyncAcceptedOrders()
	HandleUpstreamCallback(procurementOrderID uint, upstreamStatus string, fulfillment *Fulfillment) error
	GetByID(id uint) (*procurementdomain.Order, error)
	GetByLocalOrderNo(localOrderNo string) (*procurementdomain.Order, error)
	List(filter ListFilter) ([]procurementdomain.Order, int64, error)
	StatsByStatus(filter ListFilter) (map[string]int64, error)
	FillParentOrderNo(order *procurementdomain.Order)
	RetryManual(id uint) error
	CancelManual(id uint) error
}
