[目次](README.md) ・ [前へ](24-share-url.md)

## ステップ25: ビルドしてバックエンドから配信する

### このステップで学ぶこと

ここまでは、開発サーバー（`npm run dev`）で画面を開いてきた。最後に、本番用のビルド（`npm run build`）で作った `dist` のファイルを、バックエンドから配信する。開発サーバーもプロキシもない状態で、完成した画面が動くことを確かめ、完成形の実装例と比べる。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| `npm run build` と `dist` | `mvn package` で作るWAR、リリースビルドの成果物 | 中身はHTML・CSS・JavaScriptのファイルだけ。実行にNode.jsは要らず、どのWebサーバーからでも配信できる |
| バックエンドから `dist` を配信する | WARの静的ファイルを、アプリケーションサーバーが配信する | 画面とAPIが同じオリジン（`http://127.0.0.1:8080`）になるので、ステップ8のプロキシがなくても `/api/...` に届く |

### 手順

1. 開発サーバーを Ctrl+C で止める。バックエンドは起動したままにする。

2. プロジェクトのフォルダー（`level0-orval`）でビルドする。`prebuild` のスクリプト（ステップ11）で、ビルドの前にAPIクライアントが生成し直される。

   ```powershell
   npm run build
   ```

   ```text
   > level0-orval@0.1.0 prebuild
   > npm run generate:api


   > level0-orval@0.1.0 generate:api
   > orval

   🍻 orval v8.49.0 - A swagger client generator for typescript
   places - 🎉 世界の行きたい場所 API - Your OpenAPI spec has been converted into ready to use orval!

   > level0-orval@0.1.0 build
   > tsc --noEmit && vite build

   vite v8.3.8 building client environment for production...
   transforming...
   ✓ 1323 modules transformed.
   rendering chunks...
   computing gzip size...
   dist/index.html                     0.43 kB │ gzip:   0.32 kB
   dist/assets/index-Ct_jQ3lP.css      7.26 kB │ gzip:   2.08 kB
   dist/assets/index-DCoElICC.js   1,029.78 kB │ gzip: 313.24 kB

   [plugin builtin:vite-reporter]
   (!) Some chunks are larger than 500 kB after minification. Consider:
   - Using dynamic import() to code-split the application
   - Use build.rolldownOptions.output.codeSplitting to improve chunking: https://rolldown.rs/reference/OutputOptions.codeSplitting
   - Adjust chunk size limit for this warning via build.chunkSizeWarningLimit.
   ✓ built in 545ms
   ```

   ファイル名の英数字と、かかった時間は、実行するたびに変わる。

3. できた `dist` フォルダーを、配布フォルダーの `dist` にコピーする。前にコピーした `dist` があれば、先に消す。

   ```powershell
   if (Test-Path ..\dist) { Remove-Item -Recurse -Force ..\dist }
   Copy-Item -Recurse dist ..\dist
   ```

   配布フォルダーは次の構成になる。

   ```text
   <配布フォルダー>/
     webapp-tutorial.exe
     schema/openapi.yaml
     places.sqlite
     level0-orval/
     dist/
       index.html
       assets/
         index-Ct_jQ3lP.css
         index-DCoElICC.js
   ```

### 実行して確認する

1. ブラウザーで `http://127.0.0.1:8080/?place=1` を開く。開発サーバーで見ていたのと同じ画面が出て、「ブランデンブルク門」が選ばれ、詳細に「ベルリン観光の初日に訪れたい」と表示される。
2. 地図・一覧・検索・登録・編集・削除・URLのコピーを、ひととおり操作する。どれも開発サーバーのときと同じように動く。
3. 開発者ツールの Network タブで、`places` へのリクエストの宛先が `http://127.0.0.1:8080/api/places` になっていることを確認する。画面と同じオリジンなので、CORS のエラーは出ない。

### コードの解説

**開発サーバーとビルドの違い。** 開発サーバーは、ファイルを保存するたびに変換して、すぐに画面へ反映する開発用の仕組みだった（ステップ2・3）。`npm run build` は、`tsc --noEmit` で型を検査してから、すべてのソースを1つのJavaScriptと1つのCSSにまとめ、`dist` に書き出す。`dist` のファイルは、Node.js がなくても、Webサーバーが配信するだけで動く。

**プロキシが要らなくなる理由。** 開発中は、画面が `http://127.0.0.1:5173`、APIが `http://127.0.0.1:8080` と、オリジンが違っていた。そのため、ステップ8で Vite のプロキシを設定し、`/api/...` をバックエンドに中継した。ここでは、画面もAPIも `http://127.0.0.1:8080` から配信されるので、同じオリジンになる。コードはステップ11から `/api/...` という相対的なパスでAPIを呼んでいるので、書き換えずにそのまま動く。

**URLに状態があるので、どのURLから開いてもよい。** `?place=1` のようなURLを直接開いても、バックエンドは `dist/index.html` を返し、画面がURLから選択と検索条件を復元する（ステップ15・16）。

**大きなチャンクの警告。** `(!) Some chunks are larger than 500 kB` は、1つのJavaScriptファイルが500 kBを超えたという警告で、エラーではない。地図（OpenLayers）とMUIを含めているので大きくなる。ビルドは成功しており、`dist` も作られている。

**完成形との比較。** これで、完成形の実装例 `examples/level0/orval/` と同じものができた。ソースの違いは、`orval.config.ts` の `input` だけである。このチュートリアルは `'../schema/openapi.yaml'`、実装例は `'../../../schema/openapi.yaml'` になっている。プロジェクトを置いた場所が違うためで、このチュートリアルは配布フォルダーの中、実装例はリポジトリーの `examples/level0/orval/` に置いている。

- `package-lock.json` は、直接の依存（`package.json` に書いたもの）は同じだが、依存の依存のバージョンは、`npm install` を実行した日によって違うことがある。

> **Hey API版の場合**
>
> **生成設定。** Hey API版で進めた場合も、ソースの違いは `openapi-ts.config.ts` の `input` だけで、`'../schema/openapi.yaml'`（実装例は `'../../../schema/openapi.yaml'`）になる。ビルドとコピーの手順は Orval版と同じで、`npm run build` の前に `openapi-ts` が実行される。

### よくあるつまずき

- `http://127.0.0.1:8080/` を開くと、`SPA not found. Build it and place its files in dist.` とだけ表示される → 配布フォルダーに `dist` がない。手順3のコピーを、`level0-orval` のフォルダーで実行したかを確認する（コピー先の `..\dist` は、ひとつ上の配布フォルダーを指す）。
- コードを直したのに、`:8080` の画面が変わらない → `dist` は、ビルドしてコピーした時点のファイルである。手順2・3をやり直す。開発中は、引き続き `npm run dev` の `http://127.0.0.1:5173/` を使う。
- `npm run build` で `(!) Some chunks are larger than 500 kB` と出る → 警告であり、エラーではない。最後に `✓ built in ...` と出ていれば、ビルドは成功している。
