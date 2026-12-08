package handler

import (
	"strconv"

	"github.com/sora804/sns/backend/internal/domain"
	"github.com/sora804/sns/backend/internal/gen"
	"github.com/sora804/sns/backend/internal/usecase"
)

// cursorBase はカーソル文字列の基数（10進数）。
const cursorBase = 10

// convertUser はユーザーを生成型にする。
// 引数: user (*domain.User) ユーザー
// 戻り値: (gen.User) 公開してよい項目だけの応答
func convertUser(user *domain.User) gen.User {
	return gen.User{Handle: user.Handle, DisplayName: user.DisplayName, Bio: user.Bio, CreatedAt: user.CreatedAt}
}

// convertProfile はプロフィールを生成型にする。
// 引数: profile (*domain.UserProfile) プロフィール
// 戻り値: (*gen.Profile) 応答
func convertProfile(profile *domain.UserProfile) *gen.Profile {
	// 応答の型へ詰め替え
	return &gen.Profile{
		Handle: profile.Handle, DisplayName: profile.DisplayName, Bio: profile.Bio, CreatedAt: profile.CreatedAt,
		FollowerCount: profile.FollowerCount, FollowingCount: profile.FollowingCount,
		PostCount: profile.PostCount, IsFollowing: profile.IsFollowing,
	}
}

// convertPost は投稿を生成型にする。
// 引数: view (domain.PostView) 投稿
// 戻り値: (gen.Post) 応答
func convertPost(view domain.PostView) gen.Post {
	// 応答の型へ詰め替え
	return gen.Post{ID: view.ID, Body: view.Body, CreatedAt: view.CreatedAt, AuthorHandle: view.AuthorHandle,
		AuthorDisplayName: view.AuthorDisplayName, LikeCount: view.LikeCount, LikedByMe: view.LikedByMe}
}

// convertPage は1ページ分を生成型にする。
// 引数: page (*usecase.Page) 1ページ分
// 戻り値: (*gen.PostPage) 応答
func convertPage(page *usecase.Page) *gen.PostPage {
	// 投稿の変換
	response := &gen.PostPage{Items: make([]gen.Post, 0, len(page.Items))}
	for _, view := range page.Items {
		response.Items = append(response.Items, convertPost(view))
	}

	// 次のカーソルの設定
	response.NextCursor = convertCursor(page.NextCursor)
	return response
}

// convertCursor はカーソルを応答用の文字列にする。
// 引数: cursor (int64) 次の位置。0 は続きなし
// 戻り値: (gen.NilString) 文字列か null
func convertCursor(cursor int64) gen.NilString {
	// 0 は続きなしなので null
	if cursor == 0 {
		return gen.NilString{Null: true}
	}

	// 文字列に変換
	return gen.NewNilString(strconv.FormatInt(cursor, cursorBase))
}

// parseCursor はクエリの cursor を数値にする。
// 引数: cursor (gen.OptString) クエリの値
// 戻り値: (int64) 位置。省略は 0（先頭から）, (error) 数値でないか負なら *ValidationError
func parseCursor(cursor gen.OptString) (int64, error) {
	// 数値変換の設定
	const int64Bits = 64

	// 省略の扱い
	if !cursor.IsSet() || cursor.Value == "" {
		return 0, nil
	}

	// 数値への変換と範囲の確認
	parsed, err := strconv.ParseInt(cursor.Value, cursorBase, int64Bits)
	if err != nil || parsed < 0 {
		return 0, &domain.ValidationError{Field: "cursor", Message: "cursor が正しくありません"}
	}
	return parsed, nil
}
