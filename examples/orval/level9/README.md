# レベル9のSPA実装例（Orval）

レベル8のCSV台帳を引き継ぎ、巡回計画の編集中状態をWebSocketで共有する。保存にはOrvalで生成した更新フックと `If-Match` を使う。[演習課題](../../../docs/level9.md)

## 起動

```powershell
go run ./src -db places-level9.sqlite
```

リポジトリのルートで起動する。前のレベルからデータを引き継ぐ場合は、SQLiteファイルの複製を `-db` に指定できる。新規DBの管理者は `student` で、初期パスワードは起動ログに表示される。

```powershell
cd examples/orval/level9
npm ci
npm run dev -- --port 5173 --strictPort
```

[SPA](http://127.0.0.1:5173/)と[Swagger UI](http://127.0.0.1:8080/swagger/)を開く。Viteは `/api` のHTTPとWebSocketをGoへ転送する。`npm run generate:api` は[レベル9のOpenAPI](../../../schema/level9/openapi.yaml)を読み、開発起動とビルドの前にも実行される。

## 確認する順序

1. 管理者が担当者を作り、訪問先を割り当てる。担当者が下書きの計画を保存する。別々のプロファイルで、両者が同じ計画を開く。
2. 両者が編集を開始し、訪問先の「編集中にする」を押す。相手のログインIDが該当する行に表示される。片方がページを閉じると、その人の表示が消える。
3. 同じ版から両者が順に保存する。後の保存が `412` になり、下書きと再編集の操作が残る。

WebSocketの開閉と受信の検証は [use-route-presence.ts](src/api/use-route-presence.ts)、既存のHTTP更新は [use-route-plans.ts](src/api/use-route-plans.ts) で確認できる。
