package svc

import (
	"fmt"
	"looklook/apps/mqueue/cmd/job/internal/config"

	"github.com/hibiken/asynq"
)

// newAsynqServer 初始化Asynq任务处理服务器
// 参数c为配置信息，包含Redis连接参数等
func newAsynqServer(c config.Config) *asynq.Server {
	// 使用配置中的Redis地址和密码创建Redis客户端选项
	redisOpt := asynq.RedisClientOpt{Addr: c.Redis.Host, Password: c.Redis.Pass}
	// 配置Asynq服务器参数：
	// - IsFailure: 定义任务执行失败的判断逻辑，打印错误日志并标记为失败
	// - Concurrency: 设置任务处理的并发数为20
	return asynq.NewServer(
		redisOpt,
		asynq.Config{
			IsFailure: func(err error) bool {
				fmt.Printf("asynq server exec task IsFailure ======= >>>>>>>>>> err: %+v\n", err)
				return true
			},
			Concurrency: 20,
		},
	)
}
