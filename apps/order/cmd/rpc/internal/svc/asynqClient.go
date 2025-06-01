package svc

import (
	"github.com/hibiken/asynq"
	"looklook/apps/order/cmd/rpc/internal/config"
)

func newAsynqClient(c config.Config) *asynq.Client {
	return asynq.NewClient(asynq.RedisClientOpt{Addr: c.Redis.Host, Password: c.Redis.Pass})
}
