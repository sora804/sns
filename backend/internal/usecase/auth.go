// Package usecase はアプリケーションの手順（ユースケース）を実装する。
package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/sora804/sns/backend/internal/domain"
)

// SessionTTL はログイン状態の有効期間。
const SessionTTL = 30 * 24 * time.Hour

type AuthUsecase struct {
	users    domain.UserRepository
	sessions domain.SessionRepository
	hasher   domain.PasswordHasher
	now      func() time.Time
}

// RegisterInput はユーザー登録の入力値。
type RegisterInput struct {
	Handle      string
	DisplayName string
	Email       string
	Password    string
}

// NewAuthUsecase は認証の手順を作る。
// 引数: users (domain.UserRepository) ユーザー保存先, sessions (domain.SessionRepository) セッション保存先, hasher (domain.PasswordHasher) ハッシュ化担当
// 戻り値: (*AuthUsecase) 作った手順
func NewAuthUsecase(users domain.UserRepository, sessions domain.SessionRepository, hasher domain.PasswordHasher) *AuthUsecase {
	return &AuthUsecase{users: users, sessions: sessions, hasher: hasher, now: time.Now}
}

// Register はユーザーを登録する。
// 引数: ctx (context.Context) 中断と期限, input (RegisterInput) 登録内容
// 戻り値: (*domain.User) 登録したユーザー, (error) 入力不正、重複、保存の失敗
func (a *AuthUsecase) Register(ctx context.Context, input RegisterInput) (*domain.User, error) {
	// パスワードの検証とハッシュ化
	if err := domain.ValidatePassword(input.Password); err != nil {
		return nil, err
	}
	hash, err := a.hasher.Hash(input.Password)
	if err != nil {
		return nil, err
	}

	// ユーザーの作成
	user, err := domain.NewUser(domain.NewUserInput{
		Handle:       input.Handle,
		DisplayName:  input.DisplayName,
		Email:        input.Email,
		PasswordHash: hash,
	})
	if err != nil {
		return nil, err
	}

	// 保存
	if err := a.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

// Login は認証してセッションを発行する。
// 引数: ctx (context.Context) 中断と期限, email (string) メールアドレス, password (string) 平文パスワード
// 戻り値: (string) Cookie に入れるトークン, (*domain.User) ユーザー, (error) 認証失敗は ErrUnauthorized
func (a *AuthUsecase) Login(ctx context.Context, email, password string) (string, *domain.User, error) {
	// 本人確認
	user, err := a.verifyCredentials(ctx, email, password)
	if err != nil {
		return "", nil, err
	}

	// セッションの発行
	token, err := a.issueSession(ctx, user.ID)
	if err != nil {
		return "", nil, err
	}
	return token, user, nil
}

// verifyCredentials はメールとパスワードが一致するユーザーを探す。
// どちらが違うかを知られないよう、不一致はすべて ErrUnauthorized にする。
// 引数: ctx (context.Context) 中断と期限, email (string) メールアドレス, password (string) 平文パスワード
// 戻り値: (*domain.User) ユーザー, (error) 不一致は ErrUnauthorized
func (a *AuthUsecase) verifyCredentials(ctx context.Context, email, password string) (*domain.User, error) {
	// メールでユーザーを検索
	user, err := a.users.FindByEmail(ctx, strings.ToLower(email))
	if err != nil {
		return nil, convertNotFoundToUnauthorized(err)
	}

	// パスワードの照合
	if !a.hasher.Verify(user.PasswordHash, password) {
		return nil, domain.ErrUnauthorized
	}
	return user, nil
}

// issueSession は新しいトークンを作り、セッションを保存する。
// 引数: ctx (context.Context) 中断と期限, userID (int64) ログインするユーザー
// 戻り値: (string) トークン, (error) 生成か保存の失敗
func (a *AuthUsecase) issueSession(ctx context.Context, userID int64) (string, error) {
	// トークンの生成
	token, err := generateToken()
	if err != nil {
		return "", err
	}

	// ハッシュ値で保存
	session := domain.Session{TokenHash: hashToken(token), UserID: userID, ExpiresAt: a.now().Add(SessionTTL)}
	if err := a.sessions.Create(ctx, session); err != nil {
		return "", err
	}
	return token, nil
}

// Logout はセッションを破棄する。
// 引数: ctx (context.Context) 中断と期限, token (string) Cookie のトークン
// 戻り値: (error) 削除の失敗
func (a *AuthUsecase) Logout(ctx context.Context, token string) error {
	return a.sessions.Delete(ctx, hashToken(token))
}

// Authenticate はトークンからログイン中のユーザーを返す。
// 引数: ctx (context.Context) 中断と期限, token (string) Cookie のトークン
// 戻り値: (*domain.User) ユーザー, (error) 無効なら ErrUnauthorized
func (a *AuthUsecase) Authenticate(ctx context.Context, token string) (*domain.User, error) {
	// 有効なセッションの検索
	userID, err := a.sessions.FindUserID(ctx, hashToken(token), a.now())
	if err != nil {
		return nil, convertNotFoundToUnauthorized(err)
	}

	// ユーザーの取得
	user, err := a.users.FindByID(ctx, userID)
	if err != nil {
		return nil, convertNotFoundToUnauthorized(err)
	}
	return user, nil
}

// convertNotFoundToUnauthorized は「存在しない」を「認証できない」に置き換える。
// 引数: err (error) リポジトリのエラー
// 戻り値: (error) ErrNotFound なら ErrUnauthorized、それ以外はそのまま
func convertNotFoundToUnauthorized(err error) error {
	// 対象の有無を知らせないため未認証に置き換える
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrUnauthorized
	}
	return err
}

// generateToken は推測できないセッショントークンを作る。
// 引数: なし
// 戻り値: (string) URL で使える文字列, (error) 乱数生成の失敗
func generateToken() (string, error) {
	// トークンの長さ
	const tokenBytes = 32

	// 乱数の生成
	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}

	// 文字列化
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// hashToken はトークンのハッシュ値を返す。
// DB にはトークンそのものではなくハッシュを保存する（漏えい時にセッションを乗っ取られないため）。
// 引数: token (string) トークン
// 戻り値: (string) SHA-256 の16進文字列
func hashToken(token string) string {
	// SHA-256 の16進表現にする
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
