[目次](README.md) ・ [前へ](03-minimal-project.md) ・ [次へ](05-mui-layout.md)

## ステップ4: JSXで画面の骨組みを書く

### このステップで学ぶこと

React の画面は、JSX（JavaScript XML）を返す関数で作る。この関数を関数コンポーネント（function component）と呼ぶ。`index.html` から `main.tsx`、`App.tsx` へと、画面が組み立てられる流れも追う。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| 関数コンポーネント | Swing の `paint()`、描画メソッドを持つクラス | クラスではなく関数。インスタンスを持たず、画面を描くたびに関数全体が呼び直される |
| JSX | テンプレートエンジン（JSP、Thymeleaf）の HTML | HTML に似ているが、コンパイル時に関数呼び出しへ変換される JavaScript の式。`{}` の中に任意の式を書ける |
| `export` / `import` | `public` クラスと `import` 文、ヘッダーの `#include` | ファイル単位で公開する名前を決める。パッケージ名ではなく相対パスで指定する |

### 手順

1. `src/styles.css` を新しく作る。レベル0で使う見た目の定義を、ここで一度に置く。CSS の書き方はこの教材では扱わないので、そのまま貼り付けてよい。後のステップで使うクラス（地図や一覧の装飾など）も含まれている。

   ```css
   :root {
     --border: #d9e4dd;
     --muted: #52665e;
   }

   .app-header {
     background: #12372e;
     color: #fff;
     padding: 20px max(24px, calc((100vw - 1520px) / 2));
   }

   .heading {
     display: flex;
     align-items: center;
     gap: 14px;
   }

   .brand-icon {
     display: grid;
     place-items: center;
     flex-shrink: 0;
     width: 44px;
     height: 44px;
     border-radius: 12px;
     color: #c8efdc;
     background: #285548;
   }

   .workspace {
     display: grid;
     align-items: start;
     grid-template-columns: minmax(0, 1fr) minmax(320px, 390px);
     gap: 20px;
     max-width: 1568px;
     margin: 0 auto;
     padding: 24px;
   }

   .map-panel, .side-panel > section {
     border-color: var(--border) !important;
     overflow: hidden;
   }

   .panel-heading {
     display: flex;
     justify-content: space-between;
     align-items: center;
     padding: 16px 18px;
     gap: 12px;
   }

   .map-heading {
     border-bottom: 1px solid var(--border);
   }

   .map-heading button {
     flex-shrink: 0;
   }

   .map-shell {
     position: relative;
     background: #d5e9e9;
   }

   .map-target {
     height: clamp(400px, calc(100vh - 235px), 740px);
     min-width: 0;
   }

   .map-target .ol-zoom {
     top: 12px;
     left: 12px;
   }

   .is-picking .ol-viewport {
     cursor: crosshair;
   }

   .picking-alert {
     border-radius: 0 !important;
   }

   .map-warning {
     position: absolute;
     top: 12px;
     right: 12px;
     max-width: calc(100% - 65px);
   }

   .map-footer, .list-footer {
     display: flex;
     flex-wrap: wrap;
     align-items: center;
     gap: 14px;
     padding: 12px 18px;
     border-top: 1px solid var(--border);
     font-size: 0.82rem;
     color: var(--muted);
   }

   .map-credit {
     margin-left: auto;
     font-size: 0.72rem;
   }

   .category-dot {
     display: inline-block;
     margin-right: 5px;
     width: 8px;
     height: 8px;
     border-radius: 50%;
   }

   .side-panel {
     display: grid;
     min-width: 0;
     gap: 16px;
   }

   .search-form {
     display: grid;
     gap: 10px;
     padding: 0 18px 16px;
   }

   .search-actions {
     display: flex;
     gap: 8px;
   }

   .place-list {
     border-top: 1px solid var(--border);
     max-height: 285px;
     overflow-y: auto;
   }

   .place-list .MuiListItemText-root {
     margin-right: 8px;
     overflow-wrap: anywhere;
   }

   .place-list .Mui-selected {
     border-left: 3px solid #176857;
     padding-left: 13px;
   }

   .list-message, .detail-content {
     padding: 0 18px 16px;
   }

   .place-memo {
     white-space: pre-wrap;
     overflow-wrap: anywhere;
   }

   @media (max-width: 850px) {
     .workspace {
       grid-template-columns: 1fr;
     }
     .map-target {
       height: max(340px, 52vh);
     }
   }

   @media (max-width: 480px) {
     .app-header {
       padding: 15px 12px;
     }
     .workspace {
       padding: 12px;
     }
     .panel-heading {
       padding: 12px;
     }
   }
   ```

2. `src/main.tsx` に、`styles.css` を読み込む1行を追加する。

   ```tsx
   import { StrictMode } from 'react';
   import { createRoot } from 'react-dom/client';
   import { App } from './App';
   import './styles.css';

   createRoot(document.getElementById('root')!).render(
     <StrictMode>
       <App />
     </StrictMode>,
   );
   ```

