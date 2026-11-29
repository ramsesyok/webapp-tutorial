[目次](README.md) ・ [前へ](09-fetch.md) ・ [次へ](11-orval.md)

## ステップ10: TanStack Queryでサーバーのデータを扱う

### このステップで学ぶこと

ステップ9では、読み込み中・失敗・成功を自分で state にした。サーバーから取得したデータには、このほかにも「同じデータを2回取らない」「保存した後に取り直す」などの扱いが要る。TanStack Query は、サーバーのデータを、キー（query key）ごとにキャッシュ（cache）として管理するライブラリーである。`useQuery` に取得する関数を渡すと、取得の状態と結果を返す。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| `QueryClient` | キャッシュのマネージャー（Spring の `CacheManager` など） | 画面全体で1つ作り、`QueryClientProvider` で子孫のコンポーネントに配る |
| `queryKey` | キャッシュのキー（`@Cacheable` の key） | 配列で書く。同じキーを使うコンポーネントは、同じ取得結果を共有する |
| `useQuery` | なし | 取得の開始、状態の管理、結果を受け取った後の再描画までを行うフック |

### 手順

1. 開発サーバーを止め、TanStack Query を入れる。

   ```powershell
   npm install -E @tanstack/react-query@5.108.4
   ```

2. `src/main.tsx` を次の内容に置き換える。`QueryClient` を1つ作り、`QueryClientProvider` で `App` を囲む。

   ```tsx
   import { CssBaseline, ThemeProvider, createTheme } from '@mui/material';
   import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
   import { StrictMode } from 'react';
   import { createRoot } from 'react-dom/client';
   import { App } from './App';
   import './styles.css';

   const queryClient = new QueryClient({
     defaultOptions: {
       // 演習では、通信エラーをすぐ表示して明示的に再試行できるようにする。
       queries: { retry: false, refetchOnWindowFocus: false, staleTime: 0 },
     },
   });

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
         <QueryClientProvider client={queryClient}>
           <App />
         </QueryClientProvider>
       </ThemeProvider>
     </StrictMode>,
   );
   ```

3. `src/App.tsx` の import を次のように変える。`Button` と `useQuery` を追加し、使わなくなった `useEffect` を外す。

   ```tsx
   import {
     Alert, Button, Chip, CircularProgress, IconButton, List, ListItemButton, ListItemText, Paper, Stack, Typography,
   } from '@mui/material';
   import { useQuery } from '@tanstack/react-query';
   import { useState } from 'react';
   ```

4. import の下、`App` 関数の前に、一覧を取得する関数と、取得前に使う空の配列を置く。中身はステップ9の `loadPlaces` から state の更新を除いたものである。

   ```tsx
   const emptyPlaces: PlaceSummary[] = [];

   // 一覧を取得する関数。ステップ11でOpenAPIから生成した関数に置き換える。
   async function fetchPlaces(): Promise<PlaceSummary[]> {
     const response = await fetch('/api/places');
     // fetchはHTTPの404や500ではrejectしない。JSONを読む前にステータスを確かめる。
     if (!response.ok) throw new Error(`HTTP ${response.status}`);
     return response.json();
   }
   ```

5. `App` 関数の先頭を次のように変える。`places`・`loading`・`loadError` の3つの state、`useEffect`、`loaded` の行を消し、`useQuery` の2行に置き換える。

   ```tsx
   export function App() {
     const list = useQuery({ queryKey: ['places'], queryFn: fetchPlaces });
     const places = list.data ?? emptyPlaces;
     // 選択中の場所のID。何も選んでいないときは undefined。ステップ15でURLへ移す。
     const [selectedId, setSelectedId] = useState<number>();
     const selectedPlace = places.find((item) => item.id === selectedId);
   ```

6. 「場所を探す」の `Paper` の中で、`loaded` を `list.isSuccess` に、`loading` を `list.isPending` に置き換える。エラー表示は、再試行のボタンを付けた次の形にする。

   ```tsx
               {list.isPending && <div className="list-message"><CircularProgress size={24} aria-label="場所を取得中" /></div>}
               {list.isError && <div className="list-message">
                 <Alert severity="error" action={<Button color="inherit" onClick={() => list.refetch()}>再試行</Button>}>
                   サーバーに接続できませんでした。
                 </Alert>
               </div>}
   ```

   置き換えた後の「場所を探す」の `Paper` は次のとおり。

   ```tsx
             <Paper component="section" variant="outlined" aria-labelledby="list-title">
               <div className="panel-heading side-heading">
                 <Typography id="list-title" variant="h6" component="h2" sx={{ fontWeight: 700 }}>場所を探す</Typography>
                 {list.isSuccess && <Chip label={`${places.length} 件`} size="small" />}
               </div>
               {list.isPending && <div className="list-message"><CircularProgress size={24} aria-label="場所を取得中" /></div>}
               {list.isError && <div className="list-message">
                 <Alert severity="error" action={<Button color="inherit" onClick={() => list.refetch()}>再試行</Button>}>
                   サーバーに接続できませんでした。
                 </Alert>
               </div>}
               {list.isSuccess && places.length === 0 && <Typography className="list-message" color="text.secondary">
                 条件に一致する場所がありません。
               </Typography>}
               {list.isSuccess && places.length > 0 && (
                 <List className="place-list" disablePadding>
                   {places.map((place) => (
                     <ListItemButton key={place.id} selected={place.id === selectedId} onClick={() => setSelectedId(place.id)}>
                       <PlaceOutlined sx={{ mr: 1, color: categoryColors[place.category] }} />
                       <ListItemText primary={place.name} />
                       <Chip label={categoryLabels[place.category]} size="small" variant="outlined" />
                     </ListItemButton>
                   ))}
                 </List>
               )}
               {list.isSuccess && <div className="list-footer">
                 {categories.map((category) => (
                   <span key={category}>{categoryLabels[category]} <strong>{categoryCounts[category]}</strong></span>
                 ))}
               </div>}
             </Paper>
   ```

