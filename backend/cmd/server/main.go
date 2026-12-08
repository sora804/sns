// 起動と依存の組み立て（DI）だけを行う。
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sora804/sns/backend/internal/config"
	"github.com/sora804/sns/backend/internal/handler"
	"github.com/sora804/sns/backend/internal/repository/postgres"
	"github.com/sora804/sns/backend/internal/security"
	"github.com/sora804/sns/backend/internal/usecase"
	"github.com/sora804/sns/backend/migrations"
)

// main はサーバーを起動し、失敗したら終了コード 1 で終わる。
// 引数: なし
// 戻り値: なし
func main() {
	// 実行と失敗時の終了
	if err := run(); err != nil {
		slog.Error("起動に失敗", "err", err)
		os.Exit(1)
	}
}

// run は設定、DB、ルーターを順に準備して待ち受ける。
// 引数: なし
// 戻り値: (error) 準備か待ち受けの失敗
func run() error {
	// 設定の読み込み
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// 停止シグナルの受け付け
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// DB の準備
	pool, err := connectDatabase(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	// ルーターの組み立てと待ち受け
	router, err := buildRouter(pool, cfg.CookieSecure)
	if err != nil {
		return err
	}
	return serveUntilStopped(ctx, newHTTPServer(cfg.Addr, router))
}

// connectDatabase は接続を確認してマイグレーションを適用する。
// 引数: ctx (context.Context) 中断と期限, databaseURL (string) 接続先
// 戻り値: (*pgxpool.Pool) 使える接続プール, (error) 接続か適用の失敗
func connectDatabase(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	// 接続プールの作成
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	// 疎通確認とマイグレーション（失敗したら閉じる）
	if err := prepareSchema(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// prepareSchema は DB に届くことを確認してテーブルを最新にする。
// 引数: ctx (context.Context) 中断と期限, pool (*pgxpool.Pool) 接続先
// 戻り値: (error) 疎通か適用の失敗
func prepareSchema(ctx context.Context, pool *pgxpool.Pool) error {
	// 疎通確認
	if err := pool.Ping(ctx); err != nil {
		return err
	}

	// マイグレーション
	return postgres.Migrate(ctx, pool, migrations.FS)
}

// buildRouter はリポジトリ、ユースケース、handler をつなぐ。
// 引数: pool (*pgxpool.Pool) 接続先, cookieSecure (bool) Cookie を HTTPS 専用にするか
// 戻り値: (http.Handler) ルーター, (error) 組み立ての失敗
func buildRouter(pool *pgxpool.Pool, cookieSecure bool) (http.Handler, error) {
	// リポジトリとハッシュ化担当
	repos := postgres.New(pool)
	hasher := security.NewArgon2Hasher(security.NewDefaultParams())

	// ユースケースと handler
	return handler.NewRouter(handler.Deps{
		Auth:         usecase.NewAuthUsecase(repos.Users, repos.Sessions, hasher),
		Posts:        usecase.NewPostUsecase(repos.Posts),
		Timelines:    usecase.NewTimelineUsecase(repos.Posts, repos.Users),
		Profiles:     usecase.NewProfileUsecase(repos.Users),
		Follows:      usecase.NewFollowUsecase(repos.Users, repos.Follows),
		Likes:        usecase.NewLikeUsecase(repos.Posts, repos.Likes),
		CookieSecure: cookieSecure,
	})
}

// newHTTPServer は時間制限を付けたサーバーを作る。
// 引数: addr (string) 待ち受け先, router (http.Handler) 処理
// 戻り値: (*http.Server) 未起動のサーバー
func newHTTPServer(addr string, router http.Handler) *http.Server {
	// 接続を占有され続けないためのタイムアウト値
	const (
		readHeaderTimeout = 5 * time.Second
		readTimeout       = 15 * time.Second
		writeTimeout      = 30 * time.Second
		idleTimeout       = 60 * time.Second
	)

	// サーバーの組み立て
	return &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
}

// serveUntilStopped は待ち受けを始め、ctx が終了したら停止する。
// 引数: ctx (context.Context) 停止の合図, server (*http.Server) サーバー
// 戻り値: (error) 待ち受けか停止の失敗
func serveUntilStopped(ctx context.Context, server *http.Server) error {
	// 別の goroutine で待ち受け
	listenErr := make(chan error, 1)
	go func() { listenErr <- server.ListenAndServe() }()
	slog.Info("起動", "addr", server.Addr)

	// 失敗か停止の合図を待つ
	select {
	case err := <-listenErr:
		return err
	case <-ctx.Done():
		return shutdownServer(server)
	}
}

// shutdownServer は処理中のリクエストを待ってから停止する。
// 引数: server (*http.Server) サーバー
// 戻り値: (error) 時間内に止められなかった場合など
func shutdownServer(server *http.Server) error {
	// 停止の開始を記録
	const shutdownTimeout = 10 * time.Second
	slog.Info("停止します")

	// 期限付きで停止
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	err := server.Shutdown(ctx)

	// 停止済みは成功扱い
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
