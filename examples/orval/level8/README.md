# レベル8のSPA実装例（Orval）

レベル7の拠点検索を引き継ぎ、管理者用の「拠点台帳CSV」を追加する。レベル6のSSEで登録ジョブの更新を知り、OrvalのGETで現在の状態を取得する。[演習課題とサンプルCSV](../../../docs/level8.md)

## 起動

```powershell
go run ./src -db places-level8.sqlite
```

リポジトリのルートで起動する。前のレベルのデータを使う場合はデータベースの複製を `-db` に指定する。新規DBの管理者のログインIDは `student` で、初期パスワードは起動ログに表示される。

別のターミナルで実行する。

```powershell
cd examples/orval/level8
npm ci
npm run dev -- --port 5173 --strictPort
```

[SPA](http://127.0.0.1:5173/) と [Swagger UI](http://127.0.0.1:8080/swagger/) を開く。`npm run generate:api` は[レベル8のOpenAPI](../../../schema/level8/openapi.yaml)を読み、開発起動とビルドの前にも実行される。

## 確認する順序

1. 管理者で「拠点台帳CSV」を開き、サンプルCSVを選ぶ。範囲外の緯度が行番号とともに表示され、正しい行だけプレビューされる。
2. 修正したファイルで登録を確定し、ジョブURLを再読み込みする。同じIDで結果を追える。
3. CSVを出力し、拠点一覧の検索でも登録したデータを確認する。

画面からAPIまでの流れは [PlaceImportsPage.tsx](src/PlaceImportsPage.tsx)、SQLiteの受付と一括確定は [place_imports.go](../../../src/place_imports.go) を参照する。
