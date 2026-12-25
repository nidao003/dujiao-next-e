package application

import (
	"sync"

	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
)

type Options struct {
	Repository         procurementcontract.Repository
	Orders             procurementcontract.OrderRepository
	ProductMappings    procurementcontract.ProductMappingReader
	SKUMappings        procurementcontract.SKUMappingReader
	Connections        procurementcontract.ConnectionProvider
	Queue              procurementcontract.Enqueuer
	OrderLifecycle     procurementcontract.OrderLifecycle
	DownstreamCallback procurementcontract.DownstreamCallbackEnqueuer
	BotNotifier        procurementcontract.BotFulfillmentNotifier
	Notifications      procurementcontract.FailureNotifier
	LossGuard          procurementcontract.LossGuardReader
}

type Service struct {
	procRepo           procurementcontract.Repository
	orderRepo          procurementcontract.OrderRepository
	mappingRepo        procurementcontract.ProductMappingReader
	skuMapRepo         procurementcontract.SKUMappingReader
	connections        procurementcontract.ConnectionProvider
	queue              procurementcontract.Enqueuer
	orderLifecycle     procurementcontract.OrderLifecycle
	downstreamCallback procurementcontract.DownstreamCallbackEnqueuer
	botNotifier        procurementcontract.BotFulfillmentNotifier
	notifications      procurementcontract.FailureNotifier
	lossGuard          procurementcontract.LossGuardReader
	// alertLastSent 告警节流的进程内兜底（string -> time.Time）：缓存未启用时
	// SetNX 恒返回 true，靠它避免轮询把同一告警刷屏；跨进程节流仍靠缓存。
	alertLastSent sync.Map
}

var _ procurementcontract.UseCase = (*Service)(nil)

func NewService(options Options) *Service {
	return &Service{
		procRepo: options.Repository, orderRepo: options.Orders,
		mappingRepo: options.ProductMappings, skuMapRepo: options.SKUMappings,
		connections: options.Connections, queue: options.Queue,
		orderLifecycle: options.OrderLifecycle, downstreamCallback: options.DownstreamCallback,
		botNotifier: options.BotNotifier, notifications: options.Notifications, lossGuard: options.LossGuard,
	}
}
