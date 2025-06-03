// kq 包负责处理支付状态更新相关的Kafka消息消费逻辑
package kq

import (
	"context"
	"encoding/json"
	"looklook/apps/order/cmd/mq/internal/svc"
	"looklook/apps/order/cmd/rpc/order"
	"looklook/apps/order/model"
	paymentModel "looklook/apps/payment/model"
	"looklook/pkg/kqueue"
	"looklook/pkg/xerr"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

// PaymentUpdateStatusMq 支付状态更新的Kafka消息处理器
// 负责消费支付系统发送的支付状态变更消息，并更新订单状态
type PaymentUpdateStatusMq struct {
	ctx    context.Context     // 上下文（用于传递取消信号等）
	svcCtx *svc.ServiceContext // 服务上下文（包含RPC客户端、模型等依赖）
}

// NewPaymentUpdateStatusMq 构造支付状态更新消息处理器实例
// 参数ctx: 上下文
// 参数svcCtx: 服务上下文
// 返回值: 支付状态更新消息处理器指针
func NewPaymentUpdateStatusMq(ctx context.Context, svcCtx *svc.ServiceContext) *PaymentUpdateStatusMq {
	return &PaymentUpdateStatusMq{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Consume Kafka消息消费入口方法（实现kq.Handler接口）
// 参数_: 上下文（未使用，使用结构体持有的ctx）
// 参数_: 消息键（未使用）
// 参数val: 消息内容字符串
// 返回值: 错误信息（消费失败时返回）
func (l *PaymentUpdateStatusMq) Consume(_ context.Context, _, val string) error {
	// 反序列化消息内容为具体的支付状态通知结构体
	var message kqueue.ThirdPaymentUpdatePayStatusNotifyMessage
	if err := json.Unmarshal([]byte(val), &message); err != nil {
		logx.WithContext(l.ctx).Error("PaymentUpdateStatusMq -> Consume Unmarshal err: %v, val: %s", err, val)
		return err
	}

	// 执行支付状态更新业务逻辑
	if err := l.execService(message); err != nil {
		logx.WithContext(l.ctx).Error("PaymentUpdateStatusMq -> execService err: %v, val: %s, message: %+v", err, val, message)
		return err
	}

	return nil
}

// execService 执行支付状态更新的核心业务逻辑
// 参数message: 支付状态通知消息结构体
// 返回值: 错误信息
func (l *PaymentUpdateStatusMq) execService(message kqueue.ThirdPaymentUpdatePayStatusNotifyMessage) error {
	// 根据支付状态获取对应的订单交易状态
	orderTradeState := l.getOrderTradeStateByPaymentTradeState(message.PayStatus)
	// 仅处理有效状态（非-99表示需要更新）
	if orderTradeState != -99 {
		// 调用订单RPC更新订单交易状态
		_, err := l.svcCtx.OrderRpc.UpdateHomestayOrderTradeState(l.ctx, &order.UpdateHomestayOrderTradeStateReq{
			Sn:         message.OrderSn,
			TradeState: orderTradeState,
		})
		if err != nil {
			return errors.Wrapf(xerr.NewErrMsg("update homestay order state fail"), "update homestay order state fail err: %v, message: %+v", err, message)
		}
	}

	return nil
}

// getOrderTradeStateByPaymentTradeState 根据第三方支付状态获取对应的订单交易状态
// 参数thirdPaymentPayStatus: 第三方支付状态（来自paymentModel定义）
// 返回值: 订单交易状态（来自model定义，-99表示无需处理）
func (l *PaymentUpdateStatusMq) getOrderTradeStateByPaymentTradeState(thirdPaymentPayStatus int64) int64 {

	switch thirdPaymentPayStatus {
	case paymentModel.ThirdPaymentPayTradeStateSuccess: // 支付成功状态
		return model.HomestayOrderTradeStateWaitUse // 对应订单状态：待使用
	case paymentModel.ThirdPaymentPayTradeStateRefund: // 退款状态
		return model.HomestayOrderTradeStateRefund // 对应订单状态：已退款
	default:
		return -99 // 其他状态暂不处理
	}
}
