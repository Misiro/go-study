package user

import (
	"net/http"

	"looklook/pkg/result"

	"github.com/zeromicro/go-zero/rest/httpx"
	"looklook/apps/user_center/cmd/api/internal/logic/user"
	"looklook/apps/user_center/cmd/api/internal/svc"
	"looklook/apps/user_center/cmd/api/internal/types"
)

// get user info
func DetailHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UserInfoReq
		if err := httpx.Parse(r, &req); err != nil {
			result.ParamErrorResult(r, w, err)
			return
		}

		l := user.NewDetailLogic(r.Context(), svcCtx)
		resp, err := l.Detail(&req)
		result.HttpResult(r, w, resp, err)
	}
}
