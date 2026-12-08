package security

import (
	"strings"
	"testing"
)

// TestHashAndVerify はハッシュ化と照合を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestHashAndVerify(t *testing.T) {
	// ハッシュ化
	h := NewArgon2Hasher(Argon2Params{Memory: 8, Time: 1, Threads: 1, KeyLen: 16, SaltLen: 8})
	hash, err := h.Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}

	// 正誤と不正な形式の照合を確認
	if !h.Verify(hash, "correct horse") {
		t.Error("正しいパスワードが拒否された")
	}
	if h.Verify(hash, "wrong") {
		t.Error("誤ったパスワードが許可された")
	}
	if h.Verify("garbage", "x") {
		t.Error("不正な形式が許可された")
	}

	// 同じパスワードでもハッシュが変わることを確認
	other, _ := h.Hash("correct horse")
	if hash == other {
		t.Error("ソルトが毎回同じ")
	}
}

// TestVerifyRejectsMalformedHash は壊れた保存値を拒否することを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestVerifyRejectsMalformedHash(t *testing.T) {
	// 壊れた形式の一覧
	hasher := NewArgon2Hasher(Argon2Params{Memory: 8, Time: 1, Threads: 1, KeyLen: 16, SaltLen: 8})
	malformed := map[string]string{
		"方式名が違う":   "bcrypt$8$1$1$c2FsdA$a2V5",
		"設定が数値でない": "argon2id$x$1$1$c2FsdA$a2V5",
		"ソルトが不正":   "argon2id$8$1$1$!!!$a2V5",
		"鍵が空":      "argon2id$8$1$1$c2FsdA$",
	}

	// すべて照合に失敗することを確認
	for name, hash := range malformed {
		if hasher.Verify(hash, "password") {
			t.Errorf("%s: 照合が成功した", name)
		}
	}
}

// TestNewDefaultParams は本番用の設定でも照合できることを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestNewDefaultParams(t *testing.T) {
	// 既定値でハッシュ化
	hasher := NewArgon2Hasher(NewDefaultParams())
	hash, err := hasher.Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}

	// 設定値の記録と照合を確認
	if !strings.HasPrefix(hash, "argon2id$19456$2$1$") || !hasher.Verify(hash, "correct horse") {
		t.Errorf("hash = %q", hash)
	}
}
