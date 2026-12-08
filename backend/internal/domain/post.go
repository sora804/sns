package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxPostLen は投稿本文の最大文字数。
const MaxPostLen = 140

type Post struct {
	ID        int64
	UserID    int64
	Body      string
	CreatedAt time.Time
}

// PostView は投稿に表示用の情報（投稿者、いいね数など）を加えたもの。
type PostView struct {
	Post
	AuthorHandle      string
	AuthorDisplayName string
	LikeCount         int
	LikedByMe         bool
}

// NewPost は本文を検証して投稿を作る。
// 引数: userID (int64) 投稿者ID, body (string) 本文
// 戻り値: (*Post) 未保存の投稿, (error) 本文が不正なら *ValidationError
func NewPost(userID int64, body string) (*Post, error) {
	// 本文の検証
	if err := validatePostBody(body); err != nil {
		return nil, err
	}

	// 投稿の組み立て
	return &Post{UserID: userID, Body: body}, nil
}

// validatePostBody は本文が空でなく、上限文字数以内かを確認する。
// 引数: body (string) 本文
// 戻り値: (error) 不正なら *ValidationError
func validatePostBody(body string) error {
	// 空白だけの本文を拒否
	if strings.TrimSpace(body) == "" {
		return buildValidationError("body", "本文を入力してください")
	}

	// 長すぎる本文を拒否
	if utf8.RuneCountInString(body) > MaxPostLen {
		return buildValidationError("body", fmt.Sprintf("%d文字以内で入力してください", MaxPostLen))
	}
	return nil
}
