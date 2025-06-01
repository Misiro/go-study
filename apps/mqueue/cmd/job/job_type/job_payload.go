package job_type

import "looklook/apps/order/model"

type DeferCloseHomestayOrderPayload struct {
	Sn string
}

type PaySuccessNotifyUserPayload struct {
	Order *model.HomestayOrder
}
