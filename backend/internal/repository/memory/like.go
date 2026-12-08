package memory

import "context"

type LikeRepo struct{ store *Store }

// Like はいいねを保存する。
// 引数: _ (context.Context) 未使用, userID (int64) 押した人, postID (int64) 投稿
// 戻り値: (error) 常に nil
func (r *LikeRepo) Like(_ context.Context, userID, postID int64) error {
	// 排他制御
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	// いいねの記録
	r.store.likes[likeKey{userID, postID}] = true
	return nil
}

// Unlike はいいねを削除する。
// 引数: _ (context.Context) 未使用, userID (int64) 押した人, postID (int64) 投稿
// 戻り値: (error) 常に nil
func (r *LikeRepo) Unlike(_ context.Context, userID, postID int64) error {
	// 排他制御
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	// いいねの削除
	delete(r.store.likes, likeKey{userID, postID})
	return nil
}
