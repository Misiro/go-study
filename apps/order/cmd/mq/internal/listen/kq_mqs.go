// listen 包包含Kafka消息队列监听器的初始化逻辑
package listen

import (
	"context"
	"looklook/apps/order/cmd/mq/internal/config"
	kqMq "looklook/apps/order/cmd/mq/internal/mqs/kq"
	"looklook/apps/order/cmd/mq/internal/svc"

	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/core/service"
)

// KqMqs 初始化并返回Kafka消息队列监听器服务列表
// 参数c: 全局配置信息（包含Kafka连接参数）
// 参数ctx: 上下文用于传递取消信号或截止时间
// 参数svcContext: 服务上下文（包含业务依赖的存储和客户端）
// 返回值: Kafka消息队列服务实例列表（实现service.Service接口）
func KqMqs(c config.Config, ctx context.Context, svcContext *svc.ServiceContext) []service.Service {
	return []service.Service{
		// 创建Kafka队列实例：
		// - 使用配置c.PaymentUpdateStatusConf（包含主题、消费者组等参数）
		// - 使用kqMq.NewPaymentUpdateStatusMq创建具体的消息处理器（处理支付状态更新消息）
		kq.MustNewQueue(c.PaymentUpdateStatusConf, kqMq.NewPaymentUpdateStatusMq(ctx, svcContext)),
	}
}
