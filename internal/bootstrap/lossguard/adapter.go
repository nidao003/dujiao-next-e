// Package lossguardbootstrap 为亏损护栏提供付款后实际返利与通道费读取。
package lossguardbootstrap

import (
	"github.com/dujiao-next/internal/constants"
	affiliatecontract "github.com/dujiao-next/internal/modules/affiliate/contract"
	paymentcontract "github.com/dujiao-next/internal/modules/payment/contract"
	"github.com/dujiao-next/internal/shared/lossguard"

	"github.com/shopspring/decimal"
)

// Reader 汇总订单已计提返利/分成与商家承担通道费。
type Reader struct {
	affiliate affiliatecontract.Store
	payments  paymentcontract.Store
}

func New(affiliate affiliatecontract.Store, payments paymentcontract.Store) *Reader {
	return &Reader{affiliate: affiliate, payments: payments}
}

// CommissionAndFee 返回 (返利/分成合计, 通道费)。
// 通道费取商家承担手续费快照与预估费率的较大者：PerPay 等渠道费率未录入
// 系统时快照为 0，不能据此判无费；纯钱包余额支付无通道费。
func (r *Reader) CommissionAndFee(orderID uint, paid decimal.Decimal) (decimal.Decimal, decimal.Decimal, error) {
	commission := decimal.Zero
	if r != nil && r.affiliate != nil {
		rows, err := r.affiliate.ListCommissionsByOrder(orderID, []string{
			constants.AffiliateCommissionStatusPendingConfirm,
			constants.AffiliateCommissionStatusAvailable,
			constants.AffiliateCommissionStatusWithdrawn,
		})
		if err != nil {
			return commission, decimal.Zero, err
		}
		for _, row := range rows {
			if row.CommissionAmount.Decimal.GreaterThan(decimal.Zero) {
				commission = commission.Add(row.CommissionAmount.Decimal)
			}
		}
	}
	fee := lossguard.FromEnv().FeeEstimate(paid)
	if r != nil && r.payments != nil {
		payments, err := r.payments.ListByOrderID(orderID)
		if err != nil {
			return commission, fee, err
		}
		snapshot := decimal.Zero
		online := false
		for _, p := range payments {
			if p.Status != constants.PaymentStatusSuccess {
				continue
			}
			if p.ProviderType != constants.PaymentProviderWallet {
				online = true
			}
			if p.FeePolicy == constants.PaymentFeePolicyMerchantAbsorbed {
				snapshot = snapshot.Add(p.FeeAmount.Decimal)
			}
		}
		if len(payments) > 0 && !online {
			fee = decimal.Zero
		} else if snapshot.GreaterThan(fee) {
			fee = snapshot
		}
	}
	return commission.Round(2), fee.Round(2), nil
}
