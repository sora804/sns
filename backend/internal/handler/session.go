package handler

import (
	"context"

	"github.com/sora804/sns/backend/internal/domain"
)

// sessionKey は context に session を入れるためのキー。
type sessionKey struct{}

// session はログイン中のユーザーとトークン。
type session struct {
	user  *domain.User
	token string
}

// storeSession はログイン状態を context に入れる。
// 引数: ctx (context.Context) 元の context, current (session) ログイン状態
// 戻り値: (context.Context) 状態を持つ context
func storeSession(ctx context.Context, current session) context.Context {
	return context.WithValue(ctx, sessionKey{}, current)
}

// findSession は context のログイン状態を取り出す。
// 引数: ctx (context.Context) リクエストの context
// 戻り値: (session) ログイン状態, (bool) ログイン中なら true
func findSession(ctx context.Context) (session, bool) {
	// context からの取り出し
	current, ok := ctx.Value(sessionKey{}).(session)
	return current, ok
}

// getViewerID はログイン中のユーザーIDを返す。
// 引数: ctx (context.Context) リクエストの context
// 戻り値: (int64) ユーザーID。未ログインなら 0
func getViewerID(ctx context.Context) int64 {
	// ログイン中ならその ID、未ログインは 0
	if current, ok := findSession(ctx); ok {
		return current.user.ID
	}
	return 0
}
