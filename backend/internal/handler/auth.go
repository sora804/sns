package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/ogen-go/ogen/ogenerrors"

	"github.com/sora804/sns/backend/internal/domain"
	"github.com/sora804/sns/backend/internal/gen"
	"github.com/sora804/sns/backend/internal/middleware"
	"github.com/sora804/sns/backend/internal/usecase"
)

// AuthHandler は認証の API を担う。
type AuthHandler struct {
	auth         *usecase.AuthUsecase
	cookieSecure bool
}

// HandleSessionCookie は Cookie からユーザーを解決する。
// 無効なセッションは「未ログイン」として扱う（任意認証のAPIは通し、必須のAPIは 401 になる）。
// 引数: ctx (context.Context) リクエストの context, _ (gen.OperationName) 未使用, cookie (gen.SessionCookie) Cookie の値
// 戻り値: (context.Context) ログイン状態を持つ context, (error) 認証の省略か失敗
func (h *AuthHandler) HandleSessionCookie(ctx context.Context, _ gen.OperationName, cookie gen.SessionCookie) (context.Context, error) {
	// トークンの確認
	user, err := h.auth.Authenticate(ctx, cookie.APIKey)
	if errors.Is(err, domain.ErrUnauthorized) {
		return ctx, ogenerrors.ErrSkipServerSecurity
	}
	if err != nil {
		return ctx, err
	}

	// ログイン状態を保持
	return storeSession(ctx, session{user: user, token: cookie.APIKey}), nil
}

// Register はユーザー登録を受け付ける。
// 引数: ctx (context.Context) リクエストの context, req (*gen.RegisterRequest) 登録内容
// 戻り値: (*gen.User) 登録したユーザー, (error) 入力不正や重複
func (h *AuthHandler) Register(ctx context.Context, req *gen.RegisterRequest) (*gen.User, error) {
	// 登録
	user, err := h.auth.Register(ctx, usecase.RegisterInput{
		Handle:      req.Handle,
		DisplayName: req.DisplayName,
		Email:       req.Email,
		Password:    req.Password,
	})
	if err != nil {
		return nil, err
	}

	// 応答の組み立て
	response := convertUser(user)
	return &response, nil
}

// buildSessionCookie は Set-Cookie ヘッダーの値を作る。
// 引数: token (string) Cookie の値, maxAge (int) 有効秒数。負なら削除
// 戻り値: (string) ヘッダー値
func (h *AuthHandler) buildSessionCookie(token string, maxAge int) string {
	// スクリプトからの読み取りと他サイトからの送信を制限して組み立て
	return (&http.Cookie{
		Name:     middleware.SessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	}).String()
}

// Login はログインして Cookie を発行する。
// 引数: ctx (context.Context) リクエストの context, req (*gen.LoginRequest) メールとパスワード
// 戻り値: (*gen.UserHeaders) ユーザーと Cookie, (error) 認証の失敗
func (h *AuthHandler) Login(ctx context.Context, req *gen.LoginRequest) (*gen.UserHeaders, error) {
	// 認証
	token, user, err := h.auth.Login(ctx, req.Email, req.Password)
	if err != nil {
		return nil, err
	}

	// Cookie を付けて応答
	cookie := h.buildSessionCookie(token, int(usecase.SessionTTL.Seconds()))
	return &gen.UserHeaders{SetCookie: gen.NewOptString(cookie), Response: convertUser(user)}, nil
}

// Logout はセッションを破棄して Cookie を消す。
// 引数: ctx (context.Context) リクエストの context
// 戻り値: (*gen.LogoutNoContent) Cookie を消す応答, (error) 破棄の失敗
func (h *AuthHandler) Logout(ctx context.Context) (*gen.LogoutNoContent, error) {
	// 有効秒数を負にすると Cookie が削除される
	const expireNow = -1

	// セッションの破棄
	if err := h.discardSession(ctx); err != nil {
		return nil, err
	}

	// Cookie の削除を指示
	return &gen.LogoutNoContent{SetCookie: gen.NewOptString(h.buildSessionCookie("", expireNow))}, nil
}

// discardSession はログイン中ならセッションを削除する。
// 引数: ctx (context.Context) リクエストの context
// 戻り値: (error) 削除の失敗
func (h *AuthHandler) discardSession(ctx context.Context) error {
	// 未ログインは何もしない
	current, ok := findSession(ctx)
	if !ok {
		return nil
	}

	// 削除
	return h.auth.Logout(ctx, current.token)
}

// GetMe はログイン中のユーザーを返す。
// 引数: ctx (context.Context) リクエストの context
// 戻り値: (*gen.User) ユーザー, (error) 未ログインは ErrUnauthorized
func (h *AuthHandler) GetMe(ctx context.Context) (*gen.User, error) {
	// ログイン状態の確認
	current, ok := findSession(ctx)
	if !ok {
		return nil, domain.ErrUnauthorized
	}

	// 応答の組み立て
	response := convertUser(current.user)
	return &response, nil
}
