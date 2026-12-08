package handler

import (
	"context"

	"github.com/sora804/sns/backend/internal/gen"
	"github.com/sora804/sns/backend/internal/usecase"
)

// UserHandler はプロフィールとフォローの API を担う。
type UserHandler struct {
	profiles *usecase.ProfileUsecase
	follows  *usecase.FollowUsecase
}

// GetProfile はプロフィールを返す。
// 引数: ctx (context.Context) リクエストの context, params (gen.GetProfileParams) 対象ハンドル
// 戻り値: (*gen.Profile) プロフィール, (error) 無ければ ErrNotFound
func (h *UserHandler) GetProfile(ctx context.Context, params gen.GetProfileParams) (*gen.Profile, error) {
	// 取得
	profile, err := h.profiles.FindProfile(ctx, params.Handle, getViewerID(ctx))
	if err != nil {
		return nil, err
	}

	// 応答の組み立て
	return convertProfile(profile), nil
}

// Follow はフォローする。
// 引数: ctx (context.Context) リクエストの context, params (gen.FollowParams) 相手のハンドル
// 戻り値: (error) フォローの失敗
func (h *UserHandler) Follow(ctx context.Context, params gen.FollowParams) error {
	return h.follows.Follow(ctx, getViewerID(ctx), params.Handle)
}

// Unfollow はフォローを解除する。
// 引数: ctx (context.Context) リクエストの context, params (gen.UnfollowParams) 相手のハンドル
// 戻り値: (error) 解除の失敗
func (h *UserHandler) Unfollow(ctx context.Context, params gen.UnfollowParams) error {
	return h.follows.Unfollow(ctx, getViewerID(ctx), params.Handle)
}
