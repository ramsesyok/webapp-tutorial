[目次](README.md) ・ [前へ](04-first-component.md) ・ [次へ](06-types-and-list.md)

## ステップ5: MUIのコンポーネントで画面を整える

### このステップで学ぶこと

コンポーネントには props（プロパティ）で値を渡す。部品ライブラリーの MUI（Material UI）を使い、props で見た目や振る舞いを指定する。タグの間に書いた要素は `children` という props として渡ることも知る。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| props | コンストラクター引数、メソッド引数 | JSX の属性として渡す。受け取ったコンポーネントは props を書き換えない（読み取り専用） |
| `children` | コンテナーの `add(child)` | 開始タグと終了タグの間に書いた要素が、`children` という名前の props で渡る |
| `ThemeProvider` | Swing の Look and Feel、`UIManager` | 子孫のすべてのコンポーネントに、色や角丸などの設定を配る |

### 手順

1. 開発サーバーを Ctrl+C で止め、MUI と、MUI が使うスタイル用ライブラリー（Emotion）、アイコンを入れる。

   ```powershell
   npm install -E @mui/material@9.6.0 @mui/icons-material@9.6.0 @emotion/react@11.14.0 @emotion/styled@11.14.1
   ```

2. `src/main.tsx` を次の内容に置き換える。テーマ（色・文字・角丸）を作り、`ThemeProvider` で画面全体に適用する。

   ```tsx
   import { CssBaseline, ThemeProvider, createTheme } from '@mui/material';
   import { StrictMode } from 'react';
   import { createRoot } from 'react-dom/client';
   import { App } from './App';
   import './styles.css';

   const theme = createTheme({
     palette: {
       primary: { main: '#176857' },
       text: { primary: '#142924', secondary: '#52665e' },
       background: { default: '#f2f5f1', paper: '#fff' },
     },
     shape: { borderRadius: 10 },
     typography: {
       fontFamily: 'system-ui, "Yu Gothic UI", Meiryo, sans-serif',
       button: { textTransform: 'none', fontWeight: 650 },
     },
     components: {
       MuiButton: { defaultProps: { disableElevation: true } },
       MuiPaper: { defaultProps: { elevation: 0 } },
     },
   });

   createRoot(document.getElementById('root')!).render(
     <StrictMode>
       <ThemeProvider theme={theme}>
         <CssBaseline />
         <App />
       </ThemeProvider>
     </StrictMode>,
   );
   ```

3. `src/App.tsx` を次の内容に置き換える。ステップ4の `<h1>` や `<section>` を、MUI の `Typography` と `Paper` に変える。

   ```tsx
   import ExploreRounded from '@mui/icons-material/ExploreRounded';
   import { Paper, Typography } from '@mui/material';

   export function App() {
     return (
       <>
         <header className="app-header">
           <div className="heading">
             <div className="brand-icon"><ExploreRounded /></div>
             <div>
               <Typography variant="h5" component="h1" sx={{ fontWeight: 750 }}>世界の行きたい場所マップ</Typography>
             </div>
           </div>
         </header>
         <main className="workspace">
           <Paper component="section" variant="outlined" className="map-panel" aria-labelledby="map-title">
             <div className="panel-heading map-heading">
               <div>
                 <Typography id="map-title" variant="h6" component="h2" sx={{ fontWeight: 700 }}>世界地図</Typography>
                 <Typography variant="body2" color="text.secondary">ピンを選ぶと詳細を表示します</Typography>
               </div>
             </div>
           </Paper>

           <div className="side-panel">
             <Paper component="section" variant="outlined" aria-labelledby="list-title">
               <div className="panel-heading side-heading">
                 <Typography id="list-title" variant="h6" component="h2" sx={{ fontWeight: 700 }}>場所を探す</Typography>
               </div>
             </Paper>
             <Paper component="section" variant="outlined" aria-labelledby="detail-title">
               <div className="panel-heading side-heading">
                 <Typography id="detail-title" variant="h6" component="h2" sx={{ fontWeight: 700 }}>場所の詳細</Typography>
               </div>
               <div className="detail-content">
                 <Typography color="text.secondary" variant="body2">地図または一覧から場所を選んでください。</Typography>
               </div>
             </Paper>
           </div>
         </main>
       </>
     );
   }
   ```

