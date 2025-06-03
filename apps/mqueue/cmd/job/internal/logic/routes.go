package logic

import (
	"context"
	"looklook/apps/mqueue/cmd/job/internal/svc"
	"looklook/apps/mqueue/cmd/job/job_type"

	"github.com/hibiken/asynq"
)

type CronJob struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCronJob(ctx context.Context, svcCtx *svc.ServiceContext) *CronJob {
	return &CronJob{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CronJob) Register() *asynq.ServeMux {
	mux := asynq.NewServeMux()

	mux.Handle(job_type.ScheduleSettleRecord, NewSettleRecordHandler(l.svcCtx))

	mux.Handle(job_type.DeferCloseHomestayOrder, NewCloseHomestayOrderHandler(l.svcCtx))

	mux.Handle(job_type.MsgPaySuccessNotifyUser, NewPaySuccessNotifyUserHandler(l.svcCtx))

	return mux
}
