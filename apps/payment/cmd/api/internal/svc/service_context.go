package svc

import (
	"looklook/apps/order/cmd/rpc/order"
	"looklook/apps/payment/cmd/api/internal/config"
	"looklook/apps/payment/cmd/rpc/payment"
	"looklook/apps/user_center/cmd/rpc/usercenter"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config config.Config

	WxPayClient *core.Client

	PaymentRpc    payment.Payment
	OrderRpc      order.Order
	UserCenterRpc usercenter.UserCenter
}

func NewServiceContext(c config.Config) *ServiceContext {

	// wxPayClient, err := NewWxPayClientV3(c)
	// if err != nil {
	// 	panic(err)
	// }

	return &ServiceContext{
		Config: c,

		// WxPayClient: wxPayClient,

		PaymentRpc:    payment.NewPayment(zrpc.MustNewClient(c.PaymentRpcConf)),
		OrderRpc:      order.NewOrder(zrpc.MustNewClient(c.OrderRpcConf)),
		UserCenterRpc: usercenter.NewUserCenter(zrpc.MustNewClient(c.UsercenterRpcConf)),
	}
}
