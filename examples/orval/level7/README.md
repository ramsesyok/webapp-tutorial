# レベル7のSPA実装例（Orval）

レベル6から場所・エリア・巡回計画・通知を引き継ぎ、拠点一覧のページングと地図範囲検索を追加する。[演習課題と任意のコード分割課題](../../../docs/level7.md)

## 起動

リポジトリのルートで、新しい演習用データベースを指定して起動する。

```powershell
go run ./src -db places-level7.sqlite -sample-places
```

`-sample-places` は新規作成時に6地域の演習用拠点2,400件を追加する。既存データを引き継ぐ場合は複製したDBを `-db` に指定できる。新規DBの管理者は `student` で、初回パスワードは起動ログに表示される。

```powershell
cd examples/orval/level7
npm ci
npm run dev -- --port 5173 --strictPort
```

[SPA](http://127.0.0.1:5173/)と[Swagger UI](http://127.0.0.1:8080/swagger/)を開く。`npm run generate:api` は[レベル7のOpenAPI](../../../schema/level7/openapi.yaml)を読み、`dev` と `build` の前にも実行される。

## 確認する順序

1. 管理者でログインし「ベルリン」で検索する。2ページ目に進んでも、地図の範囲とピンの件数が変わらないことを確認する。
2. 地図のクラスタを拡大してピンを選ぶ。開発者ツールでページングと `bbox` のリクエストが別々に動くことを確認する。
3. 巡回計画を開き、候補を検索・ページ移動して2件以上追加する。保存して開き直し、候補の表示ページとは独立して保存済みの訪問順が表示されることを確認する。

一覧のページ番号は [PlacesPage.tsx](src/PlacesPage.tsx)、表示範囲の座標変換は [map-bounds.ts](src/map-bounds.ts)、クエリは [use-places.ts](src/api/use-places.ts) にある。
