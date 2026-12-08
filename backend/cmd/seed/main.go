// ローカル確認用のテストデータを投入する。何度実行しても重複しない。
//
//	cd backend
//	DATABASE_URL="postgres://sns@127.0.0.1:5433/sns?sslmode=disable" go run ./cmd/seed
//
// 安全のため、接続先が localhost / 127.0.0.1 以外のときは実行しない。
package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sora804/sns/backend/internal/domain"
	"github.com/sora804/sns/backend/internal/repository/postgres"
	"github.com/sora804/sns/backend/internal/security"
	"github.com/sora804/sns/backend/internal/usecase"
	"github.com/sora804/sns/backend/migrations"
)

type seedUser struct{ handle, displayName string }

type seedPost struct{ handle, body string }

type seedFollow struct{ follower, followee string }

// seedData は投入するテストデータ。
type seedData struct {
	users   []seedUser
	posts   []seedPost
	follows []seedFollow
}

// newSeedData は投入内容を返す。alice と bob は相互フォロー。carol は誰もフォローしない。
// 引数: なし
// 戻り値: (seedData) テストデータ
func newSeedData() seedData {
	// ユーザー、投稿、フォローの定義
	return seedData{
		users: []seedUser{{"alice", "アリス"}, {"bob", "ボブ"}, {"carol", "キャロル"}},
		posts: []seedPost{
			{"alice", "はじめまして、アリスです。"},
			{"bob", "ボブです。よろしくお願いします。"},
			{"alice", "今日はいい天気ですね。☀️"},
			{"carol", "キャロルです。まだ誰もフォローしていません。"},
			{"bob", "140文字までの短い投稿ができます。"},
		},
		follows: []seedFollow{{"alice", "bob"}, {"bob", "alice"}},
	}
}

// seedStores は投入に使うリポジトリ。
type seedStores struct {
	users    domain.UserRepository
	sessions domain.SessionRepository
	posts    domain.PostRepository
	follows  domain.FollowRepository
}

// seeder はテストデータを投入する。
type seeder struct {
	users     domain.UserRepository
	auth      *usecase.AuthUsecase
	posts     *usecase.PostUsecase
	timelines *usecase.TimelineUsecase
	follows   *usecase.FollowUsecase
}

// newSeeder は投入担当を作る。
// 引数: stores (seedStores) 保存先, hasher (domain.PasswordHasher) ハッシュ化担当
// 戻り値: (*seeder) 投入担当
func newSeeder(stores seedStores, hasher domain.PasswordHasher) *seeder {
	// 保存先から各ユースケースを組み立てる
	return &seeder{
		users:     stores.users,
		auth:      usecase.NewAuthUsecase(stores.users, stores.sessions, hasher),
		posts:     usecase.NewPostUsecase(stores.posts),
		timelines: usecase.NewTimelineUsecase(stores.posts, stores.users),
		follows:   usecase.NewFollowUsecase(stores.users, stores.follows),
	}
}

// main はシードを実行し、失敗したら終了コード 1 で終わる。
// 引数: なし
// 戻り値: なし
func main() {
	// 実行と失敗時の終了
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
}

// run は接続先を確認してからテストデータを投入する。
// 引数: なし
// 戻り値: (error) 確認、接続、投入の失敗
func run() error {
	// 接続先の安全確認
	databaseURL := os.Getenv("DATABASE_URL")
	if err := validateLocalDatabaseURL(databaseURL); err != nil {
		return err
	}

	// DB の準備
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, pool, migrations.FS); err != nil {
		return err
	}

	// 投入
	repos := postgres.New(pool)
	stores := seedStores{users: repos.Users, sessions: repos.Sessions, posts: repos.Posts, follows: repos.Follows}
	worker := newSeeder(stores, security.NewArgon2Hasher(security.NewDefaultParams()))
	if err := worker.seed(ctx, newSeedData()); err != nil {
		return err
	}

	// 完了の表示
	fmt.Println("完了。パスワードは cmd/seed/main.go の testPassword を参照")
	return nil
}

// validateLocalDatabaseURL は接続先がこの PC の DB かを確認する。
// 引数: databaseURL (string) 接続文字列
// 戻り値: (error) 未設定、形式不正、ローカル以外
func validateLocalDatabaseURL(databaseURL string) error {
	// 形式の確認
	parsed, err := url.Parse(databaseURL)
	if err != nil || databaseURL == "" {
		return errors.New("DATABASE_URL が設定されていないか、形式が正しくありません")
	}

	// ホスト名の確認
	host := parsed.Hostname()
	if !slices.Contains([]string{"localhost", "127.0.0.1", "::1"}, host) {
		return fmt.Errorf("接続先が %q です。シードはローカルのDBにだけ投入できます", host)
	}
	return nil
}

