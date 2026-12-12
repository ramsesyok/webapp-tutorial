# 教材と起動手順

JavaやC++などの開発経験があり、React公式クイックスタートの1ページを読み終えた方を対象とする。レベル1以降は前のレベルで作ったSPAを改修する。

## 学習資料

初めて取り組む場合は、空のフォルダーからアプリを作る [レベル0チュートリアル](tutorial/level0/README.md) から始める。各レベルの課題と完了条件は、下の表から開ける。

| レベル | 課題 | OpenAPI・実装例 |
| --- | --- | --- |
| [0](level0.md) | 場所の登録・検索、地図と一覧の連動、URL共有 | [OpenAPI](../schema/openapi.yaml)・[実装例](../examples/orval/level0/README.md) |
| [1](level1.md) | ピンとフォームの連動、入力検証 | [OpenAPI](../schema/level1/openapi.yaml)・[実装例](../examples/orval/level1/README.md) |
| [2](level2.md) | ログイン、Cookieセッション、ログアウト | [OpenAPI](../schema/level2/openapi.yaml)・[実装例](../examples/orval/level2/README.md) |
| [3](level3.md) | ユーザー管理、担当拠点の認可、変更履歴 | [OpenAPI](../schema/level3/openapi.yaml)・[実装例](../examples/orval/level3/README.md) |
| [4](level4.md) | 担当エリアの描画・検証、編集競合 | [OpenAPI](../schema/level4/openapi.yaml)・[実装例](../examples/orval/level4/README.md) |
| [5](../tutorial-plan.md#レベル5巡回経路を作り承認を受ける) | 訪問順と経路線の連動、計画の申請・承認・差し戻し | [OpenAPI](../schema/level5/openapi.yaml)・[Orval実装例](../examples/orval/level5/README.md) |
| [6](level6.md) | 担当変更と承認結果のSSE通知、再接続 | [OpenAPI](../schema/level6/openapi.yaml)・[Orval実装例](../examples/orval/level6/README.md) |
| [7](level7.md) | 拠点一覧のページング、地図の範囲検索、クラスタ表示 | [OpenAPI](../schema/level7/openapi.yaml)・[Orval実装例](../examples/orval/level7/README.md) |
| [8](level8.md) | CSV台帳の検証・プレビュー、非同期登録と出力 | [OpenAPI](../schema/level8/openapi.yaml)・[Orval実装例](../examples/orval/level8/README.md) |
| [9](level9.md) | WebSocketによる編集状態の共有と保存時の競合 | [OpenAPI](../schema/level9/openapi.yaml)・[Orval実装例](../examples/orval/level9/README.md) |

演習では、講師が配布する各レベルのGoバックエンドとOpenAPI定義を使う。バックエンドは自分のPCで起動する。レベル0〜4ではOrval版とHey API版で同じ操作を試せる。

## バックエンドの起動

1. 講師から配布された実行ファイルを保存したフォルダでターミナルを開きます。Windows（PowerShell）では `.\webapp-tutorial.exe`、macOS・Linuxでは `./webapp-tutorial` を実行します。
2. [Swagger UI](http://127.0.0.1:8080/swagger/) を開き、タイトルとAPI操作が演習するレベルに対応していることを確認します。配布ZIPでは、対応する定義は `schema/openapi.yaml` に入っています。
3. 演習中はバックエンドを起動したままにします。初回起動時に作業フォルダに `places.sqlite` が作られ、登録・編集したデータは再起動後も残ります。

開発時はViteから `/api` と `/map` をバックエンドに転送します。ビルド済みSPAをバックエンドから配信する場合は、実行ファイルの隣の `dist` に `index.html` と関連ファイルを置き、[SPA](http://127.0.0.1:8080/)を開きます。地図も同じバックエンドから配信するので、演習時は外部の地図サービスへの接続を必要としません。
