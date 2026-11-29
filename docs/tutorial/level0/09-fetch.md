[目次](README.md) ・ [前へ](08-proxy.md) ・ [次へ](10-tanstack-query.md)

## ステップ9: 画面を表示したらAPIから一覧を取得する

### このステップで学ぶこと

仮データをやめ、`fetch` でAPIから一覧を取得する。HTTPの応答は時間がかかるので、JavaScript は結果を待つ間も画面の処理を止めない。この非同期処理（asynchronous processing）を Promise と `async` / `await` で書く。取得は、画面の描画とは別の「外部との同期」なので、`useEffect` の中で行う。

このステップは、非同期処理と `useEffect` の2つを扱う。どちらも、画面からAPIを呼ぶために欠かせない組み合わせなので、1つのステップにまとめた。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| Promise | `CompletableFuture`、`std::future` | 結果が後で届く値。JavaScript はシングルスレッドで、別スレッドで計算するわけではない。HTTPの応答が届いたら、イベントループ（event loop）が続きの処理を呼ぶ |
| `await` | `future.get()` | `get()` はスレッドをブロックするが、`await` はブロックしない。関数の続きを後回しにして、その間ブラウザーは画面の描画やクリックの処理を続ける |
| `async function` | `CompletableFuture` を返すメソッド | 戻り値が自動的に Promise になる。`await` は `async` 関数の中でだけ書ける |
| `useEffect` | 初期化メソッド、`addNotify()`、リスナー登録 | 描画が画面に反映された後に呼ばれる。第2引数の依存配列（dependency array）で、いつ呼び直すかを決める |
| `fetch` の `response.ok` | `HttpResponse.statusCode()` の確認 | `fetch` は404や500でも例外にならない。ステータスは自分で確かめる |

### 手順

1. `src/App.tsx` の import を次のように変える。読み込み中の表示（`CircularProgress`）、エラー表示（`Alert`）、`useEffect` を追加する。import の行が長くなったので、`@mui/material` の import を折り返した。

   ```tsx
   import {
     Alert, Chip, CircularProgress, IconButton, List, ListItemButton, ListItemText, Paper, Stack, Typography,
   } from '@mui/material';
   import { useEffect, useState } from 'react';
   ```

2. `samplePlaces` の定義（コメントを含めて6行）を消す。`App` 関数の先頭を次のように変える。一覧、読み込み中かどうか、エラーメッセージの3つを state にし、`useEffect` の中でAPIを呼ぶ。

   ```tsx
   export function App() {
     const [places, setPlaces] = useState<PlaceSummary[]>([]);
     const [loading, setLoading] = useState(true);
     const [loadError, setLoadError] = useState('');
     // 選択中の場所のID。何も選んでいないときは undefined。ステップ15でURLへ移す。
     const [selectedId, setSelectedId] = useState<number>();
     const selectedPlace = places.find((item) => item.id === selectedId);

     // 画面を表示した後に一度だけ一覧を取得する。ステップ10でTanStack Queryに置き換える。
     useEffect(() => {
       async function loadPlaces() {
         try {
           const response = await fetch('/api/places');
           // fetchはHTTPの404や500ではrejectしない。JSONを読む前にステータスを確かめる。
           if (!response.ok) throw new Error(`HTTP ${response.status}`);
           const data: PlaceSummary[] = await response.json();
           setPlaces(data);
         } catch {
           setLoadError('サーバーに接続できませんでした。');
         } finally {
           setLoading(false);
         }
       }
       loadPlaces();
     }, []);

     // 取得が終わり、エラーもない状態。一覧・件数・空表示はこのときだけ出す。
     const loaded = !loading && !loadError;
   ```

   `const categoryCounts = ...` から後ろはそのまま残す。

3. 「場所を探す」の `Paper` の中を、次のように変える。読み込み中、エラー、0件、一覧の4つの状態で表示を分ける。

   ```tsx
             <Paper component="section" variant="outlined" aria-labelledby="list-title">
               <div className="panel-heading side-heading">
                 <Typography id="list-title" variant="h6" component="h2" sx={{ fontWeight: 700 }}>場所を探す</Typography>
                 {loaded && <Chip label={`${places.length} 件`} size="small" />}
               </div>
               {loading && <div className="list-message"><CircularProgress size={24} aria-label="場所を取得中" /></div>}
               {loadError && <div className="list-message"><Alert severity="error">{loadError}</Alert></div>}
               {loaded && places.length === 0 && <Typography className="list-message" color="text.secondary">
                 条件に一致する場所がありません。
               </Typography>}
               {loaded && places.length > 0 && (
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
               {loaded && <div className="list-footer">
                 {categories.map((category) => (
                   <span key={category}>{categoryLabels[category]} <strong>{categoryCounts[category]}</strong></span>
                 ))}
               </div>}
             </Paper>
   ```

### 実行して確認する

1. バックエンドと開発サーバーが動いている状態で `http://127.0.0.1:5173/` を開く。一瞬だけ読み込み中の丸いアイコンが出て、その後「ブランデンブルク門」「ベルリン動物園」「台北の夜市」の3件が表示される。見た目はステップ7と同じだが、データはバックエンドから来ている。
2. 開発者ツールの **Network** タブを開き、再読み込みする。`places` へのリクエストが **2回** 記録される。これは開発時だけの挙動で、理由は「コードの解説」で説明する。
3. バックエンドを Ctrl+C で止めて、ブラウザーを再読み込みする。「場所を探す」に赤い枠で「サーバーに接続できませんでした。」と表示される。確かめたら、バックエンドを起動し直す。
4. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

### コードの解説

