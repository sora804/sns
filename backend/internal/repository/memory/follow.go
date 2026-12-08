package memory

import "context"

type FollowRepo struct{ store *Store }

// Follow はフォロー関係を保存する。
// 引数: _ (context.Context) 未使用, followerID (int64) する側, followeeID (int64) される側
// 戻り値: (error) 常に nil
func (r *FollowRepo) Follow(_ context.Context, followerID, followeeID int64) error {
	// 排他制御
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	// 関係の記録
	r.store.follows[followKey{followerID, followeeID}] = true
	return nil
}

// Unfollow はフォロー関係を削除する。
// 引数: _ (context.Context) 未使用, followerID (int64) する側, followeeID (int64) される側
// 戻り値: (error) 常に nil
func (r *FollowRepo) Unfollow(_ context.Context, followerID, followeeID int64) error {
	// 排他制御
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	// 関係の削除
	delete(r.store.follows, followKey{followerID, followeeID})
	return nil
}
