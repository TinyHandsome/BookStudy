// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"gozero_code/internal/svc"
	"gozero_code/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetFocusByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFocusByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFocusByIdLogic {
	return &GetFocusByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetFocusByIdLogic) GetFocusById(req *types.FocusRequest) (resp *types.CommonResponse, err error) {
	// todo: add your logic here and delete this line
	logx.Info("GetFocusById", req.Id)
	return &types.CommonResponse{
		Code:    200,
		Message: "success",
		Data: types.Focus{
			Id:    req.Id,
			Title: "Go语言入门教程",
			Image: "https://example.com/images/go-tutorial.jpg",
			Link:  "https://go.dev/doc/tutorial/getting-started",
		},
	}, nil
}
