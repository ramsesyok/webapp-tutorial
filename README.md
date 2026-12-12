# 世界の行きたい場所マップ

ReactとTypeScriptで、地図と連動する業務向けWebアプリを作る教材です。Java、C、C++などでプログラミングの経験があり、ReactやTypeScriptをこれから学ぶ方を対象に、シングルページアプリケーション（SPA）の実装を通じて必要な基礎を学びます。

Reactの公式クイックスタートで基本を学んだあと、ログイン、権限管理、通知、ページングなどを一つのアプリに組み込むには、複数の資料を行き来することがあります。地図の表示、座標の変換、一覧やフォームとの連動にも、それぞれ知識が必要です。この教材では、それらをレベル0〜9の課題に分け、前のレベルで作ったSPAに機能を積み上げる構成にしています。

最初は、行きたい場所をピンで登録し、地図と一覧から探せるアプリを作ります。レベル1からは同じピンを業務上の訪問拠点として扱い、段階的に担当者や担当エリアの管理を加えます。カリキュラム後半では、巡回計画の作成・承認や共同編集に発展させます。

## 学習の進め方

教材サイトからレベル0のチュートリアルと演習課題を開けます。[教材サイト（GitHub Pages）](https://ramsesyok.github.io/webapp-tutorial/)

1. 初めて取り組む方は、[React公式クイックスタート](https://ja.react.dev/learn)の1ページを読んでから、[レベル0のステップバイステップ・チュートリアル](docs/tutorial/level0/README.md)を開きます。空のフォルダーから地図付きの画面を作れます。課題と完了条件の一覧は[レベル0の学習資料](docs/level0.md)にあります。
2. 講師が配布する、課題に対応したGoバックエンドを起動します。OpenAPI定義でAPIの契約を読み、Swagger UIで実際の応答を確かめます。[バックエンドの起動手順](docs/README.md#バックエンドの起動) · [Swagger UI](http://127.0.0.1:8080/swagger/)
3. SPAを実装し、ブラウザーで課題の完了条件を確認します。各実装例のREADMEに、サンプルの起動方法、OpenAPIからのコード生成手順、動作確認の操作があります。

バックエンドはSQLiteにデータを保存し、同梱の背景地図も配信します。API、地図、データベースが手元のPCで動くので、受講者はSPAの実装に集中できます。

## レベル別の教材

レベル0〜9の学習資料、実装例、対応するOpenAPI定義を収録しています。バックエンドの起動手順は各レベル共通です。[教材と起動手順](docs/README.md)

| レベル | 主な課題 | 実装例 | API定義 |
| --- | --- | --- | --- |
| [0](docs/level0.md) | 場所の登録・検索、地図と一覧の選択同期、URL共有 | [起動・確認手順](examples/orval/level0/README.md) | [OpenAPI](schema/openapi.yaml) |
| [1](docs/level1.md) | 地図のピンとフォームの連動、入力検証 | [起動・確認手順](examples/orval/level1/README.md) | [OpenAPI](schema/level1/openapi.yaml) |
| [2](docs/level2.md) | ログイン・ログアウト、Cookieセッション | [起動・確認手順](examples/orval/level2/README.md) | [OpenAPI](schema/level2/openapi.yaml) |
| [3](docs/level3.md) | ユーザー管理、担当拠点に応じた認可、変更履歴 | [起動・確認手順](examples/orval/level3/README.md) | [OpenAPI](schema/level3/openapi.yaml) |
| [4](docs/level4.md) | 担当エリアの多角形描画・編集、同時更新時の競合処理 | [起動・確認手順](examples/orval/level4/README.md) | [OpenAPI](schema/level4/openapi.yaml) |
| [5](tutorial-plan.md#レベル5巡回経路を作り承認を受ける) | 巡回経路の編集、申請・承認・差し戻し | [Orval版の起動・確認手順](examples/orval/level5/README.md) | [OpenAPI](schema/level5/openapi.yaml) |
| [6](docs/level6.md) | 担当変更と承認結果のSSE通知、再接続 | [Orval版の起動・確認手順](examples/orval/level6/README.md) | [OpenAPI](schema/level6/openapi.yaml) |
| [7](docs/level7.md) | 拠点一覧のページング、地図の範囲検索、クラスタ表示 | [Orval版の起動・確認手順](examples/orval/level7/README.md) | [OpenAPI](schema/level7/openapi.yaml) |
| [8](docs/level8.md) | CSVの検証・プレビュー、非同期登録、出力 | [Orval版の起動・確認手順](examples/orval/level8/README.md) | [OpenAPI](schema/level8/openapi.yaml) |
| [9](docs/level9.md) | WebSocketによる編集状態の共有と保存時の競合 | [Orval版の起動・確認手順](examples/orval/level9/README.md) | [OpenAPI](schema/level9/openapi.yaml) |

各課題の完了条件、講師向けのバックエンド改修計画、学習日程の目安を確認できます。[学習計画](tutorial-plan.md)

## 実装例の読み方

- **画面からコードをたどる**　レベル0のOrval版には、起動、Reactの状態管理、地図操作、API呼び出しをソース上で順に読めるVS Code用のツアーがあります。[CodeTourの使い方](examples/orval/level0/README.md#codetourでorval版を読む)
- **APIコード生成を比べる**　レベル0〜4では、Orval版とHey API版で同じOpenAPI定義とバックエンドを使い、同じ画面操作を試せます。生成されたAPIクライアントやZodスキーマの使い方、保存後の再取得、エラーや編集競合の扱いを比較できます。[OrvalとHey APIの技術比較](docs/orval-hey-api-comparison.md)

## リポジトリの構成

```text
.
├── docs/               レベル別の学習資料、起動手順、コード生成の比較
├── examples/           レベル0〜9のSPA実装例と各レベルのREADME
│   ├── orval/          Orval版
│   │   └── level0/ … level9/
│   └── heyapi/         Hey API版
│       └── level0/ … level4/
├── schema/
│   ├── openapi.yaml    レベル0のOpenAPI定義
│   └── level1/ … level9/ 各レベルの openapi.yaml
├── src/                Goバックエンド、APIの生成コード、テスト
├── map/world.pmtiles   バックエンドに同梱する背景地図
├── assets.go           地図とOpenAPI定義を実行ファイルに埋め込む設定
├── .tours/             VS Code用のCodeTour教材
└── tutorial-plan.md    レベル0〜9の学習計画
```
