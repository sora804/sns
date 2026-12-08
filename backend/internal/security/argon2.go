// Package security はパスワードのハッシュ化などを担う。
package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

type Argon2Params struct {
	Memory  uint32 // KiB
	Time    uint32
	Threads uint8
	KeyLen  uint32
	SaltLen uint32
}

// NewDefaultParams は OWASP の推奨に沿った値を返す。
// 引数: なし
// 戻り値: (Argon2Params) 本番用の設定
func NewDefaultParams() Argon2Params {
	// 計算量と長さの既定値
	const (
		memoryKiB   = 19 * 1024
		iterations  = 2
		parallelism = 1
		keyBytes    = 32
		saltBytes   = 16
	)

	// 設定の組み立て
	return Argon2Params{Memory: memoryKiB, Time: iterations, Threads: parallelism, KeyLen: keyBytes, SaltLen: saltBytes}
}

type Argon2Hasher struct{ params Argon2Params }

// NewArgon2Hasher はハッシュ化の担当を作る。
// 引数: params (Argon2Params) 計算の設定
// 戻り値: (*Argon2Hasher) 作った担当
func NewArgon2Hasher(params Argon2Params) *Argon2Hasher { return &Argon2Hasher{params: params} }

// Hash は "argon2id$m$t$p$salt$hash" 形式の文字列を返す。
// 引数: password (string) 平文パスワード
// 戻り値: (string) ハッシュ文字列, (error) ソルト生成の失敗
func (h *Argon2Hasher) Hash(password string) (string, error) {
	// ソルトの生成
	salt := make([]byte, h.params.SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	// 鍵の導出と文字列化
	hashed := hashedPassword{params: h.params, salt: salt, key: deriveKey(password, salt, h.params)}
	return hashed.encode(), nil
}

// Verify はパスワードがハッシュと一致するか調べる。
// 引数: hash (string) Hash が返した文字列, password (string) 平文パスワード
// 戻り値: (bool) 一致すれば true。形式が不正なら false
func (h *Argon2Hasher) Verify(hash, password string) bool {
	// 保存済みハッシュの分解
	stored, ok := parseHashedPassword(hash)
	if !ok {
		return false
	}

	// 同じ条件で計算し直して比較（比較時間から推測されないようにする）
	actual := deriveKey(password, stored.salt, stored.params)
	return subtle.ConstantTimeCompare(actual, stored.key) == 1
}

// deriveKey はパスワードから Argon2id の鍵を計算する。
// 引数: password (string) 平文, salt ([]byte) ソルト, params (Argon2Params) 計算の設定
// 戻り値: ([]byte) 長さ params.KeyLen の鍵
func deriveKey(password string, salt []byte, params Argon2Params) []byte {
	return argon2.IDKey([]byte(password), salt, params.Time, params.Memory, params.Threads, params.KeyLen)
}

// hashedPassword は保存形式の中身。
type hashedPassword struct {
	params Argon2Params
	salt   []byte
	key    []byte
}

// encode は保存用の文字列にする。
// 引数: なし
// 戻り値: (string) "argon2id$m$t$p$salt$hash"
func (p hashedPassword) encode() string {
	// 設定、ソルト、鍵を1つの文字列にまとめる
	encoding := base64.RawStdEncoding
	return fmt.Sprintf("argon2id$%d$%d$%d$%s$%s", p.params.Memory, p.params.Time, p.params.Threads,
		encoding.EncodeToString(p.salt), encoding.EncodeToString(p.key))
}

// parseHashedPassword は保存用の文字列を分解する。
// 引数: hash (string) 保存済みの文字列
// 戻り値: (hashedPassword) 分解結果, (bool) 形式が正しければ true
func parseHashedPassword(hash string) (hashedPassword, bool) {
	// 形式の定義
	const (
		algorithmName = "argon2id"
		partCount     = 6
	)

	// 区切りと方式名の確認
	parts := strings.Split(hash, "$")
	if len(parts) != partCount || parts[0] != algorithmName {
		return hashedPassword{}, false
	}

	// 計算の設定の読み取り
	var params Argon2Params
	if _, err := fmt.Sscanf(strings.Join(parts[1:4], " "), "%d %d %d", &params.Memory, &params.Time, &params.Threads); err != nil {
		return hashedPassword{}, false
	}

	// ソルトと鍵の復号
	salt, saltErr := base64.RawStdEncoding.DecodeString(parts[4])
	key, keyErr := base64.RawStdEncoding.DecodeString(parts[5])
	if saltErr != nil || keyErr != nil || len(key) == 0 {
		return hashedPassword{}, false
	}
	params.KeyLen = uint32(len(key))
	return hashedPassword{params: params, salt: salt, key: key}, true
}
