package memory

import (
	"context"
	"time"

	"github.com/sora804/sns/backend/internal/domain"
)

type SessionRepo struct{ store *Store }

// Create はセッションを保存する。
// 引数: _ (context.Context) 未使用, session (domain.Session) 保存内容
// 戻り値: (error) 常に nil
func (r *SessionRepo) Create(_ context.Context, session domain.Session) error {
	// 排他制御
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	// 保存
	r.store.sessions[session.TokenHash] = session
	return nil
}

// FindUserID は期限内のセッションのユーザー ID を返す。
// 引数: _ (context.Context) 未使用, tokenHash (string) トークンのハッシュ, now (time.Time) 現在時刻
// 戻り値: (int64) ユーザーID, (error) 無ければ ErrNotFound
func (r *SessionRepo) FindUserID(_ context.Context, tokenHash string, now time.Time) (int64, error) {
	// 排他制御
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	// 存在と期限の確認
	session, ok := r.store.sessions[tokenHash]
	if !ok || !session.ExpiresAt.After(now) {
		return 0, domain.ErrNotFound
	}
	return session.UserID, nil
}

// Delete はセッションを削除する。
// 引数: _ (context.Context) 未使用, tokenHash (string) トークンのハッシュ
// 戻り値: (error) 常に nil
func (r *SessionRepo) Delete(_ context.Context, tokenHash string) error {
	// 排他制御
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	// 削除
	delete(r.store.sessions, tokenHash)
	return nil
}
