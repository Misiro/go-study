package third_payment

import (
	"net/http"

	"looklook/pkg/result"

	"github.com/zeromicro/go-zero/rest/httpx"
	"looklook/apps/payment/cmd/api/internal/logic/third_payment"
	"looklook/apps/payment/cmd/api/internal/svc"
	"looklook/apps/payment/cmd/api/internal/types"
)

// third payment: wechat pay
func ThirdPaymentWxPayHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ThirdPaymentWxPayReq
		if err := httpx.Parse(r, &req); err != nil {
			result.ParamErrorResult(r, w, err)
			return
		}

		l := third_payment.NewThirdPaymentWxPayLogic(r.Context(), svcCtx)
		resp, err := l.ThirdPaymentWxPay(&req)
		result.HttpResult(r, w, resp, err)
	}
}
