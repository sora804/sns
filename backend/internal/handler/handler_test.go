package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sora804/sns/backend/internal/handler"
	"github.com/sora804/sns/backend/internal/repository/memory"
	"github.com/sora804/sns/backend/internal/security"
	"github.com/sora804/sns/backend/internal/usecase"
)

// client は Cookie を保持する簡易HTTPクライアント。
type client struct {
	t      *testing.T
	srv    http.Handler
	cookie *http.Cookie
}

type request struct {
	method, path, body string
	withoutCSRF        bool
}

// newServer はメモリ実装のルーターを作る。
// 引数: なし
// 戻り値: (http.Handler) ルーター
func newServer() http.Handler {
	// 軽い設定のハッシュ化とメモリ実装を用意
	s := memory.New()
	hasher := security.NewArgon2Hasher(security.Argon2Params{Memory: 8, Time: 1, Threads: 1, KeyLen: 16, SaltLen: 8})

	// ルーターの組み立て
	h, err := handler.NewRouter(handler.Deps{
		Auth:      usecase.NewAuthUsecase(s.Users, s.Sessions, hasher),
		Posts:     usecase.NewPostUsecase(s.Posts),
		Timelines: usecase.NewTimelineUsecase(s.Posts, s.Users),
		Profiles:  usecase.NewProfileUsecase(s.Users),
		Follows:   usecase.NewFollowUsecase(s.Users, s.Follows),
		Likes:     usecase.NewLikeUsecase(s.Posts, s.Likes),
	})
	if err != nil {
		panic(err)
	}
	return h
}

// do はリクエストを送り、session Cookie を保持する。
// 引数: call (request) 送る内容
// 戻り値: (*httptest.ResponseRecorder) 応答
func (c *client) do(call request) *httptest.ResponseRecorder {
	// リクエストの組み立て
	c.t.Helper()
	req := httptest.NewRequest(call.method, call.path, strings.NewReader(call.body))
	req.Header.Set("Content-Type", "application/json")
	if !call.withoutCSRF {
		req.Header.Set("X-Requested-With", "test")
	}
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}

	// 実行
	rec := httptest.NewRecorder()
	c.srv.ServeHTTP(rec, req)

	// セッション Cookie の引き継ぎと破棄
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == "session" {
			if ck.MaxAge < 0 {
				c.cookie = nil
			} else {
				c.cookie = ck
			}
		}
	}
	return rec
}

// mustStatus はステータスが違えばテストを止める。
// 引数: rec (*httptest.ResponseRecorder) 応答, want (int) 期待値
// 戻り値: なし
func (c *client) mustStatus(rec *httptest.ResponseRecorder, want int) {
	// ステータスが違えば打ち切り
	c.t.Helper()
	if rec.Code != want {
		c.t.Fatalf("status = %d, want %d, body = %s", rec.Code, want, rec.Body.String())
	}
}

// signup は登録してログインする。
// 引数: handle (string) ハンドル
// 戻り値: なし
func (c *client) signup(handle string) {
	// 登録
	c.t.Helper()
	c.mustStatus(c.do(request{method: "POST", path: "/api/v1/auth/register",
		body: `{"handle":"` + handle + `","displayName":"` + handle + `","email":"` + handle + `@example.com","password":"password123"}`}), 201)

	// ログイン
	c.mustStatus(c.do(request{method: "POST", path: "/api/v1/auth/login",
		body: `{"email":"` + handle + `@example.com","password":"password123"}`}), 200)
}

// TestFullFlow は投稿からログアウトまでの流れを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestFullFlow(t *testing.T) {
	// 2人のユーザーを用意
	srv := newServer()
	alice := &client{t: t, srv: srv}
	bob := &client{t: t, srv: srv}
	alice.signup("alice")
	bob.signup("bob")

	// alice が投稿 → bob のホームには、フォローするまで出ない
	rec := alice.do(request{method: "POST", path: "/api/v1/posts", body: `{"body":"はじめての投稿"}`})
	alice.mustStatus(rec, 201)
	var post struct {
		ID           int64  `json:"id"`
		AuthorHandle string `json:"authorHandle"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &post)
	if post.AuthorHandle != "alice" || post.ID == 0 {
		t.Fatalf("post = %+v", post)
	}

	// bob のホームはフォロー後に1件になる
	homeCount := func(c *client) int {
		rec := c.do(request{method: "GET", path: "/api/v1/timeline/home"})
		c.mustStatus(rec, 200)
		var page struct {
			Items []json.RawMessage `json:"items"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &page)
		return len(page.Items)
	}
	if n := homeCount(bob); n != 0 {
		t.Fatalf("フォロー前の bob のホーム = %d件", n)
	}
	bob.mustStatus(bob.do(request{method: "PUT", path: "/api/v1/users/alice/follow"}), 204)
	if n := homeCount(bob); n != 1 {
		t.Fatalf("フォロー後の bob のホーム = %d件", n)
	}

	// いいね
	bob.mustStatus(bob.do(request{method: "PUT", path: "/api/v1/posts/" + itoa(post.ID) + "/like"}), 204)
	rec = bob.do(request{method: "GET", path: "/api/v1/posts/" + itoa(post.ID)})
	if !strings.Contains(rec.Body.String(), `"likeCount":1`) || !strings.Contains(rec.Body.String(), `"likedByMe":true`) {
		t.Errorf("いいねが反映されていない: %s", rec.Body.String())
	}

	// 他人の投稿は削除できない
	bob.mustStatus(bob.do(request{method: "DELETE", path: "/api/v1/posts/" + itoa(post.ID)}), 403)
	alice.mustStatus(alice.do(request{method: "DELETE", path: "/api/v1/posts/" + itoa(post.ID)}), 204)
	alice.mustStatus(alice.do(request{method: "GET", path: "/api/v1/posts/" + itoa(post.ID)}), 404)

	// ログアウト後は認証が必要なAPIが 401 になる
	alice.mustStatus(alice.do(request{method: "POST", path: "/api/v1/auth/logout"}), 204)
	alice.mustStatus(alice.do(request{method: "GET", path: "/api/v1/timeline/home"}), 401)
}

