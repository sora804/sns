package memory

import (
	"context"
	"strings"
	"time"

	"github.com/sora804/sns/backend/internal/domain"
)

type UserRepo struct{ store *Store }

// Create はユーザーを保存し、ID と作成日時を設定する。
// 引数: _ (context.Context) 未使用, user (*domain.User) 保存対象
// 戻り値: (error) 重複は ErrConflict
func (r *UserRepo) Create(_ context.Context, user *domain.User) error {
	// 排他制御
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	// 重複の確認
	if r.isTaken(user) {
		return domain.ErrConflict
	}

	// ID の採番
	r.store.nextUser++
	user.ID = r.store.nextUser
	user.CreatedAt = time.Now()

	// 複製して保存
	saved := *user
	r.store.users[user.ID] = &saved
	return nil
}

// isTaken はハンドルかメールが使用済みか調べる。呼び出し側で mu を保持していること。
// 引数: candidate (*domain.User) 登録しようとするユーザー
// 戻り値: (bool) 使用済みなら true
func (r *UserRepo) isTaken(candidate *domain.User) bool {
	// ハンドルかメールが一致するユーザーを探す
	for _, existing := range r.store.users {
		if strings.EqualFold(existing.Handle, candidate.Handle) || existing.Email == candidate.Email {
			return true
		}
	}
	return false
}

// findFirst は条件に合うユーザーの複製を返す。
// 引数: matches (func(*domain.User) bool) 判定条件
// 戻り値: (*domain.User) 複製, (error) 無ければ ErrNotFound
func (r *UserRepo) findFirst(matches func(*domain.User) bool) (*domain.User, error) {
	// 排他制御
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	// 全件から検索
	for _, user := range r.store.users {
		if matches(user) {
			found := *user
			return &found, nil
		}
	}
	return nil, domain.ErrNotFound
}

// FindByID は ID で探す。
// 引数: _ (context.Context) 未使用, id (int64) ユーザーID
// 戻り値: (*domain.User) ユーザー, (error) 無ければ ErrNotFound
func (r *UserRepo) FindByID(_ context.Context, id int64) (*domain.User, error) {
	return r.findFirst(func(user *domain.User) bool { return user.ID == id })
}

// FindByHandle は大文字小文字を区別せずハンドルで探す。
// 引数: _ (context.Context) 未使用, handle (string) ハンドル
// 戻り値: (*domain.User) ユーザー, (error) 無ければ ErrNotFound
func (r *UserRepo) FindByHandle(_ context.Context, handle string) (*domain.User, error) {
	return r.findFirst(func(user *domain.User) bool { return strings.EqualFold(user.Handle, handle) })
}

// FindByEmail はメールアドレスで探す。
// 引数: _ (context.Context) 未使用, email (string) メールアドレス
// 戻り値: (*domain.User) ユーザー, (error) 無ければ ErrNotFound
func (r *UserRepo) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	// 小文字に揃えて検索
	lowered := strings.ToLower(email)
	return r.findFirst(func(user *domain.User) bool { return user.Email == lowered })
}

// FindProfile はプロフィール表示用の情報を集計する。
// 引数: ctx (context.Context) 中断と期限, handle (string) 対象, viewerID (int64) 閲覧者
// 戻り値: (*domain.UserProfile) プロフィール, (error) 無ければ ErrNotFound
func (r *UserRepo) FindProfile(ctx context.Context, handle string, viewerID int64) (*domain.UserProfile, error) {
	// 対象の特定
	user, err := r.FindByHandle(ctx, handle)
	if err != nil {
		return nil, err
	}

	// 排他制御（FindByHandle 内でもロックするため、検索の後で取る）
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	// 件数と関係の集計
	profile := &domain.UserProfile{User: *user}
	profile.FollowerCount, profile.FollowingCount = r.store.countFollows(user.ID)
	profile.PostCount = r.store.countPosts(user.ID)
	profile.IsFollowing = r.store.follows[followKey{viewerID, user.ID}]
	return profile, nil
}

// countFollows はフォロワー数とフォロー数を数える。呼び出し側で mu を保持していること。
// 引数: userID (int64) 対象
// 戻り値: followers (int) フォロワー数, following (int) フォロー数
func (s *Store) countFollows(userID int64) (followers, following int) {
	// フォロワー数とフォロー数を同時に数える
	for key := range s.follows {
		if key.followeeID == userID {
			followers++
		}
		if key.followerID == userID {
			following++
		}
	}
	return followers, following
}

// countPosts は削除されていない投稿を数える。呼び出し側で mu を保持していること。
// 引数: userID (int64) 投稿者
// 戻り値: (int) 件数
func (s *Store) countPosts(userID int64) int {
	// 削除されていない投稿を数える
	count := 0
	for id, post := range s.posts {
		if post.UserID == userID && !s.deleted[id] {
			count++
		}
	}
	return count
}