**なぜ非同期なのか。** ブラウザーで動く JavaScript は、画面の描画やクリックの処理と同じ1本のスレッドで動く。HTTPの応答を待つ間にスレッドを止めると、その間は画面が固まる。そこで `fetch` は、すぐに Promise を返す。Promise は「いずれ値が届く（または失敗する）」ことを表すオブジェクトである。応答が届くと、イベントループが続きの処理を呼び出す。

**`async` / `await`。** `await fetch(...)` は、Promise の結果が届くまで関数の続きを後回しにし、届いたら値を取り出して続きを実行する。Java の `future.get()` と違い、スレッドは止まらない。待っている間も、React は画面を描き、ユーザーのクリックを処理できる。`await` を書けるのは `async` を付けた関数の中だけで、`async` 関数の戻り値は Promise になる。Promise が失敗する（reject される）と、`await` の位置で例外が投げられるので、`try` / `catch` で受けられる。

**`fetch` の2段階の `await`。** 1つめの `await fetch(...)` は、ステータスとヘッダーが届いた時点で `Response` を返す。本文は別に届くので、`await response.json()` でもう一度待ち、JSONを解析したオブジェクトを受け取る。

**`fetch` は404や500で例外にならない。** `fetch` が reject するのは、サーバーにつながらないなど通信そのものが失敗したときだけである。HTTPの応答が返れば、404でも500でも成功として `Response` が届く。そのため `response.ok`（ステータスが200番台なら `true`。200番台は 2xx と書くこともある）を確かめ、それ以外なら自分で `throw` している。Vite のプロキシは、バックエンドが止まっていると502を返す（ステップ8）ので、手順3の確認でもこの `throw` を通って `catch` に入る。

**`catch` の変数を省略する。** `catch { ... }` のように、`catch` の後ろの `(error)` を省略すると、例外の値を受け取らない。ここでは、失敗の理由によらず同じメッセージを表示するので、値を使わない。

**ステップ8の `.then`。** ステップ8の Console では、`fetch(...).then((response) => response.json())` と書いた。`.then(関数)` は、Promise の結果が届いたら、渡した関数を呼ぶ書き方である。`await` と同じことを別の形で書いている。この教材のコードでは `await` を使う。

**`const data: PlaceSummary[] = await response.json();`** の型注釈は、TypeScript に「この形だと信じる」と伝えているだけで、中身を検査してはいない（ステップ6の「型は実行時に消える」）。APIの形と型を一致させる方法はステップ11で扱う。

**`useEffect` は描画の後に呼ばれる。** コンポーネントの関数は画面に何を描くかを返すためのもので、その中で直接 `fetch` を呼ぶと、描くたびにリクエストが飛ぶ。`useEffect(関数, 依存配列)` に渡した関数は、React が描画を画面に反映した後で呼ぶ。この関数を effect（エフェクト）と呼ぶ。依存配列は「この値が変わったら呼び直す」という指定で、空の配列 `[]` は「最初に表示したときに一度だけ」を意味する。依存配列に値を入れる例は、ステップ13で扱う。

**なぜ `useEffect` に直接 `async` を付けないのか。** `useEffect` に渡す関数は、何も返さないか、後片付けの関数を返す決まりになっている（後片付けはステップ12で扱う）。`async` を付けると Promise を返してしまうので、内側に `async function loadPlaces()` を作り、それを呼んでいる。

**3つの state で状態を表す。** 取得には「読み込み中」「失敗」「成功」の段階がある。`loading` と `loadError` で段階を表し、`loaded`（読み込みが終わり、エラーもない）のときだけ一覧と件数を出す。0件のときの「条件に一致する場所がありません。」は、ステップ16で検索を作ると表示される。

**`finally`。** `try` が成功しても失敗しても実行する部分で、Java の `finally` と同じである。どちらの場合も読み込みは終わったので、`setLoading(false)` をここに書いた。

**開発時は2回呼ばれる。** `main.tsx` の `<StrictMode>` は、開発時だけ、コンポーネントを表示した直後にわざと一度片付けて、もう一度表示し直す。そのため `useEffect` も2回呼ばれ、リクエストが2回送られる。後片付けを書き忘れたコードの問題を、開発中に見つけやすくするための仕組みである。`npm run build` で作った本番用のファイルでは1回になる。ステップ10では、この重複を気にしなくてよい方法に置き換える。

### よくあるつまずき

- 依存配列の `[]` を書き忘れた → `useEffect` が描画のたびに呼ばれる。`setPlaces` で state が変わると再描画され、また `fetch` する、を繰り返す。画面は正常に見えるが、Network タブに `places` へのリクエストが止まらずに並ぶ。`useEffect` の第2引数に `[]` を書く。
- `useEffect(async () => { ... }, [])` と書いた → `npx tsc --noEmit` が次のエラーを出す。内側に `async` 関数を作って呼ぶ。

  ```text
  error TS2345: Argument of type '() => Promise<void>' is not assignable to parameter of type 'EffectCallback'.
  ```

- ずっと「サーバーに接続できませんでした。」になる → バックエンドが動いていないか、`fetch('http://127.0.0.1:8080/api/places')` のようにバックエンドのアドレスを直接書いて CORS エラーになっている（ステップ8）。Network タブと、開発サーバーのターミナルのログを確認する。
- `await` を付け忘れた（`const response = fetch('/api/places');`） → `response` が `Response` ではなく Promise になり、`npx tsc --noEmit` が `error TS2339: Property 'ok' does not exist on type 'Promise<Response>'.` と指摘する。Promise は値そのものではない。`await` で中の値を取り出す。
