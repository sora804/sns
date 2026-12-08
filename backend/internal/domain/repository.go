package domain

import (
	"context"
	"time"
)

// リポジトリのインターフェース。実装は internal/repository 以下にある。

// Session はログイン状態の保存内容。TokenHash はトークンのハッシュ値。
type Session struct {
	TokenHash string
	UserID    int64
	ExpiresAt time.Time
}

// PostQuery は投稿一覧の取得条件。
type PostQuery struct {
	ViewerID int64 // 閲覧者。未ログインなら 0
	AuthorID int64 // ListByUser でだけ使う投稿者
	Before   int64 // この ID より古いものを返すカーソル。0 なら先頭から
	Limit    int   // 最大件数
}

type UserRepository interface {
	// Create は user を保存し、ID と CreatedAt を設定する。
	// 引数: ctx (context.Context) 中断と期限, user (*User) 保存するユーザー
	// 戻り値: (error) ハンドルまたはメールが重複したら ErrConflict
	Create(ctx context.Context, user *User) error
	// FindByID は ID でユーザーを探す。
	// 引数: ctx (context.Context) 中断と期限, id (int64) ユーザーID
	// 戻り値: (*User) 見つかったユーザー, (error) 無ければ ErrNotFound
	FindByID(ctx context.Context, id int64) (*User, error)
	// FindByHandle は大文字小文字を区別せずハンドルでユーザーを探す。
	// 引数: ctx (context.Context) 中断と期限, handle (string) ハンドル
	// 戻り値: (*User) 見つかったユーザー, (error) 無ければ ErrNotFound
	FindByHandle(ctx context.Context, handle string) (*User, error)
	// FindByEmail はメールアドレスでユーザーを探す。
	// 引数: ctx (context.Context) 中断と期限, email (string) 小文字のメールアドレス
	// 戻り値: (*User) 見つかったユーザー, (error) 無ければ ErrNotFound
	FindByEmail(ctx context.Context, email string) (*User, error)
	// FindProfile はプロフィール表示用の情報を取得する。
	// 引数: ctx (context.Context) 中断と期限, handle (string) 対象, viewerID (int64) 閲覧者
	// 戻り値: (*UserProfile) プロフィール, (error) 無ければ ErrNotFound
	FindProfile(ctx context.Context, handle string, viewerID int64) (*UserProfile, error)
}

type SessionRepository interface {
	// Create はセッションを保存する。
	// 引数: ctx (context.Context) 中断と期限, session (Session) 保存内容
	// 戻り値: (error) 保存の失敗
	Create(ctx context.Context, session Session) error
	// FindUserID は有効期限内のセッションのユーザー ID を返す。
	// 引数: ctx (context.Context) 中断と期限, tokenHash (string) トークンのハッシュ, now (time.Time) 現在時刻
	// 戻り値: (int64) ユーザーID, (error) 無ければ ErrNotFound
	FindUserID(ctx context.Context, tokenHash string, now time.Time) (int64, error)
	// Delete はセッションを削除する。
	// 引数: ctx (context.Context) 中断と期限, tokenHash (string) トークンのハッシュ
	// 戻り値: (error) 削除の失敗
	Delete(ctx context.Context, tokenHash string) error
}

type PostRepository interface {
	// Create は post を保存し、ID と CreatedAt を設定する。
	// 引数: ctx (context.Context) 中断と期限, post (*Post) 保存する投稿
	// 戻り値: (error) 保存の失敗
	Create(ctx context.Context, post *Post) error
	// Get は削除されていない投稿を取得する。
	// 引数: ctx (context.Context) 中断と期限, id (int64) 投稿ID, viewerID (int64) 閲覧者
	// 戻り値: (*PostView) 投稿, (error) 無ければ ErrNotFound
	Get(ctx context.Context, id, viewerID int64) (*PostView, error)
	// Delete は投稿を論理削除する。
	// 引数: ctx (context.Context) 中断と期限, id (int64) 投稿ID
	// 戻り値: (error) 無ければ ErrNotFound
	Delete(ctx context.Context, id int64) error
	// ListHome は本人とフォロー中ユーザーの投稿を新しい順に返す。
	// 引数: ctx (context.Context) 中断と期限, query (PostQuery) 取得条件
	// 戻り値: ([]PostView) 投稿一覧, (error) 取得の失敗
	ListHome(ctx context.Context, query PostQuery) ([]PostView, error)
	// ListByUser は指定した投稿者の投稿を新しい順に返す。
	// 引数: ctx (context.Context) 中断と期限, query (PostQuery) 取得条件
	// 戻り値: ([]PostView) 投稿一覧, (error) 取得の失敗
	ListByUser(ctx context.Context, query PostQuery) ([]PostView, error)
}

// FollowRepository と LikeRepository の操作は冪等（既に済みでもエラーにしない）。
type FollowRepository interface {
	// Follow はフォロー関係を作る。
	// 引数: ctx (context.Context) 中断と期限, followerID (int64) する側, followeeID (int64) される側
	// 戻り値: (error) 保存の失敗
	Follow(ctx context.Context, followerID, followeeID int64) error
	// Unfollow はフォロー関係を消す。
	// 引数: ctx (context.Context) 中断と期限, followerID (int64) する側, followeeID (int64) される側
	// 戻り値: (error) 削除の失敗
	Unfollow(ctx context.Context, followerID, followeeID int64) error
}

type LikeRepository interface {
	// Like はいいねを付ける。
	// 引数: ctx (context.Context) 中断と期限, userID (int64) 押した人, postID (int64) 投稿
	// 戻り値: (error) 保存の失敗
	Like(ctx context.Context, userID, postID int64) error
	// Unlike はいいねを取り消す。
	// 引数: ctx (context.Context) 中断と期限, userID (int64) 押した人, postID (int64) 投稿
	// 戻り値: (error) 削除の失敗
	Unlike(ctx context.Context, userID, postID int64) error
}

type PasswordHasher interface {
	// Hash はパスワードをハッシュ化する。
	// 引数: password (string) 平文パスワード
	// 戻り値: (string) ハッシュ文字列, (error) 生成の失敗
	Hash(password string) (string, error)
	// Verify はパスワードがハッシュと一致するか調べる。
	// 引数: hash (string) 保存済みハッシュ, password (string) 平文パスワード
	// 戻り値: (bool) 一致すれば true
	Verify(hash, password string) bool
}
