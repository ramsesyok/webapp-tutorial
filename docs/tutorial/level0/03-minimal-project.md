[目次](README.md) ・ [前へ](02-create-vite.md) ・ [次へ](04-first-component.md)

## ステップ3: プロジェクトを最小の構成にし、ビルドを通す

### このステップで学ぶこと

開発サーバーとビルド（build）の違いを知る。Vite の開発サーバーは型をチェックしないので、型の誤りは `tsc --noEmit` で見つける。あわせて、雛形の不要なファイルを消し、依存ライブラリーの版を完成形と同じ値に固定する。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| `tsc --noEmit` | `javac`、コンパイラーの `-fsyntax-only` | 型を検査するだけで、ファイルは出力しない。JavaScriptへの変換は Vite が行う |
| `vite build` | `mvn package`、リリースビルド | 配布用のHTML・JavaScript・CSSを `dist` フォルダーに書き出す |
| 開発サーバー（`npm run dev`） | IDE のホットスワップ | 型が間違っていても画面を表示する。型の情報を捨てて実行するため |
| `npm install -E` | `pom.xml` に範囲ではなく固定の版を書く | `-E`（`--save-exact`）を付けると、`package.json` に `^` なしの版が書かれる |

### 手順

ステップ2の開発サーバーが動いていれば、Ctrl+C で止めておく。以降のコマンドは `level0-orval` フォルダーで実行する。

1. 雛形のうち、この教材で使わないファイルを消す。PowerShell では次のとおり。

   ```powershell
   Remove-Item -Recurse -Force README.md, .oxlintrc.json, public, src/App.css, src/index.css, src/assets, tsconfig.app.json, tsconfig.node.json
   ```

   macOS・Linuxでは `rm -rf README.md .oxlintrc.json public src/App.css src/index.css src/assets tsconfig.app.json tsconfig.node.json` を実行する。

2. 使わないパッケージを外し、使うパッケージを完成形と同じ版で入れ直す。

   ```powershell
   npm uninstall oxlint @types/node
   npm install -E react@19.3.1 react-dom@19.3.1
   npm install -D -E @types/react@19.3.3 @types/react-dom@19.3.0 @vitejs/plugin-react@6.3.0 typescript@6.0.3 vite@8.3.8
   ```

   `-D` は `devDependencies` に入れる指定、`-E` は版を固定する指定である。

3. `package.json` を開き、全体を次のとおりにする。依存の部分は手順2のコマンドで書き換わっているので、`name` から `scripts` までを直す。

   ```json
   {
     "name": "level0-orval",
     "version": "0.1.0",
     "private": true,
     "type": "module",
     "engines": {
       "node": ">=22.18.0"
     },
     "scripts": {
       "dev": "vite",
       "build": "tsc --noEmit && vite build"
     },
     "dependencies": {
       "react": "19.3.1",
       "react-dom": "19.3.1"
     },
     "devDependencies": {
       "@types/react": "19.3.3",
       "@types/react-dom": "19.3.0",
       "@vitejs/plugin-react": "6.3.0",
       "typescript": "6.0.3",
       "vite": "8.3.8"
     }
   }
   ```

4. `tsconfig.json` を次の内容に置き換える。

   ```json
   {
     "compilerOptions": {
       "target": "ES2022",
       "lib": ["ES2022", "DOM", "DOM.Iterable"],
       "module": "ESNext",
       "moduleResolution": "Bundler",
       "jsx": "react-jsx",
       "strict": true,
       "noEmit": true,
       "skipLibCheck": true,
       "types": ["vite/client"]
     },
     "include": ["src"]
   }
   ```

5. `index.html` を次の内容に置き換える。画面の言語を日本語にし、タブのタイトルを付け、消した `favicon.svg` への参照を外している。

   ```html
   <!doctype html>
   <html lang="ja">
     <head>
       <meta charset="UTF-8" />
       <meta name="viewport" content="width=device-width, initial-scale=1.0" />
       <title>世界の行きたい場所マップ</title>
     </head>
     <body>
       <div id="root"></div>
       <script type="module" src="/src/main.tsx"></script>
     </body>
   </html>
   ```

6. `.gitignore` を次の2行だけにする。

   ```text
   /node_modules/
   /dist/
   ```

7. 消したCSSや画像を読み込まないように、`src/main.tsx` と `src/App.tsx` を最小の内容に置き換える。中身はステップ4で詳しく読む。

   `src/main.tsx`:

   ```tsx
   import { StrictMode } from 'react';
   import { createRoot } from 'react-dom/client';
   import { App } from './App';

   createRoot(document.getElementById('root')!).render(
     <StrictMode>
       <App />
     </StrictMode>,
   );
   ```

   `src/App.tsx`:

   ```tsx
   export function App() {
     return <h1>世界の行きたい場所マップ</h1>;
   }
   ```

   `vite.config.ts` は雛形のまま使う（ステップ8で書き換える）。

### 実行して確認する

1. 型検査とビルドを実行する。

   ```powershell
   npx tsc --noEmit
   npm run build
   ```

   `npx` は、`node_modules` に入れたコマンド（ここでは TypeScript のコンパイラー `tsc`）を実行する。`package.json` の `scripts` に書いていないコマンドを、そのまま実行するときに使う。`npx tsc --noEmit` は、誤りがなければ何も表示せずに終わる。`npm run build` は次のように表示し、`dist` フォルダーを作る（ファイル名の英数字はビルドごとに変わる）。

   ```text
   > level0-orval@0.1.0 build
   > tsc --noEmit && vite build

   vite v8.3.8 building client environment for production...
   transforming...
   ✓ 15 modules transformed.
   rendering chunks...
   computing gzip size...
   dist/index.html                  0.35 kB │ gzip:  0.28 kB
   dist/assets/index-gLZ4bKF0.js  219.57 kB │ gzip: 68.67 kB

   ✓ built in 135ms
   ```