// TestCSRFHeaderRequired はヘッダー無しの拒否を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestCSRFHeaderRequired(t *testing.T) {
	// ヘッダーなしの POST が拒否されることを確認
	c := &client{t: t, srv: newServer()}
	c.mustStatus(c.do(request{method: "POST", path: "/api/v1/auth/register", withoutCSRF: true,
		body: `{"handle":"alice","displayName":"a","email":"a@example.com","password":"password123"}`}), 403)
}

// TestAuthRequired は未ログインの拒否を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestAuthRequired(t *testing.T) {
	// 未ログインでは認証が必要な API が 401 になることを確認
	c := &client{t: t, srv: newServer()}
	c.mustStatus(c.do(request{method: "POST", path: "/api/v1/posts", body: `{"body":"x"}`}), 401)
	c.mustStatus(c.do(request{method: "GET", path: "/api/v1/timeline/home"}), 401)
}

// TestValidationErrorShape は入力エラーの形式を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestValidationErrorShape(t *testing.T) {
	// 不正なハンドルで登録
	c := &client{t: t, srv: newServer()}
	rec := c.do(request{method: "POST", path: "/api/v1/auth/register",
		body: `{"handle":"a","displayName":"a","email":"a@example.com","password":"password123"}`})
	c.mustStatus(rec, 400)
	// 仕様（pattern）に反する入力は ogen が検証して弾く
	if !strings.Contains(rec.Body.String(), `"code":"validation_error"`) {
		t.Errorf("body = %s", rec.Body.String())
	}
	// 仕様の範囲内で業務ルールに反する入力は domain が検証して弾く（field が付く）。
	// 140文字は仕様を満たすので、空白のみの本文で確認する
	alice := &client{t: t, srv: c.srv}
	alice.signup("alice")
	rec = alice.do(request{method: "POST", path: "/api/v1/posts", body: `{"body":"   "}`})
	alice.mustStatus(rec, 400)
	if !strings.Contains(rec.Body.String(), `"code":"validation_error"`) || !strings.Contains(rec.Body.String(), `"field":"body"`) {
		t.Errorf("body = %s", rec.Body.String())
	}
	// 未知のフィールドは拒否
	c.mustStatus(c.do(request{method: "POST", path: "/api/v1/auth/login", body: `{"email":"a@example.com","password":"x","admin":true}`}), 400)
}

// TestLoginFailureIsGeneric はログイン失敗が区別されないことを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestLoginFailureIsGeneric(t *testing.T) {
	// 登録済みユーザーを用意
	srv := newServer()
	c := &client{t: t, srv: srv}
	c.signup("alice")
	other := &client{t: t, srv: srv}

	// パスワード違いも未登録も同じ 401 になることを確認
	c.mustStatus(other.do(request{method: "POST", path: "/api/v1/auth/login", body: `{"email":"alice@example.com","password":"wrong-password"}`}), 401)
	c.mustStatus(other.do(request{method: "POST", path: "/api/v1/auth/login", body: `{"email":"nobody@example.com","password":"password123"}`}), 401)
}

// TestSessionCookieAttributes は Cookie の属性を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestSessionCookieAttributes(t *testing.T) {
	// 登録してログイン
	srv := newServer()
	c := &client{t: t, srv: srv}
	c.mustStatus(c.do(request{method: "POST", path: "/api/v1/auth/register",
		body: `{"handle":"alice","displayName":"a","email":"a@example.com","password":"password123"}`}), 201)
	rec := c.do(request{method: "POST", path: "/api/v1/auth/login", body: `{"email":"a@example.com","password":"password123"}`})

	// Cookie の属性を確認
	ck := rec.Result().Cookies()[0]
	if !ck.HttpOnly || ck.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie = %+v", ck)
	}
}

// itoa は整数を文字列にする。
// 引数: n (int64) 値
// 戻り値: (string) 10進表記
func itoa(n int64) string {
	// JSON 表現を文字列にする
	b, _ := json.Marshal(n)
	return string(b)
}

// createPost は投稿を作り、その ID を返す。
// 引数: body (string) 本文
// 戻り値: (int64) 投稿ID
func (c *client) createPost(body string) int64 {
	// 失敗位置を呼び出し元にする
	c.t.Helper()

	// 作成
	rec := c.do(request{method: "POST", path: "/api/v1/posts", body: `{"body":"` + body + `"}`})
	c.mustStatus(rec, 201)

	// ID の取り出し
	var post struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &post); err != nil {
		c.t.Fatal(err)
	}
	return post.ID
}
