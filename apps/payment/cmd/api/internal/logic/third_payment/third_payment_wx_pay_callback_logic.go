package third_payment

import (
	"context"
	"net/http"

	"looklook/apps/payment/cmd/api/internal/svc"
	"looklook/apps/payment/cmd/api/internal/types"
	"looklook/apps/payment/cmd/rpc/payment"
	"looklook/apps/payment/model"
	"looklook/pkg/xerr"

	"github.com/pkg/errors"
	"github.com/wechatpay-apiv3/wechatpay-go/core/auth/verifiers"
	"github.com/wechatpay-apiv3/wechatpay-go/core/downloader"
	"github.com/wechatpay-apiv3/wechatpay-go/core/notify"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments"
	"github.com/zeromicro/go-zero/core/logx"
)

var ErrWxPayCallbackError = xerr.NewErrMsg("wechat pay callback fail")

type ThirdPaymentWxPayCallbackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// third payment: wechat pay callback
func NewThirdPaymentWxPayCallbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ThirdPaymentWxPayCallbackLogic {
	return &ThirdPaymentWxPayCallbackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ThirdPaymentWxPayCallbackLogic) ThirdPaymentWxPayCallback(rw http.ResponseWriter, req *http.Request) (*types.ThirdPaymentWxPayCallbackResp, error) {
	_, err := svc.NewWxPayClientV3(l.svcCtx.Config)
	if err != nil {
		return nil, err
	}

	certVisitor := downloader.MgrInstance().GetCertificateVisitor(l.svcCtx.Config.WxPayConf.MchId)
	handler := notify.NewNotifyHandler(l.svcCtx.Config.WxPayConf.APIv3Key, verifiers.NewSHA256WithRSAVerifier(certVisitor))

	transaction := new(payments.Transaction)
	_, err = handler.ParseNotifyRequest(context.Background(), req, transaction)
	if err != nil {
		return nil, errors.Wrapf(ErrWxPayCallbackError, "Failed to parse data, err: %v", err)
	}

	returnCode := "SUCCESS"
	err = l.verifyAndUpdateState(transaction)
	if err != nil {
		returnCode = "FAIL"
	}

	return &types.ThirdPaymentWxPayCallbackResp{
		ReturnCode: returnCode,
	}, nil
}

func (l *ThirdPaymentWxPayCallbackLogic) verifyAndUpdateState(notifyTransaction *payments.Transaction) error {
	paymentResp, err := l.svcCtx.PaymentRpc.GetPaymentBySn(l.ctx, &payment.GetPaymentBySnReq{
		Sn: *notifyTransaction.OutTradeNo,
	})

	if err != nil || paymentResp.PaymentDetail.Id == 0 {
		return errors.Wrapf(ErrWxPayCallbackError, "Failed to get payment flow record err: %v, notifyTransaction: %+v", err, notifyTransaction)
	}

	notifyPayTotal := *notifyTransaction.Amount.PayerTotal
	if paymentResp.PaymentDetail.PayTotal != notifyPayTotal {
		return errors.Wrapf(ErrWxPayCallbackError, "Order amount exception notifyPayTotal: %v, notifyTransaction: %v", notifyPayTotal, notifyTransaction)
	}

	payStatus := l.getPayStatusByWXPayTradeState(*notifyTransaction.TradeState)
	if payStatus == model.ThirdPaymentPayTradeStateSuccess {
		if paymentResp.PaymentDetail.PayStatus != model.ThirdPaymentPayTradeStateWait {
			return nil
		}

		if _, err = l.svcCtx.PaymentRpc.UpdateTradeState(l.ctx, &payment.UpdateTradeStateReq{
			Sn:             *notifyTransaction.OutTradeNo,
			TradeState:     *notifyTransaction.TradeState,
			TransactionId:  *notifyTransaction.TransactionId,
			TradeType:      *notifyTransaction.TradeType,
			TradeStateDesc: *notifyTransaction.TradeStateDesc,
			PayStatus:      l.getPayStatusByWXPayTradeState(*notifyTransaction.TradeState),
		}); err != nil {
			return errors.Wrapf(ErrWxPayCallbackError, "更新流水状态失败 err: %v, notifyTransaction: %v", err, notifyTransaction)
		}
	} else if payStatus == model.ThirdPaymentPayTradeStateWait {

	}

	return nil
}

const (
	SUCCESS    = "SUCCESS"
	REFUND     = "REFUND"
	NOTPAY     = "NOTPAY"
	CLOSED     = "CLOSED"
	REVOKED    = "REVOKED"
	USERPAYING = "USERPAYING"
	PAYERROR   = "PAYERROR"
)

func (l *ThirdPaymentWxPayCallbackLogic) getPayStatusByWXPayTradeState(wxPayTradeState string) int64 {
	switch wxPayTradeState {
	case SUCCESS:
		return model.ThirdPaymentPayTradeStateSuccess
	case USERPAYING:
		return model.ThirdPaymentPayTradeStateWait
	case REFUND:
		return model.ThirdPaymentPayTradeStateWait
	default:
		return model.ThirdPaymentPayTradeStateWait
	}
}
