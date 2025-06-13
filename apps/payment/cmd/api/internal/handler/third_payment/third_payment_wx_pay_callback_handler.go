package third_payment

import (
	"fmt"
	"net/http"

	"looklook/apps/payment/cmd/api/internal/logic/third_payment"
	"looklook/apps/payment/cmd/api/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

// third payment: wechat pay callback
func ThirdPaymentWxPayCallbackHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := third_payment.NewThirdPaymentWxPayCallbackLogic(r.Context(), svcCtx)
		resp, err := l.ThirdPaymentWxPayCallback(w, r)

		if err != nil {
			logx.WithContext(r.Context()).Errorf("[API-ERR] ThirdPaymentWxPayCallbackHandler: %+v", err)
			w.WriteHeader(http.StatusBadRequest)
		} else {
			w.WriteHeader(http.StatusOK)
		}

		logx.Infof("ReturnCode: %s", resp.ReturnCode)
		fmt.Fprint(w.(http.ResponseWriter), resp.ReturnCode)
	}
}
