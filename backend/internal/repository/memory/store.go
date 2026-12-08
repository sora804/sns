// Package memory はテストやDBなしの動作確認に使う、メモリ上のリポジトリ実装。
package memory

import (
	"sync"

	"github.com/sora804/sns/backend/internal/domain"
)

// Store は全リポジトリが共有するデータを持ち、リポジトリを公開する。
type Store struct {
	mu       sync.Mutex
	nextUser int64
	nextPost int64
	users    map[int64]*domain.User
	sessions map[string]domain.Session
	posts    map[int64]*domain.Post
	deleted  map[int64]bool
	follows  map[followKey]bool
	likes    map[likeKey]bool

	Users    *UserRepo
	Sessions *SessionRepo
	Posts    *PostRepo
	Follows  *FollowRepo
	Likes    *LikeRepo
}

type followKey struct{ followerID, followeeID int64 }

type likeKey struct{ userID, postID int64 }

// New は空のデータ置き場を作る。
// 引数: なし
// 戻り値: (*Store) リポジトリ一式を持つ置き場
func New() *Store {
	// データの初期化
	store := &Store{
		users:    map[int64]*domain.User{},
		sessions: map[string]domain.Session{},
		posts:    map[int64]*domain.Post{},
		deleted:  map[int64]bool{},
		follows:  map[followKey]bool{},
		likes:    map[likeKey]bool{},
	}

	// リポジトリの接続
	store.Users = &UserRepo{store}
	store.Sessions = &SessionRepo{store}
	store.Posts = &PostRepo{store}
	store.Follows = &FollowRepo{store}
	store.Likes = &LikeRepo{store}
	return store
}
