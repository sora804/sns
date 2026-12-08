---
name: push-develop
description: 変更をコミットして、今のブランチからGitHubのdevelopへpushする。
disable-model-invocation: false
---

# developへのpush

**mainへの直接pushは禁止。** push先は必ず `develop`。

## 手順

1. `git branch --show-current` で今のブランチを確認する。`main` なら中止して報告する。理由: mainにコミットを作らないため。
2. `git status` で対象を確認する。APIキーや `.env` などの秘密情報があれば、中止して報告する。
3. `git add .` をリポジトリの一番上のフォルダで実行する。
4. `git commit -m "どう変更したか"` を実行する。メッセージは実際の変更内容に置き換える。
5. `git push origin HEAD:develop` を実行する。

## 注意

- developへのpush後、CIがすべて成功すると `main` にも自動で反映される（`.github/workflows/ci-cd.yml`）。理由があって反映したくない変更はpushしない。
- pushが拒否された場合は、理由を報告して止まる。
- 強制push（`--force`）はしない。
- 秘密情報はコミットもpushも禁止。
