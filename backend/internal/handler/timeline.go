package handler

import (
	"context"

	"github.com/sora804/sns/backend/internal/gen"
	"github.com/sora804/sns/backend/internal/usecase"
)

// TimelineHandler は投稿一覧（タイムライン）の API を担う。
type TimelineHandler struct {
	timelines *usecase.TimelineUsecase
}

// ListUserPosts は指定ユーザーの投稿一覧を返す。
// 引数: ctx (context.Context) リクエストの context, params (gen.ListUserPostsParams) ハンドル、カーソル、件数
// 戻り値: (*gen.PostPage) 1ページ分, (error) カーソル不正や対象なし
func (h *TimelineHandler) ListUserPosts(ctx context.Context, params gen.ListUserPostsParams) (*gen.PostPage, error) {
	// 入力の変換
	input, err := buildListInput(ctx, params.Cursor)
	if err != nil {
		return nil, err
	}
	input.Limit = params.Limit.Or(0)

	// 取得と変換
	page, err := h.timelines.ListByUser(ctx, params.Handle, input)
	if err != nil {
		return nil, err
	}
	return convertPage(page), nil
}

// GetHomeTimeline はホームのタイムラインを返す。
// 引数: ctx (context.Context) リクエストの context, params (gen.GetHomeTimelineParams) カーソル、件数
// 戻り値: (*gen.PostPage) 1ページ分, (error) カーソル不正や取得の失敗
func (h *TimelineHandler) GetHomeTimeline(ctx context.Context, params gen.GetHomeTimelineParams) (*gen.PostPage, error) {
	// 入力の変換
	input, err := buildListInput(ctx, params.Cursor)
	if err != nil {
		return nil, err
	}
	input.Limit = params.Limit.Or(0)

	// 取得と変換
	page, err := h.timelines.ListHome(ctx, input)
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
