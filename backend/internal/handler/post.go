package handler

import (
	"context"

	"github.com/sora804/sns/backend/internal/gen"
	"github.com/sora804/sns/backend/internal/usecase"
)

// PostHandler は投稿、いいね、タイムラインの API を担う。
type PostHandler struct {
	posts *usecase.PostUsecase
	likes *usecase.LikeUsecase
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

// LikePost はいいねを付ける。
// 引数: ctx (context.Context) リクエストの context, params (gen.LikePostParams) 投稿ID
// 戻り値: (error) 対象なし
func (h *PostHandler) LikePost(ctx context.Context, params gen.LikePostParams) error {
	return h.likes.Like(ctx, getViewerID(ctx), params.ID)
}

// UnlikePost はいいねを取り消す。
// 引数: ctx (context.Context) リクエストの context, params (gen.UnlikePostParams) 投稿ID
// 戻り値: (error) 対象なし
func (h *PostHandler) UnlikePost(ctx context.Context, params gen.UnlikePostParams) error {
	return h.likes.Unlike(ctx, getViewerID(ctx), params.ID)
}

// ListUserPosts は指定ユーザーの投稿一覧を返す。
// 引数: ctx (context.Context) リクエストの context, params (gen.ListUserPostsParams) ハンドル、カーソル、件数
// 戻り値: (*gen.PostPage) 1ページ分, (error) カーソル不正や対象なし
func (h *PostHandler) ListUserPosts(ctx context.Context, params gen.ListUserPostsParams) (*gen.PostPage, error) {
	// 入力の変換
	input, err := buildListInput(ctx, params.Cursor)
	if err != nil {
		return nil, err
	}
	input.Limit = params.Limit.Or(0)

	// 取得と変換
	page, err := h.posts.ListByUser(ctx, params.Handle, input)
	if err != nil {
		return nil, err
	}
	return convertPage(page), nil
}

// GetHomeTimeline はホームのタイムラインを返す。
// 引数: ctx (context.Context) リクエストの context, params (gen.GetHomeTimelineParams) カーソル、件数
// 戻り値: (*gen.PostPage) 1ページ分, (error) カーソル不正や取得の失敗
func (h *PostHandler) GetHomeTimeline(ctx context.Context, params gen.GetHomeTimelineParams) (*gen.PostPage, error) {
	// 入力の変換
	input, err := buildListInput(ctx, params.Cursor)
	if err != nil {
		return nil, err
	}
	input.Limit = params.Limit.Or(0)

	// 取得と変換
	page, err := h.posts.ListHome(ctx, input)
	if err != nil {
		return nil, err
	}
	return convertPage(page), nil
}

// buildListInput は閲覧者とカーソルから一覧の入力値を作る。
// 引数: ctx (context.Context) リクエストの context, cursor (gen.OptString) クエリの cursor
// 戻り値: (usecase.ListInput) 入力値, (error) カーソルが不正
func buildListInput(ctx context.Context, cursor gen.OptString) (usecase.ListInput, error) {
	// カーソルの解析
	parsed, err := parseCursor(cursor)
	if err != nil {
		return usecase.ListInput{}, err
	}

	// 閲覧者を付ける
	return usecase.ListInput{ViewerID: getViewerID(ctx), Cursor: parsed}, nil
}
