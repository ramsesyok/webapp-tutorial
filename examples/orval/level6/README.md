# レベル6のSPA実装例（Orval）

[レベル5の実装例](../level5/README.md)から、同じ拠点・担当エリア・巡回計画の画面を引き継ぐ。管理者が拠点の担当を変更したり巡回計画を承認・差し戻ししたりすると、別のプロファイルを開いている利用者にも反映される。[レベル6の演習課題と完了条件](../../../docs/level6.md)

## 起動とコード生成

Go 1.24以降、Node.js 22.18以降を使う。リポジトリのルートでレベル6のバックエンドを起動する。

```powershell
go run ./src
```

[Swagger UI](http://127.0.0.1:8080/swagger/)のタイトルに「学習レベル6」と表示される。新規データベースの管理者は `student` で、初期パスワードはサーバーの初回起動時に表示される。レベル5のデータを引き継ぐ場合は、起動時に `-db` でそのSQLiteファイルの複製を指定できる。

別のターミナルで、リポジトリのルートから実行する。

```powershell
cd examples/orval/level6
npm ci
npm run dev -- --port 5173 --strictPort
```

[SPA](http://127.0.0.1:5173/)を開く。Viteは `/api/events` を含む `/api` のリクエストと `/map` をGoへ転送する。ブラウザーからはSPAと同じオリジンへの接続になるため、レベル2のCookieがSSE接続にも送られる。

`npm run generate:api` は[レベル6のOpenAPI定義](../../../schema/level6/openapi.yaml)からTanStack QueryのフックとZodのスキーマを生成する。`npm run dev` と `npm run build` の前にも生成する。`npm run build` で配信用のファイルを作った後は、リポジトリのルートで `go run ./src -dist examples/orval/level6/dist` を実行し、[Goから配信するSPA](http://127.0.0.1:8080/)を開ける。

## レベル5からの差分をコードで追う

1. [App.tsx](src/App.tsx) は、ログイン中だけ通知欄を表示する。[use-live-updates.ts](src/api/use-live-updates.ts) のEffectが `EventSource` を開き、ログアウト時に閉じる。接続エラー時は既存のセッションAPIを確認する。ブラウザーが再接続を打ち切った場合は、SPAが接続を作り直す。
2. `notification` のJSONをOrvalで生成したZodスキーマで読み、生成されたクエリキーから取得し直す一覧・詳細・履歴を選ぶ。接続が開くたびに表示中のGETをやり直し、切断中の変更を画面に反映する。
3. [LiveNotifications.tsx](src/LiveNotifications.tsx) は通知から既存の共有URLへ移動する。編集中は移動を止め、フォームと地図上の下書きを保持する。レベル4の編集開始時の `ETag` は、詳細の再取得があっても下書きに保持される。
4. バックエンドの [assignments.go](../../../src/assignments.go) と [route_plans.go](../../../src/route_plans.go) は、データと履歴の保存が確定してから [events.go](../../../src/events.go) に変更を渡す。配信時にセッションと閲覧権限を確認する。接続はGoプロセス内で管理し、SQLiteにはレベル5のテーブルを使う。