### 実行して確認する

1. `npm run dev` で起動し、`http://127.0.0.1:5173/` を開く。ステップ9と同じく3件が表示される。
2. Network タブを開いて再読み込みする。`places` へのリクエストは **1回** になる。`StrictMode` でコンポーネントが2回表示されても、同じキー `['places']` の取得が進行中なので、TanStack Query は2回目のリクエストを送らない。
3. バックエンドを止めて再読み込みする。「サーバーに接続できませんでした。」の右に「再試行」ボタンが出る。
4. バックエンドを起動し直してから「再試行」を押す。3件の一覧に切り替わる。
5. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

### コードの解説

**`useQuery` が返すもの。** `useQuery({ queryKey, queryFn })` は、取得を始め、その状態を表すオブジェクトを返す。

- `list.isPending`：まだ結果がない（最初の取得中）。
- `list.isError`：`queryFn` の Promise が reject された。`list.error` に投げられた `Error` が入る。
- `list.isSuccess`：結果がある。`list.data` に `queryFn` の戻り値が入る。
- `list.refetch()`：同じ `queryFn` でもう一度取得する。

取得が終わると、TanStack Query がコンポーネントを再描画させる。ステップ9で `setPlaces`・`setLoading`・`setLoadError` を呼んでいたことを、ライブラリーが代わりに行っている。

**`queryFn` は Promise を返す関数である。** `fetchPlaces` は、成功すれば一覧を返し、失敗すれば `throw` する。TanStack Query は、reject を `isError` に、成功の値を `data` に振り分ける。そのため、`response.ok` でないときに `throw` する書き方はステップ9と同じである。

**キャッシュとキー。** TanStack Query は、`queryKey` ごとに結果を `QueryClient` の中に保存する。別のコンポーネントが同じキーで `useQuery` を呼んでも、取得中なら同じ取得を待ち、取得済みなら保存した結果を使う。ステップ16では検索条件をキーに含め、ステップ21では保存の後にキーを指定して一覧を取り直す。

**`QueryClient` の設定。** `defaultOptions.queries` で、この教材の取得の既定値を決めている。

- `retry: false`：失敗したときに自動で再試行しない。既定では3回まで再試行するので、エラー表示までに時間がかかる。演習では、すぐにエラーを表示して「再試行」ボタンで試せるようにした。
- `refetchOnWindowFocus: false`：ブラウザーのタブに戻ったときに自動で取り直さない。開発者ツールとページを行き来するたびにリクエストが増えると、Network タブが読みにくくなるため。
- `staleTime: 0`：取得した結果を、すぐに「古い」とみなす。古い結果は、同じキーのコンポーネントが新しく表示されたときなどに取り直される。

**`QueryClientProvider`。** ステップ5の `ThemeProvider` と同じく、内側のすべてのコンポーネントに `queryClient` を配る。`useQuery` は、一番近い `QueryClientProvider` の `QueryClient` を使う。

**`emptyPlaces` を関数の外に置く理由。** `list.data ?? emptyPlaces` は、結果がまだないときに空の配列を使う。`list.data ?? []` と書くと、描画のたびに新しい空の配列が作られる。JavaScript の配列は参照で比べるので、中身が同じでも「別の値」になる。ステップ13で、地図が `places` の変化を見てピンを描き直すようにすると、描画のたびに配列が変わって無駄に描き直すことになる。関数の外の定数にして、毎回同じ配列を使う。

**state を減らせた。** ステップ9では `places`・`loading`・`loadError` の3つの state を、矛盾しないように自分で更新していた。`useQuery` の結果から表示を決めるようにしたので、自分で持つ state は `selectedId` だけになった。

### よくあるつまずき

- 画面が真っ白になり、Console に次のエラーが出る → `main.tsx` で `<App />` を `<QueryClientProvider client={queryClient}>` で囲んでいない。

  ```text
  No QueryClient set, use QueryClientProvider to set one
  ```

- 「再試行」を押してもエラーのまま → バックエンドが止まったままになっている。バックエンドを起動してから押す。
- `queryKey: 'places'` と文字列で書いた → `npx tsc --noEmit` が `error TS2769: No overload matches this call.` を出し、その説明に `Type 'string' is not assignable to type 'readonly unknown[]'.` と表示する。`queryKey` は配列で書く。`queryKey: ['places']` とする。