### 実行して確認する

1. `npm run dev` で開発サーバーを起動し、`http://localhost:5173/` を開く。ヘッダーの左にコンパスのアイコンが付き、3つの区画が枠線付きの白いカードになる。「世界地図」の下に「ピンを選ぶと詳細を表示します」、「場所の詳細」の下に「地図または一覧から場所を選んでください。」が表示される。
2. 開発者ツールの **Elements** タブで、`Typography variant="h6" component="h2"` が `<h2 class="MuiTypography-root MuiTypography-h6 ...">` になっていることを確認する。
3. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

### コードの解説

**props は JSX の属性として渡す。** `<Typography variant="h6" component="h2" sx={{ fontWeight: 700 }}>` は、`Typography` コンポーネントに3つの props を渡している。Java で言えば `new Typography("h6", "h2", style)` のような呼び出しに近いが、名前付きで、順序は関係ない。

- `variant="h6"` は文字の大きさと太さの種類である。
- `component="h2"` は、実際に作るHTML要素である。見た目は `h6` の大きさで、文書構造としては2番目の見出し（`<h2>`）にする。見た目と意味を分けて指定できる。
- `sx={{ fontWeight: 700 }}` は、その要素だけのスタイルである。外側の `{}` は「JavaScript の式を埋め込む」、内側の `{}` はオブジェクトを表す。
- 文字列は `"..."` で、それ以外の値（数値、オブジェクト、関数）は `{...}` で渡す。

props は、受け取ったコンポーネントの中で書き換えない。値を変えたいときは、渡す側が新しい値を渡し直す（ステップ7）。

**children。** `<Paper ...>` と `</Paper>` の間に書いた要素は、`Paper` に `children` という props として渡る。`Paper` はそれを枠の中に描く。Swing でパネルに部品を `add` するのに近いが、JSX では入れ子の書き方そのものが親子関係になる。

**`Paper component="section"`。** `Paper` は枠付きのカードを描く部品である。`component="section"` で、実際のHTML要素を `<section>` にしている。`aria-labelledby="map-title"` は、この区画の名前が `id="map-title"` の見出しであることを、スクリーンリーダーなどの支援技術に伝える属性である。

**テーマ。** `createTheme` で作ったテーマを `ThemeProvider` に渡すと、その内側のすべての MUI コンポーネントが同じ色や角丸を使う。`primary.main` を変えれば、後で作るボタンの色もまとめて変わる。`CssBaseline` は、ブラウザーごとに違う余白などの初期スタイルを揃える部品である。

**アイコンの import。** `import ExploreRounded from '@mui/icons-material/ExploreRounded';` のように、アイコンごとのパスから読み込む。アイコンのパッケージには数千個のアイコンが入っているので、使う分だけを読み込む。

### よくあるつまずき

- `npm install` の後、開発サーバーを止めずに続けたら画面が真っ白になった、またはエラーが出た → 開発サーバーを Ctrl+C で止め、`npm run dev` で起動し直してからブラウザーを再読み込みする。
- `sx={ fontWeight: 700 }` と書いてエラーになる → オブジェクトを渡すので `sx={{ fontWeight: 700 }}` と波かっこを2重に書く。
- 色が青いままになる → `main.tsx` で `<App />` を `<ThemeProvider theme={theme}>` の内側に置いていない。テーマは内側のコンポーネントにだけ届く。
- `@mui/material` の import でエラーになる → 手順1のコマンドで `@emotion/react` と `@emotion/styled` も入れたか確認する。MUI はこの2つがないと動かない。
