package usecase

import (
	"context"

	"github.com/sora804/sns/backend/internal/domain"
)

type PostUsecase struct {
	posts domain.PostRepository
}

// NewPostUsecase は投稿の手順を作る。
// 引数: posts (domain.PostRepository) 投稿保存先
// 戻り値: (*PostUsecase) 作った手順
func NewPostUsecase(posts domain.PostRepository) *PostUsecase {
	return &PostUsecase{posts: posts}
}

// Create は投稿を保存し、表示用の形で返す。
// 引数: ctx (context.Context) 中断と期限, userID (int64) 投稿者, body (string) 本文
// 戻り値: (*domain.PostView) 投稿, (error) 入力不正か保存の失敗
func (u *PostUsecase) Create(ctx context.Context, userID int64, body string) (*domain.PostView, error) {
	// 投稿の作成
	post, err := domain.NewPost(userID, body)
	if err != nil {
		return nil, err
	}

	// 保存
	if err := u.posts.Create(ctx, post); err != nil {
		return nil, err
	}

	// 表示用の取得
	return u.posts.Get(ctx, post.ID, userID)
}

// Get は投稿を取得する。
// 引数: ctx (context.Context) 中断と期限, id (int64) 投稿ID, viewerID (int64) 閲覧者（未ログインなら 0）
// 戻り値: (*domain.PostView) 投稿, (error) 無ければ ErrNotFound
func (u *PostUsecase) Get(ctx context.Context, id, viewerID int64) (*domain.PostView, error) {
	return u.posts.Get(ctx, id, viewerID)
}

// Delete は投稿を削除する。投稿者本人だけが行える。
// 引数: ctx (context.Context) 中断と期限, userID (int64) 操作する人, id (int64) 投稿ID
// 戻り値: (error) 他人なら ErrForbidden、無ければ ErrNotFound
func (u *PostUsecase) Delete(ctx context.Context, userID, id int64) error {
	// 対象の取得
	post, err := u.posts.Get(ctx, id, userID)
	if err != nil {
		return err
	}

	// 権限の確認
	if post.UserID != userID {
		return domain.ErrForbidden
	}

	// 削除
	return u.posts.Delete(ctx, id)
}
