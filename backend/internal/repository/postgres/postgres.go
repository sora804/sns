// Package postgres は PostgreSQL を使ったリポジトリ実装。SQL はこのパッケージにだけ書く。
package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sora804/sns/backend/internal/domain"
)

// Repos は全リポジトリをまとめたもの。
type Repos struct {
	Users    *UserRepo
	Sessions *SessionRepo
	Posts    *PostRepo
	Follows  *FollowRepo
	Likes    *LikeRepo
}

// New は同じ接続プールを使うリポジトリ一式を作る。
// 引数: pool (*pgxpool.Pool) 接続プール
// 戻り値: (*Repos) リポジトリ一式
func New(pool *pgxpool.Pool) *Repos {
	// 接続プールを共有するリポジトリ一式
	return &Repos{
		Users:    &UserRepo{pool},
		Sessions: &SessionRepo{pool},
		Posts:    &PostRepo{pool},
		Follows:  &FollowRepo{pool},
		Likes:    &LikeRepo{pool},
	}
}

// convertError は pgx のエラーを業務エラーに変換する。
// 引数: err (error) pgx のエラー
// 戻り値: (error) 業務エラー。該当しなければそのまま
func convertError(err error) error {
	// PostgreSQL のエラーコード
	const uniqueViolationCode = "23505"

	// 該当行なし
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}

	// 一意制約違反
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode {
		return domain.ErrConflict
	}
	return err
}
