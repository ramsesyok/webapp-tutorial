[目次](README.md) ・ [次へ](02-create-vite.md)

## ステップ1: バックエンドを起動してAPIを確かめる

### このステップで学ぶこと

画面から呼び出すHTTP API（Web API）と、その契約を書いたOpenAPI定義を確認する。ブラウザーの開発者ツール（DevTools）で、HTTPのリクエストとレスポンスを見る方法も覚える。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| HTTP API（`GET /api/places` など） | JAX-RS や Spring MVC のコントローラー、gRPC のサービス | 呼び出し側はブラウザーで動くJavaScript。データはJSONの文字列で届き、型情報は付いてこない |
| OpenAPI定義（`openapi.yaml`） | WSDL、gRPC の `.proto` | パス、パラメーター、JSONの形、HTTPステータスを1つのYAMLに書く。ステップ11で、ここから型とAPI呼び出し関数を生成する |
| Swagger UI | SoapUI、Postman | OpenAPI定義から作られる画面で、ブラウザーから直接APIを試せる |

### 手順

1. 講師から配布されたフォルダー（以下、**配布フォルダー**）を開き、次のファイルがあることを確認する。

   ```text
   <配布フォルダー>/
     webapp-tutorial.exe   ← バックエンドの実行ファイル（macOS・Linuxでは webapp-tutorial）
     schema/
       openapi.yaml        ← APIの契約。ステップ11でコード生成の入力に使う
   ```

   このチュートリアルでは、受講者のプロジェクトもこの配布フォルダーの中に作る（ステップ2）。完成すると次の構成になる。

   ```text
   <配布フォルダー>/
     webapp-tutorial.exe
     schema/openapi.yaml
     places.sqlite         ← 初回起動で作られるデータベース
     level0-orval/         ← 受講者のプロジェクト（ステップ2で作る）
     dist/                 ← 完成したSPAを置く場所（ステップ25）
   ```

2. 配布フォルダーでターミナルを開き、バックエンドを起動する。Windows（PowerShell）では次のとおり。

   ```powershell
   .\webapp-tutorial.exe
   ```

   macOS・Linuxでは `./webapp-tutorial` を実行する。次のように表示されれば起動している（日時は実行時のもの）。

   ```text
   2026/11/29 10:22:35 Listening on http://127.0.0.1:8080 (Swagger UI: /swagger/)
   ```

   このターミナルは演習中ずっと開いたままにする。閉じるとバックエンドも止まる。以降のコマンドは**別のターミナル**で実行する。

3. ブラウザー（Chrome または Edge）で `http://127.0.0.1:8080/swagger/` を開く。

### 実行して確認する

1. Swagger UI に「世界の行きたい場所 API」と、次の5つの操作が並んでいることを確認する。

   | メソッド | パス | 内容 |
   |---|---|---|
   | GET | `/places` | 場所の一覧を取得・検索する |
   | POST | `/places` | 場所を登録する |
   | GET | `/places/{placeId}` | 場所を1件取得する |
   | PUT | `/places/{placeId}` | 場所の登録内容を更新する |
   | DELETE | `/places/{placeId}` | 場所を削除する |

   画面上部の **Servers** が `/api` になっている。実際のURLは `/api` を前に付けた `/api/places` になる。

2. `GET /places` を開き、**Try it out** → **Execute** を押す。`q` に「ベルリン」、`category` に `sightseeing` が例として入った状態で呼び出され、**Code** が `200`、本文に「ブランデンブルク門」1件のJSON配列が返る。`q` を空にし、`category` の選択を外して再度 **Execute** を押すと、初期データの3件が返る。

3. 新しいタブで `http://127.0.0.1:8080/api/places` を直接開く。同じJSONがそのまま表示される。

   ```json
   [{"category":"sightseeing","id":1,"latitude":52.5163,"longitude":13.3777,"name":"ブランデンブルク門"},{"category":"nature","id":2,"latitude":52.5075,"longitude":13.3377,"name":"ベルリン動物園"},{"category":"food","id":3,"latitude":25.0879,"longitude":121.5246,"name":"台北の夜市"}]
   ```

4. そのタブで **F12** キーを押して開発者ツールを開き、**Network** タブを選んでからページを再読み込みする。一覧に `places` が出るので選び、**Headers** でステータス `200 OK` を、**Response** でJSON本文を確認する。

5. `http://127.0.0.1:8080/api/places/999` を開く。存在しないIDなので、次の本文が返る。Network タブではステータスが `404 Not Found` になる。

   ```json
   {"code":"PLACE_NOT_FOUND","message":"指定した場所が見つかりません。"}
   ```

### コードの解説

このステップでコードは書かない。代わりに、Swagger UI の下部にある **Schemas** で、これから画面で扱うデータの形を確認しておく。

| スキーマ | 用途 | 主な項目 |
|---|---|---|
| `PlaceSummary` | 一覧（`GET /places`） | `id`、`name`、`category`、`longitude`、`latitude` |
| `Place` | 詳細（`GET /places/{placeId}`）、登録・更新の結果 | `PlaceSummary` の項目と `memo` |
| `PlaceInput` | 登録・更新の入力 | `name`、`category`、`longitude`、`latitude`、`memo`（`id` はない） |
| `Error` | 400・404の本文 | `code`、`message` |

- `id` はサーバーが登録時に発行する。だから `PlaceInput` には `id` がなく、詳細・更新・削除ではURLのパス（`/places/1` の `1`）でIDを指定する。
- 一覧にはメモ（`memo`）が含まれない。メモを表示するには詳細を取得する（ステップ17）。
- 入力の制約（名前は1〜80文字、経度は −180〜180、緯度は −85.051129〜85.051129 など）もこの定義に書かれている。画面側の入力検証（ステップ20）はこの制約に合わせる。

HTTPのステータスコードは、レスポンスの成否を表す3桁の数値である。この教材で出てくるのは、`200`（成功）、`201`（登録成功）、`204`（成功・本文なし）、`400`（入力が不正）、`404`（対象がない）、`502`（中継先のサーバーにつながらない。ステップ9で見る）である。

### よくあるつまずき

- 実行ファイルをダブルクリックすると、Windows の SmartScreen やファイアウォールの確認が出る → 配布元を確認したうえで許可する。ターミナルから起動すると、ログとエラーを読めるので確認しやすい。
- 起動直後に `listen tcp 127.0.0.1:8080: bind: Only one usage of each socket address (protocol/network address/port) is normally permitted.` と出て終了する → すでにバックエンドが起動しているか、他のアプリが8080番ポートを使っている。先に起動したバックエンドのターミナルを探して、そちらを使うか止める。
- `localhost` と `127.0.0.1` のどちらを使えばよいか迷う → バックエンドは `127.0.0.1` で待ち受けている。`localhost` でも開けるが、この教材では一貫して `127.0.0.1` と書く。ステップ8で、開発サーバーも `127.0.0.1` に揃える。
- Swagger UI の **Execute** を押しても何も起きない → 先に **Try it out** を押して入力欄を編集できる状態にする。
