package svc

import (
	"looklook/apps/mqueue/cmd/job/internal/config"
	"looklook/apps/order/cmd/rpc/order"
	"looklook/apps/user_center/cmd/rpc/usercenter"

	"github.com/hibiken/asynq"
	"github.com/silenceper/wechat/v2/miniprogram"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config      config.Config
	AsynqServer *asynq.Server
	MiniProgram *miniprogram.MiniProgram

	OrderRpc      order.Order
	UserCenterRpc usercenter.UserCenter
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:        c,
		AsynqServer:   newAsynqServer(c),
		MiniProgram:   newMiniProgramClient(c),
		OrderRpc:      order.NewOrder(zrpc.MustNewClient(c.OrderRpcConf)),
		UserCenterRpc: usercenter.NewUserCenter(zrpc.MustNewClient(c.UserCenterRpcConf)),
	}
}
