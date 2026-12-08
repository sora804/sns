package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sora804/sns/backend/internal/domain"
)

type UserRepo struct{ db *pgxpool.Pool }

// listUserColumns は users の取得列を返す。順番は listUserFields と合わせる。
// 引数: なし
// 戻り値: (string) SELECT の列一覧
func listUserColumns() string {
	return `id, handle, display_name, email, password_hash, bio, created_at`
}

// listUserFields は Scan の書き込み先を列の順に返す。
// 引数: user (*domain.User) 書き込むユーザー
// 戻り値: ([]any) 各項目のポインタ
func listUserFields(user *domain.User) []any {
	return []any{&user.ID, &user.Handle, &user.DisplayName, &user.Email, &user.PasswordHash, &user.Bio, &user.CreatedAt}
}

// Create はユーザーを保存し、ID と作成日時を設定する。
// 引数: ctx (context.Context) 中断と期限, user (*domain.User) 保存対象
// 戻り値: (error) 重複は ErrConflict
func (r *UserRepo) Create(ctx context.Context, user *domain.User) error {
	// 挿入して採番値を受け取る
	err := r.db.QueryRow(ctx,
		`INSERT INTO users (handle, display_name, email, password_hash) VALUES ($1, $2, $3, $4) RETURNING id, created_at`,
		user.Handle, user.DisplayName, user.Email, user.PasswordHash).Scan(&user.ID, &user.CreatedAt)
	return convertError(err)
}

// findOne は条件に合うユーザーを1件取得する。
// 引数: ctx (context.Context) 中断と期限, condition (string) 固定の WHERE 句, value (any) $1 に入れる値
// 戻り値: (*domain.User) ユーザー, (error) 無ければ ErrNotFound
func (r *UserRepo) findOne(ctx context.Context, condition string, value any) (*domain.User, error) {
	// 問い合わせ
	row := r.db.QueryRow(ctx, `SELECT `+listUserColumns()+` FROM users WHERE `+condition, value)

	// 読み取り
	var user domain.User
	if err := row.Scan(listUserFields(&user)...); err != nil {
		return nil, convertError(err)
	}
	return &user, nil
}

// FindByID は ID で探す。
// 引数: ctx (context.Context) 中断と期限, id (int64) ユーザーID
// 戻り値: (*domain.User) ユーザー, (error) 無ければ ErrNotFound
func (r *UserRepo) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	return r.findOne(ctx, `id = $1`, id)
}

// FindByHandle は大文字小文字を区別せずハンドルで探す。
// 引数: ctx (context.Context) 中断と期限, handle (string) ハンドル
// 戻り値: (*domain.User) ユーザー, (error) 無ければ ErrNotFound
func (r *UserRepo) FindByHandle(ctx context.Context, handle string) (*domain.User, error) {
	return r.findOne(ctx, `lower(handle) = lower($1)`, handle)
}

// FindByEmail はメールアドレスで探す。
// 引数: ctx (context.Context) 中断と期限, email (string) メールアドレス
// 戻り値: (*domain.User) ユーザー, (error) 無ければ ErrNotFound
func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	return r.findOne(ctx, `email = $1`, email)
}

// FindProfile はプロフィール表示用の情報を取得する。
// 引数: ctx (context.Context) 中断と期限, handle (string) 対象, viewerID (int64) 閲覧者
// 戻り値: (*domain.UserProfile) プロフィール, (error) 無ければ ErrNotFound
func (r *UserRepo) FindProfile(ctx context.Context, handle string, viewerID int64) (*domain.UserProfile, error) {
	// 問い合わせ
	row := r.db.QueryRow(ctx, `
		SELECT `+listUserColumns()+`,
		  (SELECT count(*) FROM follows WHERE followee_id = u.id),
		  (SELECT count(*) FROM follows WHERE follower_id = u.id),
		  (SELECT count(*) FROM posts WHERE user_id = u.id AND deleted_at IS NULL),
		  EXISTS (SELECT 1 FROM follows WHERE follower_id = $2 AND followee_id = u.id)
		FROM users u WHERE lower(u.handle) = lower($1)`, handle, viewerID)

	// 読み取り
	return scanProfile(row)
}

// scanProfile は問い合わせ結果をプロフィールにする。
// 引数: row (pgx.Row) 結果の1行
// 戻り値: (*domain.UserProfile) プロフィール, (error) 無ければ ErrNotFound
func scanProfile(row pgx.Row) (*domain.UserProfile, error) {
	// 書き込み先の組み立て
	var profile domain.UserProfile
	fields := append(listUserFields(&profile.User),
		&profile.FollowerCount, &profile.FollowingCount, &profile.PostCount, &profile.IsFollowing)

	// 読み取り
	if err := row.Scan(fields...); err != nil {
		return nil, convertError(err)
	}
	return &profile, nil
}
