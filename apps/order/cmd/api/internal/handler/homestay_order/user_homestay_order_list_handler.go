package homestay_order

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"looklook/apps/order/cmd/api/internal/logic/homestay_order"
	"looklook/apps/order/cmd/api/internal/svc"
	"looklook/apps/order/cmd/api/internal/types"
)

// 用户订单列表
func UserHomestayOrderListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UserHomestayOrderListReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := homestay_order.NewUserHomestayOrderListLogic(r.Context(), svcCtx)
		resp, err := l.UserHomestayOrderList(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
