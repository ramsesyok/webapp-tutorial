[目次](README.md) ・ [前へ](07-state.md) ・ [次へ](09-fetch.md)

## ステップ8: 開発サーバーからバックエンドへ中継する

### このステップで学ぶこと

ブラウザーは、表示中のページと別のオリジン（origin）へのリクエストの応答を、サーバーが許可しない限りページのJavaScriptに渡さない。この仕組みを CORS（Cross-Origin Resource Sharing）と呼ぶ。開発サーバーのプロキシ（proxy）でバックエンドへ中継し、同じオリジンとしてAPIを呼べるようにする。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| オリジンの制限 | なし | Java の `HttpClient` はどのサーバーにも接続できる。ブラウザーは、ページのJavaScriptが別のサイトのデータを勝手に読まないよう、応答を渡すかどうかを判断する |
| Vite のプロキシ | リバースプロキシ（Apache の `ProxyPass`、nginx の `proxy_pass`） | 開発サーバーが、特定のパスのリクエストを別のサーバーへそのまま転送する |

### 手順

1. ステップ1のバックエンドが動いていることを確認する。止めていれば、配布フォルダーで `.\webapp-tutorial.exe` を実行する。
2. 開発サーバーを Ctrl+C で止める。
3. `vite.config.ts` を次の内容に置き換える。

   ```ts
   import react from '@vitejs/plugin-react';
   import { defineConfig } from 'vite';

   const backend = process.env.TUTORIAL_BACKEND_URL ?? 'http://127.0.0.1:8080';

   export default defineConfig({
     plugins: [react()],
     server: {
       host: '127.0.0.1',
       proxy: { '/api': backend, '/map': backend },
     },
   });
   ```

4. `npm run dev` で起動し直す。表示されるアドレスが `http://127.0.0.1:5173/` に変わる。

   ```text
     VITE v8.3.8  ready in 195 ms

     ➜  Local:   http://127.0.0.1:5173/
   ```

   以降のステップでは、画面を `http://127.0.0.1:5173/` で開く。`http://localhost:5173/` でも開けるが、そのときページのオリジンは `http://localhost:5173` になる（オリジンは下の「コードの解説」で説明する）。表記を揃えるため、この教材では `127.0.0.1` を使う。

### 実行して確認する

まだ画面からAPIは呼ばない。開発者ツールの Console でリクエストを送り、プロキシの効果を確かめる。

1. `http://127.0.0.1:5173/` を開き、F12 で開発者ツールを開いて **Console** タブを選ぶ。
2. まず、バックエンドへ直接リクエストを送る。Console に次の1行を入力して Enter を押す。

   ```js
   await fetch('http://127.0.0.1:8080/api/places').then((response) => response.json())
   ```

   次のエラーになる。ページのオリジンは `http://127.0.0.1:5173`、バックエンドは `http://127.0.0.1:8080` で、ポート番号が違うので別のオリジンである。バックエンドの応答には、別のオリジンからの読み取りを許可するヘッダーがないので、ブラウザーは応答をJavaScriptに渡さない。

   ```text
   Access to fetch at 'http://127.0.0.1:8080/api/places' from origin 'http://127.0.0.1:5173' has been blocked by CORS policy: No 'Access-Control-Allow-Origin' header is present on the requested resource.
   ```

   **Network** タブでも、このリクエストは失敗として表示される。ただし、このような単純な GET リクエストは、バックエンドまで届いて応答も返っている。CORS はサーバーへの送信を止める仕組みではなく、届いた応答をページに渡すかどうかをブラウザーが決める仕組みである。

3. 次に、開発サーバーの `/api/places` にリクエストを送る。

   ```js
   await fetch('/api/places').then((response) => response.json())
   ```

   今度は、3件の場所の配列が表示される。`/api/places` は開発サーバー（`127.0.0.1:5173`）へのリクエストなので、ページと同じオリジンである。開発サーバーがそれをバックエンドへ転送し、応答をそのまま返している。

