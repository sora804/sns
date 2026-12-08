package usecase

import (
	"context"

	"github.com/sora804/sns/backend/internal/domain"
)

type FollowUsecase struct {
	users   domain.UserRepository
	follows domain.FollowRepository
}

// NewFollowUsecase はフォローの手順を作る。
// 引数: users (domain.UserRepository) ユーザー保存先, follows (domain.FollowRepository) フォロー保存先
// 戻り値: (*FollowUsecase) 作った手順
func NewFollowUsecase(users domain.UserRepository, follows domain.FollowRepository) *FollowUsecase {
	return &FollowUsecase{users: users, follows: follows}
}

// Follow は指定ユーザーをフォローする。
// 引数: ctx (context.Context) 中断と期限, followerID (int64) 操作する人, handle (string) 相手
// 戻り値: (error) 自分自身は *ValidationError、相手が無ければ ErrNotFound
func (u *FollowUsecase) Follow(ctx context.Context, followerID int64, handle string) error {
	// 相手の特定
	target, err := u.users.FindByHandle(ctx, handle)
	if err != nil {
		return err
	}

	// 自分自身は対象外
	if target.ID == followerID {
		return &domain.ValidationError{Field: "handle", Message: "自分自身はフォローできません"}
	}

	// 保存
	return u.follows.Follow(ctx, followerID, target.ID)
}

// Unfollow は指定ユーザーのフォローを解除する。
// 引数: ctx (context.Context) 中断と期限, followerID (int64) 操作する人, handle (string) 相手
// 戻り値: (error) 相手が無ければ ErrNotFound
func (u *FollowUsecase) Unfollow(ctx context.Context, followerID int64, handle string) error {
	// 相手の特定
	target, err := u.users.FindByHandle(ctx, handle)
	if err != nil {
		return err
	}

	// 削除
	return u.follows.Unfollow(ctx, followerID, target.ID)
}
