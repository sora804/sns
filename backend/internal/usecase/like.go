package usecase

import (
	"context"

	"github.com/sora804/sns/backend/internal/domain"
)

type LikeUsecase struct {
	posts domain.PostRepository
	likes domain.LikeRepository
}

// NewLikeUsecase はいいねの手順を作る。
// 引数: posts (domain.PostRepository) 投稿保存先, likes (domain.LikeRepository) いいね保存先
// 戻り値: (*LikeUsecase) 作った手順
func NewLikeUsecase(posts domain.PostRepository, likes domain.LikeRepository) *LikeUsecase {
	return &LikeUsecase{posts: posts, likes: likes}
}

// Like は投稿にいいねを付ける。
// 引数: ctx (context.Context) 中断と期限, userID (int64) 操作する人, postID (int64) 投稿
// 戻り値: (error) 投稿が無ければ ErrNotFound
func (u *LikeUsecase) Like(ctx context.Context, userID, postID int64) error {
	// 投稿の存在確認
	if _, err := u.posts.Get(ctx, postID, userID); err != nil {
		return err
	}

	// 保存
	return u.likes.Like(ctx, userID, postID)
}

// Unlike は投稿のいいねを取り消す。
// 引数: ctx (context.Context) 中断と期限, userID (int64) 操作する人, postID (int64) 投稿
// 戻り値: (error) 投稿が無ければ ErrNotFound
func (u *LikeUsecase) Unlike(ctx context.Context, userID, postID int64) error {
	// 投稿の存在確認
	if _, err := u.posts.Get(ctx, postID, userID); err != nil {
		return err
	}

	// 削除
	return u.likes.Unlike(ctx, userID, postID)
}
