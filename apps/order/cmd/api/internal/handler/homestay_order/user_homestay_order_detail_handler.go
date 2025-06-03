package homestay_order

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"looklook/apps/order/cmd/api/internal/logic/homestay_order"
	"looklook/apps/order/cmd/api/internal/svc"
	"looklook/apps/order/cmd/api/internal/types"
)

// 用户订单明细
func UserHomestayOrderDetailHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UserHomestayOrderDetailReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := homestay_order.NewUserHomestayOrderDetailLogic(r.Context(), svcCtx)
		resp, err := l.UserHomestayOrderDetail(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
