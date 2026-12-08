package usecase

import (
	"context"

	"github.com/sora804/sns/backend/internal/domain"
)

type ProfileUsecase struct {
	users domain.UserRepository
}

// NewProfileUsecase はプロフィール取得の手順を作る。
// 引数: users (domain.UserRepository) ユーザー保存先
// 戻り値: (*ProfileUsecase) 作った手順
func NewProfileUsecase(users domain.UserRepository) *ProfileUsecase {
	return &ProfileUsecase{users: users}
}

// FindProfile はプロフィールを取得する。
// 引数: ctx (context.Context) 中断と期限, handle (string) 対象, viewerID (int64) 閲覧者
// 戻り値: (*domain.UserProfile) プロフィール, (error) 無ければ ErrNotFound
func (u *ProfileUsecase) FindProfile(ctx context.Context, handle string, viewerID int64) (*domain.UserProfile, error) {
	return u.users.FindProfile(ctx, handle, viewerID)
}
