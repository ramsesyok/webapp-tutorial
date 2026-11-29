[目次](README.md) ・ [前へ](01-backend.md) ・ [次へ](03-minimal-project.md)

## ステップ2: Viteでプロジェクトを作り、開発サーバーで開く

### このステップで学ぶこと

npm（Node Package Manager）でプロジェクトを作り、依存ライブラリーを入れ、Vite の開発サーバー（dev server）で画面を開く。`package.json`、`node_modules`、`package-lock.json` の役割を知る。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| Node.js | JVM、C++ のランタイム | ブラウザーの外でJavaScriptを動かす実行環境。ここではビルドツールと開発サーバーを動かすために使う。作る画面そのものはブラウザーで動く |
| npm と `package.json` | Maven の `pom.xml`、Gradle の `build.gradle`、CMake + vcpkg/Conan | 依存ライブラリーとコマンド（scripts）を1つのJSONに書く |
| `node_modules` | `~/.m2/repository`、vcpkg のインストール先 | 依存をプロジェクトごとのフォルダーに置く。プロジェクトを2つ作れば、同じライブラリーが2か所に入る |
| `package-lock.json` | Gradle の依存ロック、`vcpkg.json` のベースライン | 実際に入れたバージョン（依存の依存まで）を記録し、別のPCでも同じ組み合わせを再現する |
| Vite の開発サーバー | なし（近いのはアプリケーションサーバーのホットデプロイ） | ファイルを保存すると、ブラウザーの画面がすぐ更新される。本番用のビルドとは別物（ステップ3） |

### 手順

1. Node.js 22.18 以降が入っていることを確認する。この教材は Node.js 24.18.0、npm 11.13.0 で確認している。

   ```powershell
   node -v
   npm -v
   ```

   ```text
   v24.18.0
   11.13.0
   ```

2. ターミナルで**配布フォルダー**に移動し、プロジェクトを作る。`level0-orval` がプロジェクトのフォルダー名になる。

   ```powershell
   npm create vite@9.2.1 level0-orval -- --template react-ts --no-interactive
   ```

   ```text
   npm warn exec The following package was not found and will be installed: create-vite@9.2.1

   > npx
   > cva level0-orval --template react-ts --no-interactive

   │
   ◇  Scaffolding project in <配布フォルダー>\level0-orval...
   │
   └  Done. Now run:

     cd level0-orval
     npm install
     npm run dev
   ```

3. 表示されたとおり、プロジェクトのフォルダーに移動して依存ライブラリーを入れる。

   ```powershell
   cd level0-orval
   npm install
   ```

   ```text
   added 28 packages, and audited 29 packages in 10s

   9 packages are looking for funding
     run `npm fund` for details

   found 0 vulnerabilities
   ```

4. 開発サーバーを起動する。

   ```powershell
   npm run dev
   ```

   ```text
   > level0-orval@0.0.0 dev
   > vite


     VITE v8.4.0  ready in 314 ms

     ➜  Local:   http://localhost:5173/
     ➜  Network: use --host to expose
   ```

   開発サーバーも、止めるまでターミナルを占有する。止めるときは、このターミナルで **Ctrl+C** を押す。

### 実行して確認する

1. ブラウザーで `http://localhost:5173/` を開く。Vite と React のロゴ、「Get started」という見出し、「Count is 0」ボタンが表示される。ボタンを押すと数字が増える。
2. エディターで `level0-orval/src/App.tsx` を開き、`<h1>Get started</h1>` の文字を `<h1>Hello Vite</h1>` に書き換えて保存する。ブラウザーを再読み込みしなくても、見出しが「Hello Vite」に変わる。開発サーバーのターミナルには次の行が出る。

   ```text
   [vite] (client) hmr update /src/App.tsx
   ```

