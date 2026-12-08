# frontend

React + TypeScript + Vite の SPA。設計は [documents/アーキテクチャ.md](../documents/アーキテクチャ.md) を参照。

## 実装済み

登録・ログイン・ログアウト、ホームタイムライン（もっと見る）、投稿・削除、いいね、プロフィール、フォロー、投稿詳細。

## 起動

```bash
cd frontend
npm install
npm run dev      # http://localhost:5173 （/api は backend の :8080 へ中継）
```

backend も起動しておくこと（[backend/README.md](../backend/README.md)）。

## OpenAPI からの型生成

`src/api/schema.d.ts` は **`api/openapi.yml` から自動生成**する（手で編集しない。生成物はコミットする）。
API の仕様を変えたら再生成する。

```bash
npm run gen:api
```

API 呼び出しは `src/api/client.ts` の `apiClient`（openapi-fetch）経由で行い、パスやレスポンスの型は生成された型で検査される。

## コマンド

| コマンド | 内容 |
|----------|------|
| `npm run dev` | 開発サーバー |
| `npm run build` | 型チェック + 本番ビルド（`dist/`） |
| `npm run lint` | 型チェック |
| `npm test` | テスト（Vitest） |

## 構成

```
src/
├── api/         client.ts（API クライアント）、*Hooks.ts（TanStack Query、対象ごと）、schema.d.ts（自動生成）
├── domain/      PostDraft（投稿の文字数ルール）
├── components/  画面部品（1ファイル1部品が基本）
├── pages/       画面（1ファイル1画面）
├── test/        テストの共通処理（API の差し替え、描画）
├── App.tsx      ルーティング
└── mountApplication.tsx  Provider の設定と描画
```

- ファイルを対象ごとに分けているのは、1つの変更で読む範囲を小さくするため。
- 文字数ルールを `domain/` に置くのは、画面なしでテストできるようにするため。
- テストは対象の近くに `*.test.ts(x)` として置く。対応する実装を探しやすくするため。

## 注意

- TypeScript は 5.x に固定している。openapi-typescript が TypeScript 7 の API に未対応のため。
