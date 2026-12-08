package postgres

import (
	"context"
	"fmt"
	"io/fs"
	"slices"

	"github.com/jackc/pgx/v5/pgxpool"
)

// migrator はマイグレーションの適用先と SQL の置き場を持つ。
type migrator struct {
	pool  *pgxpool.Pool
	files fs.FS
}

// Migrate は未適用のマイグレーションをファイル名順に適用する。
// 引数: ctx (context.Context) 中断と期限, pool (*pgxpool.Pool) 接続先, files (fs.FS) *.sql の置き場
// 戻り値: (error) 最初に起きた失敗
func Migrate(ctx context.Context, pool *pgxpool.Pool, files fs.FS) error {
	// 適用履歴テーブルの用意
	runner := migrator{pool: pool, files: files}
	if err := runner.createHistoryTable(ctx); err != nil {
		return err
	}

	// 対象ファイルの一覧
	names, err := runner.listNames()
	if err != nil {
		return err
	}

	// 順番に適用
	for _, name := range names {
		if err := runner.applyIfPending(ctx, name); err != nil {
			return err
		}
	}
	return nil
}

// createHistoryTable は適用履歴テーブルが無ければ作る。
// 引数: ctx (context.Context) 中断と期限
// 戻り値: (error) 作成の失敗
func (m migrator) createHistoryTable(ctx context.Context) error {
	// 未作成の場合だけ作る
	_, err := m.pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY)`)
	return err
}

// listNames は SQL ファイル名を適用順に返す。
// 引数: なし
// 戻り値: ([]string) 名前順の一覧, (error) 読み取りの失敗
func (m migrator) listNames() ([]string, error) {
	// ファイルの検索
	names, err := fs.Glob(m.files, "*.sql")
	if err != nil {
		return nil, err
	}

	// 名前順に並べ替え
	slices.Sort(names)
	return names, nil
}

// applyIfPending は未適用のファイルだけを適用する。
// 引数: ctx (context.Context) 中断と期限, name (string) ファイル名
// 戻り値: (error) 確認か適用の失敗
func (m migrator) applyIfPending(ctx context.Context, name string) error {
	// 適用済みなら何もしない
	applied, err := m.isApplied(ctx, name)
	if err != nil || applied {
		return err
	}

	// 適用
	return m.apply(ctx, name)
}

// isApplied は適用済みか調べる。
// 引数: ctx (context.Context) 中断と期限, name (string) ファイル名
// 戻り値: (bool) 適用済みなら true, (error) 問い合わせの失敗
func (m migrator) isApplied(ctx context.Context, name string) (bool, error) {
	// 履歴の有無を照会
	var applied bool
	err := m.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, name).Scan(&applied)
	return applied, err
}

// apply は SQL の実行と履歴の記録を1つのトランザクションで行う。
// 引数: ctx (context.Context) 中断と期限, name (string) ファイル名
// 戻り値: (error) 読み込み、実行、記録、確定の失敗
func (m migrator) apply(ctx context.Context, name string) error {
	// SQL の読み込み
	statements, err := fs.ReadFile(m.files, name)
	if err != nil {
		return err
	}

	// トランザクション開始（確定前に抜けたら取り消す）
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// SQL の実行
	if _, err := tx.Exec(ctx, string(statements)); err != nil {
		return fmt.Errorf("migration %s: %w", name, err)
	}

	// 履歴の記録と確定
	if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, name); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
