package logic

import (
	"context"
	"fmt"
	"looklook/apps/mqueue/cmd/job/internal/svc"

	"github.com/hibiken/asynq"
)

type SettleRecordHandler struct {
	svcCtx *svc.ServiceContext
}

func NewSettleRecordHandler(svcCtx *svc.ServiceContext) *SettleRecordHandler {
	return &SettleRecordHandler{
		svcCtx: svcCtx,
	}
}

func (l *SettleRecordHandler) ProcessTask(ctx context.Context, _ *asynq.Task) error {
	fmt.Printf("shcedule job demo ----> every one minute exec \n")
	return nil
}
