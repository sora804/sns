package handler

import (
	"context"

	"github.com/sora804/sns/backend/internal/gen"
	"github.com/sora804/sns/backend/internal/usecase"
)

// LikeHandler はいいねの API を担う。
type LikeHandler struct {
	likes *usecase.LikeUsecase
}

// LikePost はいいねを付ける。
// 引数: ctx (context.Context) リクエストの context, params (gen.LikePostParams) 投稿ID
// 戻り値: (error) 対象なし
func (h *LikeHandler) LikePost(ctx context.Context, params gen.LikePostParams) error {
	return h.likes.Like(ctx, getViewerID(ctx), params.ID)
}

// UnlikePost はいいねを取り消す。
// 引数: ctx (context.Context) リクエストの context, params (gen.UnlikePostParams) 投稿ID
// 戻り値: (error) 対象なし
func (h *LikeHandler) UnlikePost(ctx context.Context, params gen.UnlikePostParams) error {
	return h.likes.Unlike(ctx, getViewerID(ctx), params.ID)
}
