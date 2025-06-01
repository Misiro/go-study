package homestay_business

import (
	"net/http"

	"looklook/pkg/result"

	"github.com/zeromicro/go-zero/rest/httpx"
	"looklook/apps/travel/cmd/api/internal/logic/homestay_business"
	"looklook/apps/travel/cmd/api/internal/svc"
	"looklook/apps/travel/cmd/api/internal/types"
)

// business list
func HomestayBusinessListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.HomestayBusinessListReq
		if err := httpx.Parse(r, &req); err != nil {
			result.ParamErrorResult(r, w, err)
			return
		}

		l := homestay_business.NewHomestayBusinessListLogic(r.Context(), svcCtx)
		resp, err := l.HomestayBusinessList(&req)
		result.HttpResult(r, w, resp, err)
	}
}
