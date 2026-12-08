package handler_test

import (
	"encoding/json"
	"testing"
)

// TestTimelineHandler は一覧のページ送りと異常系を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestTimelineHandler(t *testing.T) {
	// 投稿2件の準備
	alice := &client{t: t, srv: newServer()}
	alice.signup("alice")
	alice.createPost("1件目")
	alice.createPost("2件目")

	// 正常系: 1件ずつ返し、続きのカーソルが付く
	for _, path := range []string{"/api/v1/timeline/home", "/api/v1/users/alice/posts"} {
		rec := alice.do(request{method: "GET", path: path + "?limit=1"})
		alice.mustStatus(rec, 200)
		var page struct {
			Items      []json.RawMessage `json:"items"`
			NextCursor *string           `json:"nextCursor"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		if len(page.Items) != 1 || page.NextCursor == nil {
			t.Errorf("%s: body = %s", path, rec.Body.String())
		}

		// 異常系: 不正なカーソル
		alice.mustStatus(alice.do(request{method: "GET", path: path + "?cursor=abc"}), 400)
	}

	// 異常系: 存在しないユーザー
	alice.mustStatus(alice.do(request{method: "GET", path: "/api/v1/users/nobody/posts"}), 404)
}
