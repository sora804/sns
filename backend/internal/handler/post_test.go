package handler_test

import "testing"

// TestPostHandler は投稿の作成、取得、削除の正常系と異常系を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestPostHandler(t *testing.T) {
	// 投稿者の準備
	alice := &client{t: t, srv: newServer()}
	alice.signup("alice")

	// 正常系
	path := "/api/v1/posts/" + itoa(alice.createPost("本文"))
	alice.mustStatus(alice.do(request{method: "GET", path: path}), 200)
	alice.mustStatus(alice.do(request{method: "DELETE", path: path}), 204)

	// 異常系: 削除済みの投稿
	alice.mustStatus(alice.do(request{method: "GET", path: path}), 404)
	alice.mustStatus(alice.do(request{method: "DELETE", path: path}), 404)
}