3. プロジェクトのフォルダーに次のファイルとフォルダーができていることを確認する。

   ```text
   level0-orval/
     node_modules/        ← npm install で入れたライブラリー
     public/
     src/
       App.css  App.tsx  assets/  index.css  main.tsx
     .gitignore  .oxlintrc.json  README.md  index.html
     package.json  package-lock.json
     tsconfig.json  tsconfig.app.json  tsconfig.node.json
     vite.config.ts
   ```

### コードの解説

**`npm create vite@9.2.1 ...` は何をしているか。** `npm create vite` は、`create-vite` というプロジェクト雛形の作成ツールをダウンロードして実行する。`@9.2.1` でツールの版を固定している。版を書かないと、その日の最新版の雛形になり、この教材と違うファイルや依存ライブラリーの版が入る。`--` より後ろの `--template react-ts --no-interactive` は、npm ではなく `create-vite` に渡す引数である。`react-ts` は「React + TypeScript」の雛形、`--no-interactive` は質問なしで作る指定である。

**`package.json`** を開くと、次の部分がある。

```json
  "scripts": {
    "dev": "vite",
    "build": "tsc -b && vite build",
    "lint": "oxlint",
    "preview": "vite preview"
  },
  "dependencies": {
    "react": "^19.2.8",
    "react-dom": "^19.2.8"
  },
```

- `scripts` は、`npm run <名前>` で実行するコマンドの一覧である。`npm run dev` は `vite` を実行する。Maven のライフサイクルや Gradle のタスクに近いが、中身はただのシェルコマンドである。
- `dependencies` は画面の実行に必要なライブラリー、`devDependencies` は開発とビルドだけに使うツール（TypeScript、Vite など）である。Maven の `provided` スコープや、ビルド時だけ使うプラグインに近い。
- `^19.2.8` は「19.x.x のうち 19.2.8 以上」という範囲指定である。実際に入った版は `package-lock.json` に記録される。ステップ3で、範囲ではなく完成形と同じ版に固定する。

**`node_modules`** は `npm install` が作る。中身は `package.json` と `package-lock.json` から何度でも作り直せるので、Gitには入れない（`.gitignore` に書かれている）。

**開発サーバー** は、ブラウザーから要求されたファイルを、その場で変換して返す。TypeScript や JSX（ステップ4）はブラウザーがそのままでは読めないので、Vite がJavaScriptに変換している。ファイルを保存すると、変更したモジュールだけをブラウザーに送り直す。これを HMR（Hot Module Replacement）と呼ぶ。手順2で再読み込みせずに見出しが変わったのはこのためである。

### よくあるつまずき

- `npm create` を配布フォルダーの外で実行した → ステップ11で `../schema/openapi.yaml` を読めなくなる。いったん作った `level0-orval` フォルダーを配布フォルダーの中に移動すればよい。
- `npm run dev` で `'vite' is not recognized as an internal or external command` と出る（日本語の環境では同じ意味の日本語で出ることがある） → `npm install` を実行していない。プロジェクトのフォルダーで `npm install` を実行する。
- `npm run dev` で `npm error enoent Could not read package.json` と出る → `package.json` のないフォルダー（配布フォルダーなど）で実行している。`cd level0-orval` でプロジェクトのフォルダーに移動してから実行する。
- PowerShell で `npm` を実行すると「このシステムではスクリプトの実行が無効になっている」というエラーが出る → PowerShell の実行ポリシーで `npm.ps1` が止められている。`npm.cmd create vite@9.2.1 ...` のように `npm.cmd` と書くか、コマンドプロンプトで実行する。
- Node.js が古い → `node -v` が 22.18 より古い場合は、Node.js を入れ直す。古い版では雛形のツールが動かないことがある。
- `http://localhost:5173/` が開けない → 開発サーバーのターミナルを閉じたか、Ctrl+C で止めている。もう一度 `npm run dev` を実行する。5173番が使用中のときは、Vite が `Port 5173 is in use, trying another one...` と表示して別の番号（5174など）で起動するので、ターミナルに表示されたURLを開く。
