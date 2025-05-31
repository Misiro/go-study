package user

import (
	"net/http"

	"looklook/pkg/result"

	"github.com/zeromicro/go-zero/rest/httpx"
	"looklook/apps/user_center/cmd/api/internal/logic/user"
	"looklook/apps/user_center/cmd/api/internal/svc"
	"looklook/apps/user_center/cmd/api/internal/types"
)

// wechat mini auth
func WxMiniAuthHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.WXMiniAuthReq
		if err := httpx.Parse(r, &req); err != nil {
			result.ParamErrorResult(r, w, err)
			return
		}

		l := user.NewWxMiniAuthLogic(r.Context(), svcCtx)
		resp, err := l.WxMiniAuth(&req)
		result.HttpResult(r, w, resp, err)
	}
}
