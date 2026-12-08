package postgres_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sora804/sns/backend/internal/domain"
	"github.com/sora804/sns/backend/internal/repository/postgres"
	"github.com/sora804/sns/backend/migrations"
)

// fixture は結合テストで使う接続とリポジトリ。
type fixture struct {
	ctx   context.Context
	pool  *pgxpool.Pool
	repos *postgres.Repos
}

// setup は空のテーブルを持つテスト環境を作る。
// TEST_DATABASE_URL が設定されているときだけ実行する結合テスト（CIでは設定済み）。
// テストごとにテーブルを空にするので、本番や開発用のDBを指定しないこと。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: (fixture) テスト環境
func setup(t *testing.T) fixture {
	// 失敗位置を呼び出し元にする
	t.Helper()

	// 接続先の確認
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL が未設定のためスキップ")
	}

	// 接続
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	// マイグレーション（2回目は何もしないことも確認）
	for range 2 {
		if err := postgres.Migrate(ctx, pool, migrations.FS); err != nil {
			t.Fatal(err)
		}
	}

	// データの初期化
	if _, err := pool.Exec(ctx, `TRUNCATE users, sessions, posts, follows, likes RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}
	return fixture{ctx: ctx, pool: pool, repos: postgres.New(pool)}
}

// buildUser は保存前のユーザーを作る。
// 引数: t (*testing.T) テストの実行状態, handle (string) ハンドル, email (string) メール
// 戻り値: (*domain.User) 未保存のユーザー
func buildUser(t *testing.T, handle, email string) *domain.User {
	// 検証を通してユーザーを組み立てる
	t.Helper()
	user, err := domain.NewUser(domain.NewUserInput{Handle: handle, DisplayName: handle, Email: email, PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

// createUser はユーザーを保存する。
// 引数: t (*testing.T) テストの実行状態, handle (string) ハンドル
// 戻り値: (*domain.User) 保存したユーザー
func (f fixture) createUser(t *testing.T, handle string) *domain.User {
	// 組み立てて保存
	t.Helper()
	user := buildUser(t, handle, handle+"@example.com")
	if err := f.repos.Users.Create(f.ctx, user); err != nil {
		t.Fatal(err)
	}
	return user
}

// TestUsersUniqueness は重複の拒否と検索を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestUsersUniqueness(t *testing.T) {
	// 登録済みユーザーを用意
	f := setup(t)
	f.createUser(t, "alice")

	// 大文字小文字違いのハンドルは重複
	if err := f.repos.Users.Create(f.ctx, buildUser(t, "ALICE", "other@example.com")); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("ハンドル重複: %v", err)
	}

	// ハンドル検索は大文字小文字を区別しない
	if _, err := f.repos.Users.FindByHandle(f.ctx, "Alice"); err != nil {
		t.Errorf("大文字小文字を無視した検索: %v", err)
	}

	// 存在しない対象は見つからない
	if _, err := f.repos.Users.FindByEmail(f.ctx, "nobody@example.com"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("存在しないメール: %v", err)
	}
	if _, err := f.repos.Users.FindProfile(f.ctx, "nobody", 0); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("存在しないプロフィール: %v", err)
	}
}

// TestSessions はセッションの保存、期限、削除を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestSessions(t *testing.T) {
	// セッションを保存
	f := setup(t)
	user := f.createUser(t, "alice")
	now := time.Now()
	if err := f.repos.Sessions.Create(f.ctx, domain.Session{TokenHash: "tok", UserID: user.ID, ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	// 期限内は取得できる
	if id, err := f.repos.Sessions.FindUserID(f.ctx, "tok", now); err != nil || id != user.ID {
		t.Fatalf("id = %d, err = %v", id, err)
	}

	// 期限切れは無効
	if _, err := f.repos.Sessions.FindUserID(f.ctx, "tok", now.Add(2*time.Hour)); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("期限切れ: %v", err)
	}

	// 削除後は取得できない
	_ = f.repos.Sessions.Delete(f.ctx, "tok")
	if _, err := f.repos.Sessions.FindUserID(f.ctx, "tok", now); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("削除後: %v", err)
	}
}

// TestPostsTimelineLikesAndFollows は一覧、いいね、集計、削除を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestPostsTimelineLikesAndFollows(t *testing.T) {
	// 3人の投稿とフォローを用意
	f := setup(t)
	r, ctx := f.repos, f.ctx
	a, b, c := f.createUser(t, "alice"), f.createUser(t, "bob"), f.createUser(t, "carol")
	for _, p := range []*domain.Post{{UserID: a.ID, Body: "a1"}, {UserID: b.ID, Body: "b1"}, {UserID: c.ID, Body: "c1"}, {UserID: b.ID, Body: "b2"}} {
		if err := r.Posts.Create(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	_ = r.Follows.Follow(ctx, a.ID, b.ID)
	_ = r.Follows.Follow(ctx, a.ID, b.ID) // 冪等

	// ホーム、カーソル、ユーザー別の一覧を確認
	home, err := r.Posts.ListHome(ctx, domain.PostQuery{ViewerID: a.ID, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(home) != 3 || home[0].Body != "b2" || home[2].Body != "a1" { // a(本人)+b、c は出ない
		t.Fatalf("home = %+v", home)
	}
	older, _ := r.Posts.ListHome(ctx, domain.PostQuery{ViewerID: a.ID, Before: home[0].ID, Limit: 10})
	if len(older) != 2 {
		t.Errorf("cursor 後 = %d件", len(older))
	}
	byBob, err := r.Posts.ListByUser(ctx, domain.PostQuery{ViewerID: a.ID, AuthorID: b.ID, Limit: 10})
	if err != nil || len(byBob) != 2 {
		t.Errorf("ユーザー別 = %+v, %v", byBob, err)
	}

	// いいねは重複して数えない
	_ = r.Likes.Like(ctx, a.ID, home[0].ID)
	_ = r.Likes.Like(ctx, a.ID, home[0].ID) // 冪等
	v, _ := r.Posts.Get(ctx, home[0].ID, a.ID)
	if v.LikeCount != 1 || !v.LikedByMe {
		t.Errorf("like = %+v", v)
	}

	// プロフィールの件数と関係を確認
	prof, err := r.Users.FindProfile(ctx, "bob", a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if prof.FollowerCount != 1 || prof.PostCount != 2 || !prof.IsFollowing {
		t.Errorf("profile = %+v", prof)
	}

	// 削除後は取得も再削除もできない
	if err := r.Posts.Delete(ctx, home[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Posts.Get(ctx, home[0].ID, a.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("論理削除後: %v", err)
	}
	if err := r.Posts.Delete(ctx, home[0].ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("二重削除: %v", err)
	}
}

// TestMigrateRollsBackBrokenSQL は失敗した SQL が履歴に残らないことを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestMigrateRollsBackBrokenSQL(t *testing.T) {
	// 壊れた SQL を適用して失敗させる
	f := setup(t)
	broken := fstest.MapFS{"999_broken.sql": {Data: []byte("THIS IS NOT SQL")}}
	if err := postgres.Migrate(f.ctx, f.pool, broken); err == nil {
		t.Fatal("壊れた SQL が成功した")
	}

	// 適用履歴が残らないことを確認
	var recorded bool
	err := f.pool.QueryRow(f.ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = '999_broken.sql')`).Scan(&recorded)
	if err != nil || recorded {
		t.Errorf("recorded = %v, err = %v", recorded, err)
	}
}