3. `src/App.tsx` を次の内容に置き換える。見出しと、地図・検索・詳細の3つの区画を作る。

   ```tsx
   export function App() {
     const title = '世界の行きたい場所マップ';

     return (
       <>
         <header className="app-header">
           <div className="heading">
             <h1>{title}</h1>
           </div>
         </header>
         <main className="workspace">
           <section className="map-panel">
             <h2>世界地図</h2>
           </section>
           <div className="side-panel">
             <section>
               <h2>場所を探す</h2>
             </section>
             <section>
               <h2>場所の詳細</h2>
             </section>
           </div>
         </main>
       </>
     );
   }
   ```

### 実行して確認する

1. 開発サーバーが動いていなければ `npm run dev` で起動し、`http://localhost:5173/` を開く。濃い緑のヘッダーに「世界の行きたい場所マップ」、その下に「世界地図」「場所を探す」「場所の詳細」の見出しが並ぶ。画面の幅が広いと、左に「世界地図」、右に残りの2つが縦に並ぶ。
2. 開発者ツール（F12）の **Elements** タブを開く。`<div id="root">` の中に、`App.tsx` に書いた `<header class="app-header">` や `<main class="workspace">` が入っていることを確認する。JSX の `className` は、実際のHTMLでは `class` 属性になる。
3. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

### コードの解説

**画面が表示されるまでの流れ。**

1. ブラウザーは `index.html` を読み込む。中身は空の `<div id="root"></div>` と、`<script type="module" src="/src/main.tsx">` だけである。
2. `main.tsx` は、`document.getElementById('root')` で空の `div` を探し、`createRoot(...).render(...)` で React に渡す。以降、この `div` の中身は React が管理する。
3. `render` に渡した `<App />` が `App` 関数を呼び、返された JSX が HTML の要素になる。

`document` はブラウザーが用意するオブジェクトで、表示中のページ全体を表す。ページの要素を木構造で表したものを DOM（Document Object Model）と呼ぶ。React は、JSX から作った内容と DOM を比べ、違う部分だけを書き換える。

`getElementById('root')!` の末尾の `!` は、TypeScript に「この値は `null` ではない」と伝える書き方（non-null assertion）である。`getElementById` は要素が見つからないと `null` を返すので、戻り値の型は `HTMLElement | null` になる。`index.html` に `root` があることは分かっているので、`!` で `null` の可能性を外している。

`<StrictMode>` は、開発時だけ働くチェック機能である。ステップ9で、その効果を Network タブで見る。

**JSX の書き方。**

- JSX は HTML に似ているが、JavaScript の式である。TypeScript は JSX を `jsx('h1', ...)` のような関数呼び出しに変換する。
- `{title}` のように `{}` で囲むと、JavaScript の式の値を埋め込める。
- HTML の `class` 属性は、JSX では `className` と書く。`class` は JavaScript の予約語だからである。
- 関数が返せる要素は1つだけである。`<header>` と `<main>` を並べて返すため、全体を `<>` と `</>`（フラグメント、Fragment）で囲んでいる。フラグメントは DOM に要素を作らない。

**関数コンポーネント。** `App` は JSX を返すただの関数である。React が画面を描くたびに呼ばれる。Swing のコンポーネントのようにインスタンスがあってフィールドを持つ、という形ではない。描くたびに関数の先頭から実行されるので、`const title = ...` も毎回作られる。値を覚えておく方法はステップ7で扱う。コンポーネント名は大文字で始める。小文字で始めると、React は `<div>` のような HTML の要素名として扱う。

**名前付きエクスポート。** 雛形は `export default function App()` と `import App from './App.tsx'` を使っていた。この教材は完成形に合わせて `export function App()` と `import { App } from './App'` を使う。名前付きエクスポート（named export）は、import する側でも同じ名前を書くので、どの関数を使っているかを追いやすい。import のパスには拡張子を付けない。Vite が `.tsx` や `.ts` を補う。

### よくあるつまずき

- `className` ではなく `class` と書いた → `npx tsc --noEmit` が次のように指摘する。開発者ツール（F12）の Console タブ（JavaScript のエラーや警告が出る場所。ステップ8で詳しく使う）にも `Invalid DOM property` の警告が出る。

  ```text
  Property 'class' does not exist on type 'DetailedHTMLProps<HTMLAttributes<HTMLElement>, HTMLElement>'. Did you mean 'className'?
  ```

- `<>` と `</>` を書かずに、要素を2つ並べて返した → 次のエラーになる。全体を1つの要素かフラグメントで囲む。

  ```text
  error TS2657: JSX expressions must have one parent element.
  ```

- 見た目が変わらない → `main.tsx` に `import './styles.css';` を追加していない。
- import のパスで、ファイル名の大文字・小文字を間違えた（`./app` など） → `npx tsc --noEmit` が `error TS1149: File name '.../src/app.tsx' differs from already included file name '.../src/App.tsx' only in casing.` と指摘する。Windows はファイル名の大文字・小文字を区別しないが、Linux など区別する環境では、同じコードがファイルを見つけられなくなる。ファイル名と同じ表記で書く。
