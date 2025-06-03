package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"looklook/apps/mqueue/cmd/job/internal/svc"
	"looklook/apps/mqueue/cmd/job/job_type"
	"looklook/apps/order/model"
	"looklook/apps/user_center/cmd/rpc/usercenter"
	usercenterModel "looklook/apps/user_center/model"
	"looklook/pkg/globalkey"
	"looklook/pkg/tool"
	"looklook/pkg/wxminisub"
	"looklook/pkg/xerr"
	"time"

	"github.com/golang-module/carbon/v2"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/service"

	"github.com/hibiken/asynq"
	"github.com/pkg/errors"
	"github.com/silenceper/wechat/v2/miniprogram/subscribe"
)

// ErrPaySuccessNotifyFail 定义支付成功通知用户失败的错误常量
var ErrPaySuccessNotifyFail = xerr.NewErrMsg("pay success notfiy user fail")

// PaySuccessNotifyUserHandler 处理支付成功后通知用户的任务处理器
// 依赖svc.ServiceContext提供的服务上下文
type PaySuccessNotifyUserHandler struct {
	svcCtx *svc.ServiceContext
}

// NewPaySuccessNotifyUserHandler 构造函数，初始化支付成功通知处理器
// 参数svcCtx: 服务上下文，包含依赖的RPC客户端和配置
func NewPaySuccessNotifyUserHandler(svcCtx *svc.ServiceContext) *PaySuccessNotifyUserHandler {
	return &PaySuccessNotifyUserHandler{
		svcCtx: svcCtx,
	}
}

// ProcessTask 处理支付成功通知用户的任务主逻辑
// 参数ctx: 上下文
// 参数t: asynq任务对象
// 返回值: 错误信息（若任务处理失败）
func (l *PaySuccessNotifyUserHandler) ProcessTask(ctx context.Context, t *asynq.Task) error {
	// 解析任务负载
	var p job_type.PaySuccessNotifyUserPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return errors.Wrapf(ErrPaySuccessNotifyFail, "PaySuccessNotifyUserHandler payload err: %v, payload: %+v", err, t.Payload())
	}

	// 调用用户中心RPC获取微信小程序OpenID
	userCenterResp, err := l.svcCtx.UserCenterRpc.GetUserAuthByUserId(ctx, &usercenter.GetUserAuthByUserIdReq{
		UserId:   p.Order.UserId,
		AuthType: usercenterModel.UserAuthTypeSmallWX,
	})
	if err != nil {
		return errors.Wrapf(ErrPaySuccessNotifyFail, "pay success notify user fail, rpc get user err: %v, orderSn: %s, userId:%d", err, p.Order.Sn, p.Order.UserId)
	}
	// 校验用户是否存在有效OpenID
	if userCenterResp.UserAuth == nil || len(userCenterResp.UserAuth.AuthKey) == 0 {
		return errors.Wrapf(ErrPaySuccessNotifyFail, "pay success notify user, user not exists err: %v, orderSn: %s, userId: %d", err, p.Order.Sn, p.Order.UserId)
	}
	openId := userCenterResp.UserAuth.AuthKey

	// 生成微信订阅消息内容
	msgs := l.getData(ctx, p.Order, openId)
	// 发送每条消息
	for _, msg := range msgs {
		l.SendWxMini(ctx, msg)
	}

	return nil
}

// getData 生成微信小程序订阅消息的具体内容
// 参数order: 订单信息
// 参数openId: 用户微信OpenID
// 返回值: 待发送的订阅消息列表
func (l *PaySuccessNotifyUserHandler) getData(_ context.Context, order *model.HomestayOrder, openId string) []*subscribe.Message {
	return []*subscribe.Message{
		{
			ToUser:     openId,                              // 目标用户OpenID
			TemplateID: wxminisub.OrderPaySuccessTemplateID, // 支付成功通知模板ID
			Data: map[string]*subscribe.DataItem{
				"character_string6": {Value: order.Sn},                                                                                               // 订单编号
				"thing1":            {Value: order.Title},                                                                                            // 订单标题
				"amount2":           {Value: fmt.Sprintf("%.2f", tool.Fen2Yuan(order.OrderTotalPrice))},                                              // 订单金额（元）
				"time4":             {Value: carbon.CreateFromTimestamp(order.LiveStartDate.Unix()).Format(globalkey.DateTimeFormatTplStandardDate)}, // 入住开始时间
				"time5":             {Value: carbon.CreateFromTimestamp(order.LiveEndDate.Unix()).Format(globalkey.DateTimeFormatTplStandardDate)},   // 入住结束时间
			},
		},
		{
			ToUser:     openId,                                      // 目标用户OpenID
			TemplateID: wxminisub.OrderPaySuccessLiveKnowTemplateID, // 入住须知通知模板ID
			Data: map[string]*subscribe.DataItem{
				"date2":            {Value: carbon.CreateFromTimestamp(order.LiveStartDate.Unix()).Format(globalkey.DateTimeFormatTplStandardDate)}, // 入住开始日期
				"date3":            {Value: carbon.CreateFromTimestamp(order.LiveEndDate.Unix()).Format(globalkey.DateTimeFormatTplStandardDate)},   // 入住结束日期
				"character_string": {Value: order.TradeCode},                                                                                        // 交易验证码
				"thing1":           {Value: "请不要将验证码告知商家以外人员，以防上当"},                                                                                 // 安全提示
			},
		},
	}
}

// SendWxMini 发送微信小程序订阅消息（带重试机制）
// 参数ctx: 上下文
// 参数msg: 待发送的订阅消息对象
func (l *PaySuccessNotifyUserHandler) SendWxMini(ctx context.Context, msg *subscribe.Message) {
	// 根据环境设置小程序状态（开发版/正式版）
	if l.svcCtx.Config.Mode != service.ProMode {
		msg.MiniprogramState = "developer"
	} else {
		msg.MiniprogramState = "formal"
	}

	const maxRetryNum int64 = 5 // 最大重试次数
	var retryNum int64

	// 带重试的消息发送循环
	for {
		time.Sleep(1 * time.Second) // 每次重试间隔1秒

		err := l.svcCtx.MiniProgram.GetSubscribe().Send(msg)
		if err != nil {
			if retryNum > maxRetryNum {
				// 超过最大重试次数，记录错误日志并返回
				logx.WithContext(ctx).Errorf("Payment successful send wechat mini subscription message failed retryNum: %d, err: %v, msg: %v", retryNum, err, msg)
				return
			}
			retryNum++
			continue
		}

		// 发送成功，退出循环
		return
	}
}
