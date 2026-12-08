package domain

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MinPasswordLen    = 8
	MaxPasswordLen    = 128
	MinHandleLen      = 3
	MaxHandleLen      = 15
	MinDisplayNameLen = 1
	MaxDisplayNameLen = 50
	MaxBioLen         = 160
)

type User struct {
	ID           int64
	Handle       string
	DisplayName  string
	Email        string
	PasswordHash string
	Bio          string
	CreatedAt    time.Time
}

// UserProfile はプロフィール画面用の表示データ。
type UserProfile struct {
	User
	FollowerCount  int
	FollowingCount int
	PostCount      int
	IsFollowing    bool
}

// NewUserInput は User を作るための入力値。PasswordHash はハッシュ済みの値を入れる。
type NewUserInput struct {
	Handle       string
	DisplayName  string
	Email        string
	PasswordHash string
}

// NewUser は入力を検証して User を作る。
// 引数: input (NewUserInput) 登録内容
// 戻り値: (*User) 未保存のユーザー, (error) 入力が不正なら *ValidationError
func NewUser(input NewUserInput) (*User, error) {
	// 入力値の検証
	displayName := strings.TrimSpace(input.DisplayName)
	if err := validateHandle(input.Handle); err != nil {
		return nil, err
	}
	if err := validateDisplayName(displayName); err != nil {
		return nil, err
	}
	if err := validateEmail(input.Email); err != nil {
		return nil, err
	}

	// ユーザーの組み立て（メールは小文字にそろえる）
	return &User{
		Handle:       input.Handle,
		DisplayName:  displayName,
		Email:        strings.ToLower(input.Email),
		PasswordHash: input.PasswordHash,
	}, nil
}

// validateHandle はハンドルの文字種と長さを確認する。
// 引数: handle (string) ユーザーID
// 戻り値: (error) 不正なら *ValidationError
func validateHandle(handle string) error {
	// 許可する形式の組み立て
	pattern := fmt.Sprintf(`^[A-Za-z0-9_]{%d,%d}$`, MinHandleLen, MaxHandleLen)

	// 形式の照合
	if !regexp.MustCompile(pattern).MatchString(handle) {
		return buildValidationError("handle", fmt.Sprintf("%d〜%d文字の英数字とアンダースコアで入力してください", MinHandleLen, MaxHandleLen))
	}
	return nil
}

// validateDisplayName は表示名の長さを確認する。
// 引数: displayName (string) 前後の空白を除いた表示名
// 戻り値: (error) 不正なら *ValidationError
func validateDisplayName(displayName string) error {
	// 文字数の確認
	length := utf8.RuneCountInString(displayName)
	if length < MinDisplayNameLen || length > MaxDisplayNameLen {
		return buildValidationError("displayName", fmt.Sprintf("%d〜%d文字で入力してください", MinDisplayNameLen, MaxDisplayNameLen))
	}
	return nil
}

// validateEmail はメールアドレスだけが書かれているかを確認する。
// 引数: email (string) メールアドレス
// 戻り値: (error) 不正なら *ValidationError
func validateEmail(email string) error {
	// 解析結果が入力と一致するかの確認（"名前 <a@b>" 形式を拒否）
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return buildValidationError("email", "メールアドレスの形式が正しくありません")
	}
	return nil
}

// ValidatePassword はパスワードの長さ（バイト数）を確認する。
// 引数: password (string) 平文パスワード
// 戻り値: (error) 不正なら *ValidationError
func ValidatePassword(password string) error {
	// 長さの確認
	if len(password) < MinPasswordLen || len(password) > MaxPasswordLen {
		return buildValidationError("password", fmt.Sprintf("%d〜%d文字で入力してください", MinPasswordLen, MaxPasswordLen))
	}
	return nil
}