// seed はユーザー、投稿、フォローの順に投入する。
// 引数: ctx (context.Context) 中断と期限, data (seedData) テストデータ
// 戻り値: (error) 投入の失敗
func (s *seeder) seed(ctx context.Context, data seedData) error {
	// ユーザー
	userIDs, err := s.seedUsers(ctx, data.users)
	if err != nil {
		return err
	}

	// 投稿
	if err := s.seedPosts(ctx, data.posts, userIDs); err != nil {
		return err
	}

	// フォロー
	return s.seedFollows(ctx, data.follows, userIDs)
}

// seedUsers は全ユーザーを用意する。
// 引数: ctx (context.Context) 中断と期限, users ([]seedUser) 対象
// 戻り値: (map[string]int64) ハンドルごとの ID, (error) 登録か検索の失敗
func (s *seeder) seedUsers(ctx context.Context, users []seedUser) (map[string]int64, error) {
	// ID の記録先を用意
	userIDs := map[string]int64{}

	// ユーザーを順に用意して ID を記録
	for _, user := range users {
		id, err := s.ensureUser(ctx, user)
		if err != nil {
			return nil, err
		}
		userIDs[user.handle] = id
	}
	return userIDs, nil
}

// ensureUser はユーザーを登録し、登録済みなら既存の ID を返す。
// 引数: ctx (context.Context) 中断と期限, user (seedUser) 対象
// 戻り値: (int64) ユーザーID, (error) 登録か検索の失敗
func (s *seeder) ensureUser(ctx context.Context, user seedUser) (int64, error) {
	// テストアカウントのパスワード（ローカル確認専用。本番では絶対に使わない）
	const testPassword = "password123"
	email := user.handle + "@example.com"

	// 新規登録
	created, err := s.auth.Register(ctx, usecase.RegisterInput{
		Handle: user.handle, DisplayName: user.displayName, Email: email, Password: testPassword,
	})

	// 登録済みなら既存を使う
	if errors.Is(err, domain.ErrConflict) {
		return s.findExistingUserID(ctx, user.handle)
	}
	if err != nil {
		return 0, err
	}

	// 結果の表示
	fmt.Printf("作成: %s\n", email)
	return created.ID, nil
}

// findExistingUserID は登録済みユーザーの ID を調べる。
// 引数: ctx (context.Context) 中断と期限, handle (string) ハンドル
// 戻り値: (int64) ユーザーID, (error) 検索の失敗
func (s *seeder) findExistingUserID(ctx context.Context, handle string) (int64, error) {
	// 検索
	existing, err := s.users.FindByHandle(ctx, handle)
	if err != nil {
		return 0, err
	}

	// 結果の表示
	fmt.Printf("既存: %s\n", existing.Email)
	return existing.ID, nil
}

// seedPosts は投稿が1件も無いユーザーにだけ投稿を入れる（再実行しても増えない）。
// 引数: ctx (context.Context) 中断と期限, posts ([]seedPost) 対象, userIDs (map[string]int64) ハンドルごとの ID
// 戻り値: (error) 確認か投稿の失敗
func (s *seeder) seedPosts(ctx context.Context, posts []seedPost, userIDs map[string]int64) error {
	// 投入前に、投稿の無いユーザーを確定
	needsPosts, err := s.findUsersWithoutPosts(ctx, userIDs)
	if err != nil {
		return err
	}

	// 対象ユーザーの投稿を作成
	for _, post := range posts {
		if !needsPosts[post.handle] {
			continue
		}
		if _, err := s.posts.Create(ctx, userIDs[post.handle], post.body); err != nil {
			return err
		}
	}
	return nil
}

// findUsersWithoutPosts は投稿が無いユーザーを調べる。
// 引数: ctx (context.Context) 中断と期限, userIDs (map[string]int64) ハンドルごとの ID
// 戻り値: (map[string]bool) 投稿が無ければ true, (error) 取得の失敗
func (s *seeder) findUsersWithoutPosts(ctx context.Context, userIDs map[string]int64) (map[string]bool, error) {
	// ユーザーごとに投稿の有無を調べる
	withoutPosts := map[string]bool{}
	for handle := range userIDs {
		// 有無の確認だけなので1件取得
		page, err := s.timelines.ListByUser(ctx, handle, usecase.ListInput{Limit: 1})
		if err != nil {
			return nil, err
		}
		withoutPosts[handle] = len(page.Items) == 0
	}
	return withoutPosts, nil
}

// seedFollows はフォロー関係を作る（済みでもエラーにならない）。
// 引数: ctx (context.Context) 中断と期限, follows ([]seedFollow) 関係, userIDs (map[string]int64) ハンドルごとの ID
// 戻り値: (error) フォローの失敗
func (s *seeder) seedFollows(ctx context.Context, follows []seedFollow, userIDs map[string]int64) error {
	// 関係を順に作成
	for _, follow := range follows {
		if err := s.follows.Follow(ctx, userIDs[follow.follower], follow.followee); err != nil {
			return err
		}
	}
	return nil
}
