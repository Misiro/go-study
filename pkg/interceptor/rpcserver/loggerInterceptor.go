package rpcserver

import (
	"context"
	"errors"
	errorsUtil "github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"looklook/pkg/xerr"
)

func LoggerInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
	resp, err = handler(ctx, req)
	if err != nil {
		causeErr := errorsUtil.Cause(err)
		var e *xerr.CodeError
		if errors.As(causeErr, &e) {
			logx.WithContext(ctx).Errorf("[RPC-SRV-ERR] %+v", err)
			err = status.Error(codes.Code(e.GetErrCode()), e.GetErrMsg())
		}
	}

	return resp, err
}
