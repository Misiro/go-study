package third_payment

import (
	"context"

	"looklook/apps/order/cmd/rpc/order"
	"looklook/apps/payment/cmd/api/internal/svc"
	"looklook/apps/payment/cmd/api/internal/types"
	"looklook/apps/payment/cmd/rpc/payment"
	"looklook/apps/payment/model"
	"looklook/apps/user_center/cmd/rpc/usercenter"
	userCenterModel "looklook/apps/user_center/model"
	"looklook/pkg/ctxdata"
	"looklook/pkg/xerr"

	"github.com/pkg/errors"
	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/jsapi"
	"github.com/zeromicro/go-zero/core/logx"
)

var ErrWxPayError = xerr.NewErrMsg("wechat pay fail")

type ThirdPaymentWxPayLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// third payment: wechat pay
func NewThirdPaymentWxPayLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ThirdPaymentWxPayLogic {
	return &ThirdPaymentWxPayLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ThirdPaymentWxPayLogic) ThirdPaymentWxPay(req *types.ThirdPaymentWxPayReq) (*types.ThirdPaymentWxPayResp, error) {
	var totalPrice int64
	var description string

	switch req.ServiceType {
	case model.ThirdPaymentServiceTypeHomestayOrder:
		homestayTotalPrice, homestayDescription, err := l.getPayHomestayPriceDescription(req.OrderSn)
		if err != nil {
			return nil, errors.Wrapf(ErrWxPayError, "getPayHomestayPriceDescription err: %v req: %+v", err, req)
		}
		totalPrice = homestayTotalPrice
		description = homestayDescription

	default:
		return nil, errors.Wrapf(xerr.NewErrMsg("Payment for this business type is not supported"), "Payment for this business type is not supported req: %+v", req)
	}

	wechatPrepayRsp, err := l.createWxPrePayOrder(req.ServiceType, req.OrderSn, totalPrice, description)
	if err != nil {
		return nil, err
	}

	return &types.ThirdPaymentWxPayResp{
		Appid:     l.svcCtx.Config.WxMiniConf.AppId,
		NonceStr:  *wechatPrepayRsp.NonceStr,
		PaySign:   *wechatPrepayRsp.PaySign,
		Package:   *wechatPrepayRsp.Package,
		Timestamp: *wechatPrepayRsp.TimeStamp,
		SignType:  *wechatPrepayRsp.SignType,
	}, nil
}

func (l *ThirdPaymentWxPayLogic) createWxPrePayOrder(serviceType, orderSn string, totalPrice int64, description string) (*jsapi.PrepayWithRequestPaymentResponse, error) {
	userId := ctxdata.GetUidFromCtx(l.ctx)
	userResp, err := l.svcCtx.UserCenterRpc.GetUserAuthByUserId(l.ctx, &usercenter.GetUserAuthByUserIdReq{
		UserId:   userId,
		AuthType: userCenterModel.UserAuthTypeSmallWX,
	})
	if err != nil {
		return nil, errors.Wrapf(ErrWxPayError, "Get user wechat openid err: %v, userId: %d, orderSn: %s", err, userId, orderSn)
	}
	if userResp.UserAuth == nil || userResp.UserAuth.Id == 0 {
		return nil, errors.Wrapf(xerr.NewErrMsg("Get user wechat openid fail, Please pay before authorization by weChat"), "Get user WeChat openid does not exist userId: %d, orderSn: %s", userId, orderSn)
	}
	openId := userResp.UserAuth.AuthKey

	createPaymentResp, err := l.svcCtx.PaymentRpc.CreatePayment(l.ctx, &payment.CreatePaymentReq{
		UserId:      userId,
		PayMode:     model.ThirdPaymentPayModelWechatPay,
		PayTotal:    totalPrice,
		OrderSn:     orderSn,
		ServiceType: serviceType,
	})
	if err != nil || createPaymentResp.Sn == "" {
		return nil, errors.Wrapf(ErrWxPayError, "create local third payment record fail: err %v, userId: %d, totalPrice: %d, orderSn: %s", err, userId, totalPrice, orderSn)
	}

	wxPayClient, err := svc.NewWxPayClientV3(l.svcCtx.Config)
	if err != nil {
		return nil, err
	}
	jsApiSvc := jsapi.JsapiApiService{Client: wxPayClient}

	resp, _, err := jsApiSvc.PrepayWithRequestPayment(l.ctx, jsapi.PrepayRequest{
		Appid:       core.String(l.svcCtx.Config.WxMiniConf.AppId),
		Mchid:       core.String(l.svcCtx.Config.WxPayConf.MchId),
		Description: core.String(description),
		OutTradeNo:  core.String(createPaymentResp.Sn),
		Attach:      core.String(description),
		NotifyUrl:   core.String(l.svcCtx.Config.WxPayConf.NotifyUrl),
		Amount: &jsapi.Amount{
			Total: core.Int64(totalPrice),
		},
		Payer: &jsapi.Payer{
			Openid: core.String(openId)},
	})

	if err != nil {
		return nil, errors.Wrapf(ErrWxPayError, "Failed to intiate WeChat payment pre-order err: %v, userId: %d, orderSn: %s", err, userId, orderSn)
	}

	return resp, nil
}

func (l *ThirdPaymentWxPayLogic) getPayHomestayPriceDescription(orderSn string) (int64, string, error) {
	description := "homestay pay"

	resp, err := l.svcCtx.OrderRpc.HomestayOrderDetail(l.ctx, &order.HomestayOrderDetailReq{
		Sn: orderSn,
	})
	if err != nil {
		return 0, description, errors.Wrapf(ErrWxPayError, "OrderRpc.HomestayOrderDetail err: %v, orderSn: %s", err, orderSn)
	}
	if resp.HomestayOrder == nil || resp.HomestayOrder.Id == 0 {
		return 0, description, errors.Wrapf(xerr.NewErrMsg("order no exists"), "WeChat payment order does not exist orderSn: %s", orderSn)
	}

	return resp.HomestayOrder.OrderTotalPrice, description, nil
}
