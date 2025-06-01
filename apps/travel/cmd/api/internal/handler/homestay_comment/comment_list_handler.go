package homestay_comment

import (
	"net/http"

	"looklook/pkg/result"

	"github.com/zeromicro/go-zero/rest/httpx"
	"looklook/apps/travel/cmd/api/internal/logic/homestay_comment"
	"looklook/apps/travel/cmd/api/internal/svc"
	"looklook/apps/travel/cmd/api/internal/types"
)

// homestay comment list
func CommentListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CommentListReq
		if err := httpx.Parse(r, &req); err != nil {
			result.ParamErrorResult(r, w, err)
			return
		}

		l := homestay_comment.NewCommentListLogic(r.Context(), svcCtx)
		resp, err := l.CommentList(&req)
		result.HttpResult(r, w, resp, err)
	}
}
