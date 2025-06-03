// listen 包负责订单消息队列监听服务的初始化和注册
package listen

import (
	"context"
	"looklook/apps/order/cmd/mq/internal/config"
	"looklook/apps/order/cmd/mq/internal/svc"

	"github.com/zeromicro/go-zero/core/service"
)

// Mqs 返回需要启动的消息队列服务列表
// 参数c: 配置信息
// 返回值: 服务列表（实现service.Service接口的实例）
func Mqs(c config.Config) []service.Service {
	// 创建服务上下文（包含依赖的存储、客户端等）
	svcContext := svc.NewServiceContext(c)
	// 创建背景上下文（无截止时间、无取消信号）
	ctx := context.Background()

	// 初始化服务列表（用于收集所有需要启动的消息队列服务）
	var services []service.Service

	// 添加Kafka消息队列监听器到服务列表（KqMqs返回具体的监听器实例）
	services = append(services, KqMqs(c, ctx, svcContext)...)

	return services
}
