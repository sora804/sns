package handler_test

import (
	"strings"
	"testing"
)

// TestLikeHandler はいいねと取り消しの正常系と異常系を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestLikeHandler(t *testing.T) {
	// 投稿の準備
	alice := &client{t: t, srv: newServer()}
	alice.signup("alice")
	path := "/api/v1/posts/" + itoa(alice.createPost("本文"))

	// 正常系: 付けてから取り消す
	alice.mustStatus(alice.do(request{method: "PUT", path: path + "/like"}), 204)
	alice.mustStatus(alice.do(request{method: "DELETE", path: path + "/like"}), 204)
	rec := alice.do(request{method: "GET", path: path})
	if !strings.Contains(rec.Body.String(), `"likeCount":0`) {
		t.Errorf("取り消しが反映されていない: %s", rec.Body.String())
	}

	// 異常系: 存在しない投稿と未ログイン
	alice.mustStatus(alice.do(request{method: "PUT", path: "/api/v1/posts/999/like"}), 404)
	alice.mustStatus(alice.do(request{method: "DELETE", path: "/api/v1/posts/999/like"}), 404)
	guest := &client{t: t, srv: alice.srv}
	guest.mustStatus(guest.do(request{method: "PUT", path: path + "/like"}), 401)
	guest.mustStatus(guest.do(request{method: "DELETE", path: path + "/like"}), 401)
}
