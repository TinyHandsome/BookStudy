// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"gozero_code/internal/svc"
	"gozero_code/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateFocusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateFocusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateFocusLogic {
	return &UpdateFocusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateFocusLogic) UpdateFocus(req *types.UpdateFocusRequest) (resp *types.CommonResponse, err error) {
	return &types.CommonResponse{
		Code:    200,
		Message: "更新轮播图成功",
		Success: true,
		Data: types.Focus{
			Id:    "1",
			Title: req.Title,
			Image: req.Image,
			Link:  req.Link,
		},
	}, nil
}