4. バックエンドを止めたときの挙動を確かめる。バックエンドのターミナルで Ctrl+C を押してから、手順3の1行をもう一度実行する。Network タブで `places` のステータスが `502 Bad Gateway` になり、開発サーバーのターミナルに次のログが出る。確かめたら、バックエンドを起動し直す。

   ```text
   [vite] http proxy error: /api/places
   Error: connect ECONNREFUSED 127.0.0.1:8080
   ```

   502の応答は本文が空なので、Console では `response.json()` が `SyntaxError: Failed to execute 'json' on 'Response': Unexpected end of JSON input` になる。画面からAPIを呼ぶとき、この502をどう表示するかはステップ11で扱う。

### コードの解説

**オリジンとは。** オリジンは、URLのスキーム（`http`）、ホスト（`127.0.0.1`）、ポート（`5173`）の組である。どれか1つでも違えば別のオリジンになる。`localhost` と `127.0.0.1` も、同じコンピューターを指すが文字列が違うので別のオリジンとして扱われる。そのため、開発サーバーの `host` をバックエンドと同じ `127.0.0.1` に揃えた。

**なぜブラウザーは応答を渡さないのか。** ブラウザーは、ユーザーがログインしている銀行や社内システムの Cookie を、そのサイトへのリクエストに自動で付ける。もし悪意のあるページのJavaScriptが、別のサイトへのリクエストの応答を自由に読めたら、ユーザーの情報を盗み出せてしまう。そこでブラウザーは、別のオリジンの応答は、そのサーバーが `Access-Control-Allow-Origin` ヘッダーで許可したときだけページに渡す。この制限を同一オリジンポリシー（same-origin policy）と呼び、許可の仕組みを CORS と呼ぶ。

**なぜバックエンドで CORS を許可しないのか。** バックエンドに `Access-Control-Allow-Origin` を返させる方法もある。この教材では、完成したSPAをバックエンドと同じサーバーから配信する（ステップ25）ので、本番ではページとAPIが同じオリジンになり、CORS の設定が要らない。開発中だけ、Vite のプロキシで同じ状況を作る。

**`vite.config.ts` の設定。**

- `server.host: '127.0.0.1'` で、開発サーバーを `127.0.0.1` で待ち受ける。
- `proxy: { '/api': backend, '/map': backend }` で、`/api` と `/map` で始まるパスのリクエストを `backend` へ転送する。`/map` は、ステップ12で地図のデータを読み込むときに使う。それ以外のパス（`/` や `/src/App.tsx`）は、これまでどおり開発サーバーが返す。
- `process.env.TUTORIAL_BACKEND_URL` は環境変数である。`vite.config.ts` は、ブラウザーではなく Node.js で実行されるので、環境変数を読める。普段は設定しなくてよく、そのときは `??` の右側の `http://127.0.0.1:8080` が使われる。バックエンドを別のポートで動かすときだけ設定する。
- `??` は、左辺が `null` か `undefined` のときだけ右辺を使う演算子（null 合体演算子、nullish coalescing）である。

**`fetch`。** `fetch` は、ブラウザーが用意するHTTPリクエストの関数である。Console で `await` を付けて実行すると結果を待って表示するが、コードの中での書き方と、結果を待つ仕組みはステップ9で説明する。

### よくあるつまずき

- Console にコードを貼り付けると、`Don't paste code into the DevTools Console ...` で始まる英語の警告が出て、実行されない → Chrome と Edge は、初めて Console に貼り付けたときに、利用者を守るためにこの警告を出す。警告の案内のとおり、Console に `allow pasting` と入力して Enter を押してから、もう一度貼り付ける。手で入力した場合は、この警告は出ない。
- `/api/places` に送ったのに、CORS エラーになる → `fetch('http://127.0.0.1:8080/api/places')` のように、バックエンドのアドレスを書いている。プロキシを通すには、ホストを書かずに `/api/...` から始める。
- 設定を変えたのに、プロキシが効かない → `vite.config.ts` は開発サーバーの起動時に読み込まれる。開発サーバーを止めて起動し直す。
- 手順2のエラーで、`from origin 'http://localhost:5173'` と表示された → ページを `http://localhost:5173/` で開いている。動作は同じだが、教材の表示と揃えるには `http://127.0.0.1:5173/` で開く。
- Network タブで `502 Bad Gateway` になる → バックエンドが動いていない。開発サーバーのターミナルに `http proxy error` と `ECONNREFUSED` が出ていないか確認し、バックエンドを起動する。
