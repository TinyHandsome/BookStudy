// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"gozero_code/internal/svc"
	"gozero_code/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddFocusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddFocusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddFocusLogic {
	return &AddFocusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddFocusLogic) AddFocus(req *types.AddFocusRequest) (resp *types.CommonResponse, err error) {
	logx.Info("AddFocus", req.Title, req.Image, req.Link)
	return &types.CommonResponse{
		Code:    200,
		Message: "增加轮播图成功",
		Success: true,
		Data: types.Focus{
			Id:    "1",
			Title: req.Title,
			Image: req.Image,
			Link:  req.Link,
		},
	}, nil
}
