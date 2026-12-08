package handler

import (
	"context"

	"github.com/sora804/sns/backend/internal/gen"
	"github.com/sora804/sns/backend/internal/usecase"
)

// PostHandler は投稿の作成、取得、削除の API を担う。
type PostHandler struct {
	posts *usecase.PostUsecase
}

// CreatePost は投稿を作る。
// 引数: ctx (context.Context) リクエストの context, req (*gen.CreatePostRequest) 本文
// 戻り値: (*gen.Post) 作った投稿, (error) 入力不正か保存の失敗
func (h *PostHandler) CreatePost(ctx context.Context, req *gen.CreatePostRequest) (*gen.Post, error) {
	// 作成
	view, err := h.posts.Create(ctx, getViewerID(ctx), req.Body)
	if err != nil {
		return nil, err
	}

	// 応答の組み立て
	response := convertPost(*view)
	return &response, nil
}

// GetPost は投稿を返す。
// 引数: ctx (context.Context) リクエストの context, params (gen.GetPostParams) 投稿ID
// 戻り値: (*gen.Post) 投稿, (error) 無ければ ErrNotFound
func (h *PostHandler) GetPost(ctx context.Context, params gen.GetPostParams) (*gen.Post, error) {
	// 取得
	view, err := h.posts.Get(ctx, params.ID, getViewerID(ctx))
	if err != nil {
		return nil, err
	}

	// 応答の組み立て
	response := convertPost(*view)
	return &response, nil
}

// DeletePost は投稿を削除する。
// 引数: ctx (context.Context) リクエストの context, params (gen.DeletePostParams) 投稿ID
// 戻り値: (error) 権限なしや対象なし
func (h *PostHandler) DeletePost(ctx context.Context, params gen.DeletePostParams) error {
	return h.posts.Delete(ctx, getViewerID(ctx), params.ID)
}
