---
name: run-localserver
description: ローカル開発用に、PostgreSQL・バックエンド(Go)・フロントエンド(Vite)を起動する手順。サーバーの起動、ローカルでの動作確認を頼まれたときに使う。
disable-model-invocation: false
---

# ローカルサーバーの起動

結論: DB、バックエンド、フロントエンドの順に起動し、http://localhost:5173 を開く。コマンドはPowerShell用で、リポジトリの一番上のフォルダから始める。詳しくは `documents/localCheck.md`。

```
ブラウザ ──▶ Vite（:5173） ──/api を転送──▶ Go（:8080） ──▶ PostgreSQL
```

## 1. DB（どちらか一方）

A. `.localdb/pgdata` がある場合（ポート5433）。理由: 作成済みのデータをそのまま使えるため。

```powershell
& "C:\Program Files\PostgreSQL\18\bin\pg_ctl.exe" -D .localdb/pgdata -o "-p 5433 -c listen_addresses=127.0.0.1" -l .localdb/pg.log -w start
$env:DATABASE_URL = "postgres://sns@127.0.0.1:5433/sns?sslmode=disable"
```

B. 無い場合はDocker（ポート5432）。Docker Desktopの起動が必要。

```powershell
docker compose up -d db
$env:DATABASE_URL = "postgres://sns:sns@localhost:5432/sns?sslmode=disable"
```

## 2. バックエンド

```powershell
cd backend
$env:COOKIE_SECURE = "false"
go run ./cmd/server
```

- `DATABASE_URL` は「1」で設定した値を使う。
- `COOKIE_SECURE=false` の理由: ローカルは `http` のため。本番では設定しない。
- テーブルは起動時に自動で作られる。

テストユーザーが必要なときだけ、別のターミナルで `DATABASE_URL` を設定して `go run ./cmd/seed` を `backend` で実行する。

## 3. フロントエンド

```powershell
cd frontend
npm install   # 初回と、依存パッケージが変わったときだけ
npm run dev
```

## 4. 停止

- バックエンドとフロントエンド: `Ctrl + C`
- DB: Aは `pg_ctl.exe -D .localdb/pgdata -m fast stop`、Bは `docker compose down`

## Claudeが起動する場合

- サーバーは `run_in_background` で起動する。理由: 自分では終了しないため。
- 環境変数は呼び出しをまたいで残らないので、起動コマンドと同じ呼び出しで設定する。
- http://localhost:8080/healthz と http://localhost:5173 の応答を確認してから報告する。理由: 実行しただけでは成功が分からないため。
- `.localdb/` は削除しない。理由: 利用者のデータが消えるため。