2. `npm run dev` で開発サーバーを起動し、`http://localhost:5173/` を開く。白い画面に「世界の行きたい場所マップ」とだけ表示され、ブラウザーのタブにも同じタイトルが出る。

   開発サーバーは、このターミナルを占有する（ステップ2）。開発サーバーを動かしたまま `npx tsc --noEmit` などを実行するため、3つめのターミナルを開き、`level0-orval` フォルダーに移動しておく。以降の演習では、次の3つのターミナルを開いたままにする。

   | ターミナル | 実行しているもの |
   |---|---|
   | 1つめ（配布フォルダー） | バックエンド（ステップ1） |
   | 2つめ（`level0-orval`） | 開発サーバー（`npm run dev`） |
   | 3つめ（`level0-orval`） | `npx tsc --noEmit`、`npm run build`、`npm install` などのコマンド |

   `npm install` で依存を入れたときは、2つめのターミナルで開発サーバーを Ctrl+C で止め、`npm run dev` で起動し直す。

3. 開発サーバーとビルドの違いを確かめる。`src/App.tsx` をわざと次のように書き換えて保存する。文字列を `number` 型の変数に入れているので、型の誤りである。

   ```tsx
   export function App() {
     const year: number = '2026';
     return <h1>世界の行きたい場所マップ {year}</h1>;
   }
   ```

   ブラウザーには「世界の行きたい場所マップ 2026」と表示され、**開発サーバーは誤りを指摘しない**。一方、3つめのターミナルで `npx tsc --noEmit` を実行すると、誤りを報告する。`npm run build` も最初に `tsc --noEmit` を実行するので、同じ誤りで止まり、`dist` は作られない。

   ```text
   src/App.tsx(2,9): error TS2322: Type 'string' is not assignable to type 'number'.
   ```

   確かめたら、`src/App.tsx` を手順7の内容に戻す。

### コードの解説

**なぜ開発サーバーは型をチェックしないのか。** Vite は、ファイルを保存するたびに素早く画面へ反映するため、TypeScript の型注釈を取り除いてJavaScriptにするだけで、型の正しさは調べない。TypeScript の型は実行時には残らない（ステップ6で詳しく扱う）ので、型が間違っていても画面は動いてしまう。Java では型が合わなければクラスファイルができないが、ここでは「動くが型が間違っている」状態がありうる。そのため、このプロジェクトでは `build` スクリプトを `tsc --noEmit && vite build` にして、型検査に通らないとビルドできないようにしている。`&&` は「前のコマンドが成功したら次を実行する」という意味である。エディター（VS Code など）も同じ型検査を裏で実行し、誤りに波線を引く。

**`tsconfig.json`** は、TypeScript コンパイラーの設定である。Java の `javac` オプションに相当する。

- `"strict": true` で、`null` や `undefined` の扱いを含む厳しい検査を有効にする。
- `"noEmit": true` で、JavaScriptを出力しない。出力は Vite の役目である。
- `"jsx": "react-jsx"` で、ステップ4で扱う JSX を React 用に解釈する。
- `"include": ["src"]` で、`src` フォルダーのファイルだけを検査する。
- `"types": ["vite/client"]` で、Vite が提供する型（CSS の import など）を使えるようにする。

雛形は `tsconfig.json` を3つに分けていたが、この教材では1つにまとめた。完成形の `examples/orval/level0/` と同じ構成である。

**`package.json` の変更点。**

- `"version": "0.1.0"` は、レベル0の配布タグ `v0.1.0` に合わせた。
- `"engines"` は、このプロジェクトが前提とする Node.js の版を書く。
- `"type": "module"` は、JavaScript のモジュールの書き方として `import` / `export`（ES Modules）を使う宣言である。
- `lint`（`oxlint`）と `preview` は、レベル0では使わないので外した。

**版を固定する理由。** 雛形は `^19.2.8` のような範囲指定で依存を書く。範囲指定では、`npm install` を実行した日によって入る版が変わる。教材の手順と画面を一致させるため、すべての依存を完成形と同じ版に固定した。ただし、依存の依存（たとえば `@babel/generator`）の版は `package-lock.json` が決めるので、実行した日によって完成形の `package-lock.json` と少し異なることがある。動作には影響しない。

### よくあるつまずき

- `npm run build` が次の2つのエラーで止まる → `src/main.tsx` を手順7の内容に置き換えていない。雛形の `main.tsx` は `import App from './App.tsx'` と書いているが、手順7の `App.tsx` は名前付きで公開し（ステップ4で説明する）、この `tsconfig.json` は拡張子付きの import を許していない。雛形の `main.tsx` は、手順1で消した `index.css` も読み込んでいる。

  ```text
  src/main.tsx(4,8): error TS2613: Module '".../src/App"' has no default export. Did you mean to use 'import { App } from ".../src/App"' instead?
  src/main.tsx(4,17): error TS5097: An import path can only end with a '.tsx' extension when 'allowImportingTsExtensions' is enabled.
  ```

- `Remove-Item` で「パスが見つからない」と出る → すでに消えているファイルがある。残りのファイルが消えていれば問題ない。
- `npm install` の後で `npm run dev` を起動したままだと、画面が古いままになることがある → 依存を入れ替えたら、開発サーバーを Ctrl+C で止めて起動し直す。
