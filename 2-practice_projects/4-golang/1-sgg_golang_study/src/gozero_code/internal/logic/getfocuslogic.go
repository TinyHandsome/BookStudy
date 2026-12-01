// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"gozero_code/internal/svc"
	"gozero_code/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetFocusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFocusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFocusLogic {
	return &GetFocusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetFocusLogic) GetFocus() (resp *types.CommonResponse, err error) {
	// todo: add your logic here and delete this line
	return &types.CommonResponse{
		Code:    200,
		Message: "success",
		Success: true,
		Data: []types.Focus{
			{Id: "1", Title: "Go语言入门教程", Image: "https://example.com/img1.png", Link: "https://example.com/1"},
			{Id: "2", Title: "GoZero框架实战", Image: "https://example.com/img2.png", Link: "https://example.com/2"},
		},
	}, nil
}
