package logic

import (
	"context"
	"encoding/json"
	"github.com/hibiken/asynq"
	"github.com/pkg/errors"
	"looklook/apps/mqueue/cmd/job/job_type"
	"looklook/apps/order/model"
	"looklook/apps/travel/cmd/rpc/travel"
	"looklook/pkg/tool"
	"looklook/pkg/uniqueid"
	"looklook/pkg/xerr"
	"strings"
	"time"

	"looklook/apps/order/cmd/rpc/internal/svc"
	"looklook/apps/order/cmd/rpc/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

const CloseOrderTimeMinutes = 30

type CreateHomestayOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateHomestayOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateHomestayOrderLogic {
	return &CreateHomestayOrderLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 民宿下订单
func (l *CreateHomestayOrderLogic) CreateHomestayOrder(in *pb.CreateHomestayOrderReq) (*pb.CreateHomestayOrderResp, error) {
	if in.LiveEndTime <= in.LiveStartTime {
		return nil, errors.Wrapf(xerr.NewErrMsg("Stay at least one night"), "Place an order at a B&B. The end time of your stay must be great time. in: %+v", in)
	}

	resp, err := l.svcCtx.TravelRpc.HomestayDetail(l.ctx, &travel.HomestayDetailReq{
		Id: in.HomestayId,
	})
	if err != nil {
		return nil, errors.Wrapf(xerr.NewErrMsg("Failed to query the record"), "Failed to query the record. Rpc HomestayDetail fail, homestayId: %d, err: %v", in.HomestayId, err)
	}
	if resp.Homestay == nil {
		return nil, errors.Wrapf(xerr.NewErrMsg("This record does not exist"), "This record does not exist, homestayId: %d", in.HomestayId)
	}

	var cover string
	if len(resp.Homestay.Banner) > 0 {
		cover = strings.Split(resp.Homestay.Banner, ",")[0]
	}

	order := model.HomestayOrder{
		Sn:                  uniqueid.GenSn(uniqueid.SN_PREFIX_HOMESTAY_ORDER),
		UserId:              in.UserId,
		HomestayId:          in.HomestayId,
		Title:               resp.Homestay.Title,
		SubTitle:            resp.Homestay.SubTitle,
		Cover:               cover,
		Info:                resp.Homestay.Info,
		PeopleNum:           resp.Homestay.PeopleNum,
		RowType:             resp.Homestay.RowType,
		HomestayPrice:       resp.Homestay.HomestayPrice,
		MarketHomestayPrice: resp.Homestay.MarketHomestayPrice,
		HomestayBusinessId:  resp.Homestay.HomestayBusinessId,
		HomestayUserId:      resp.Homestay.UserId,
		LivePeopleNum:       in.LivePeopleNum,
		TradeState:          model.HomestayOrderTradeStateWaitPay,
		TradeCode:           tool.Krand(8, tool.KC_RAND_KIND_ALL),
		Remark:              in.Remark,
		FoodInfo:            resp.Homestay.FoodInfo,
		FoodPrice:           resp.Homestay.FoodPrice,
		LiveStartDate:       time.Unix(in.LiveStartTime, 0),
		LiveEndDate:         time.Unix(in.LiveEndTime, 0),
	}

	liveDays := int64(order.LiveEndDate.Sub(order.LiveStartDate).Seconds() / 86400)

	order.HomestayTotalPrice = resp.Homestay.HomestayPrice * liveDays
	if in.IsFood {
		order.NeedFood = model.HomestayOrderNeedFoodYes
		order.FoodTotalPrice = resp.Homestay.FoodPrice * in.LivePeopleNum * liveDays
	}

	order.OrderTotalPrice = order.HomestayTotalPrice + order.FoodTotalPrice

	_, err = l.svcCtx.HomestayOrderModel.Insert(l.ctx, nil, &order)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "Order Database Exception order: %+v, err: %v", order, err)
	}

	payload, err := json.Marshal(job_type.DeferCloseHomestayOrderPayload{Sn: order.Sn})
	if err != nil {
		logx.WithContext(l.ctx).Errorf("create defer close order task json Marshal fail err: %+v, sn: %s", err, order.Sn)
	} else {
		_, err = l.svcCtx.AsynqClient.Enqueue(asynq.NewTask(job_type.DeferCloseHomestayOrder, payload), asynq.ProcessIn(CloseOrderTimeMinutes*time.Minute))
		if err != nil {
			logx.WithContext(l.ctx).Errorf("create defer close order task insert queue fail err: %+v, sn: %s", err, order.Sn)
		}
	}

	return &pb.CreateHomestayOrderResp{
		Sn: order.Sn,
	}, nil
}
