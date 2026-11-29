[目次](README.md) ・ [前へ](14-pin-click.md) ・ [次へ](16-search.md)

## ステップ15: 選択中の場所をURLに持たせる

### このステップで学ぶこと

選択中の場所を `useState` ではなく、URLのクエリ文字列（query string、`?place=1` の部分）に持たせる。React Router の `useSearchParams` で、URLを state のように読み書きする。URLに状態があれば、再読み込みしても、URLを他の人に送っても、ブラウザーの「戻る」でも、同じ画面を復元できる。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| URLのクエリ文字列 | サーブレットのリクエストパラメーター（`request.getParameter("place")`） | サーバーに送らずに、ブラウザーの中だけでURLを書き換える。ページは読み込み直さない |
| `useSearchParams` | なし | URLのクエリを読み、書き換える関数を返すフック。書き換えると、`useState` と同じく再描画される |
| ブラウザーの履歴（history） | なし | URLを書き換えるたびに履歴に積まれ、「戻る」で前のURLに戻る |

### 手順

1. 開発サーバーを止め、React Router を入れる。

   ```powershell
   npm install -E react-router@7.18.7
   ```

2. `src/main.tsx` で `BrowserRouter` を読み込み、`App` を囲む。

   ```tsx
   import { BrowserRouter } from 'react-router';
   ```

   ```tsx
         <QueryClientProvider client={queryClient}>
           <BrowserRouter>
             <App />
           </BrowserRouter>
         </QueryClientProvider>
   ```

3. `src/places.ts` に、URLのクエリから場所のIDを読む関数を追加する。`errorMessage` の前（`PlaceSummary` の型の後ろ）に置く。

   ```ts
   export function getSelectedId(params: URLSearchParams) {
     const rawValue = params.get('place');
     if (!rawValue || !/^[1-9]\d*$/.test(rawValue)) return undefined;
     const id = Number(rawValue);
     return id <= 2147483647 ? id : undefined;
   }
   ```

4. `src/App.tsx` を次のように変える。
   - `import { useState } from 'react';` を `useSearchParams` の import に置き換え、`./places` の import に `getSelectedId` を加える。

     ```tsx
     import { useSearchParams } from 'react-router';
     import { usePlaces } from './api/use-places';
     import { PlaceMap } from './PlaceMap';
     import { categories, categoryColors, categoryLabels, errorMessage, getSelectedId, type PlaceSummary } from './places';
     ```

   - `App` 関数の先頭を次のようにする。`selectedId` の `useState` を消し、URLから読む。選択を変える関数 `select` を追加する。

     ```tsx
     export function App() {
       const [params, setParams] = useSearchParams();
       const selectedId = getSelectedId(params);
       const list = usePlaces();
       const places = list.data ?? emptyPlaces;
       const selectedPlace = places.find((item) => item.id === selectedId);

       // 書き込むのは共有URLだけ。再読み込みと履歴移動も同じ画面状態から復元する。
       function select(id: number | undefined) {
         const next = new URLSearchParams(params);
         if (id === undefined) next.delete('place');
         else next.set('place', String(id));
         if (next.toString() !== params.toString()) setParams(next);
       }
     ```

   - `setSelectedId(...)` を呼んでいる3か所を、`select(...)` に置き換える。

     ```tsx
               onSelect={(id) => select(id)} />
     ```

     ```tsx
                     <ListItemButton key={place.id} selected={place.id === selectedId} onClick={() => select(place.id)}>
     ```

     ```tsx
                 {selectedId !== undefined && <IconButton aria-label="詳細を閉じる" onClick={() => select(undefined)} size="small"><CloseRounded /></IconButton>}
     ```

### 実行して確認する

1. `npm run dev` で起動し、`http://127.0.0.1:5173/` を開く。一覧で「ベルリン動物園」を選ぶ。アドレスバーのURLが `http://127.0.0.1:5173/?place=2` に変わる。
2. ブラウザーを再読み込みする。ステップ7では選択が消えたが、今度は「ベルリン動物園」が選ばれたまま表示され、地図もベルリンへ動く。
3. 「台北の夜市」を選んでから、ブラウザーの「戻る」ボタンを押す。URLが `?place=2` に戻り、選択も「ベルリン動物園」に戻る。もう一度「戻る」と、何も選んでいない状態に戻る。
4. 詳細の「×」を押すと、URLから `?place=...` が消える。
5. アドレスバーに `http://127.0.0.1:5173/?place=abc` と入力して開く。数値でないので、何も選ばれていない状態で表示される。
6. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

### コードの解説

**なぜURLに持たせるのか。** `useState` の値は、そのタブのメモリーにしかない。再読み込みすると消え、URLを他の人に送っても選択は伝わらない。業務アプリでは「この案件の画面のURLを送る」「一覧で絞り込んでから詳細を開き、戻ると絞り込みが残っている」ことがよく求められる。画面の状態のうち、共有や復元をしたいもの（選択、検索条件、ページ番号など）はURLに持たせる。ステップ16では検索条件もURLに入れる。

**SPAとURL。** この画面は、1つの HTML（`index.html`）を読み込み、その後は JavaScript で画面を書き換える。このような作りを SPA（Single Page Application）と呼ぶ。ブラウザーの History API を使うと、ページを読み込み直さずにアドレスバーのURLだけを書き換えられ、その変更が履歴に積まれる。React Router は、この仕組みを React の state のように扱えるようにするライブラリーである。

**`BrowserRouter`。** URLの変化を監視し、内側のコンポーネントに今のURLを配る。`useSearchParams` などの React Router のフックは、`BrowserRouter` の内側でだけ使える。

**`useSearchParams`。** `useState` と同じ形で、`[今のクエリ, 書き換える関数]` を返す。`params` はブラウザー標準の `URLSearchParams` で、`params.get('place')` で値を文字列として取り出せる。`setParams(next)` でURLを書き換えると、履歴に新しい項目が積まれ、再描画される。ブラウザーの「戻る」でURLが戻ったときも、`params` が変わって再描画される。

**`select` 関数。** 今のクエリをコピーして（`new URLSearchParams(params)`）、`place` だけを書き換える。コピーするのは、ステップ16で他のクエリ（検索条件）を加えたときに、それを消さないためである。URLが変わらないとき（同じ場所をもう一度クリックしたとき）は `setParams` を呼ばず、同じURLが履歴に重ならないようにしている。

**URLの値は信用しない。** URLは誰でも書き換えられるので、`?place=abc` や `?place=-1` が来るかもしれない。`getSelectedId` は、`/^[1-9]\d*$/`（1から始まる数字だけの文字列）に合うときだけ数値に変換し、それ以外は「選択なし」とする。`2147483647` は、OpenAPI定義の `PlaceId` の最大値（32ビット整数の最大値）である。

**`selectedId` は state ではなく、URLから計算した値になった。** `App` は描画のたびに `getSelectedId(params)` を呼んで選択中のIDを求める。同じ情報を `useState` とURLの両方に持つと、どちらが正しいか分からなくなる。1か所（URL）にだけ持ち、他は計算で求める。

### よくあるつまずき

- 画面が真っ白になり、Console に次のエラーが出る → `main.tsx` で `App` を `<BrowserRouter>` で囲んでいない。

  ```text
  useLocation() may be used only in the context of a <Router> component.
  ```

- `npx tsc --noEmit` が `error TS2552: Cannot find name 'setSelectedId'. Did you mean 'selectedId'?` を出す → `setSelectedId` を `select` に置き換え忘れた場所が残っている。エラーの行番号の場所を `select` に直す。
- 再読み込みしても選択が復元されない → URLに `?place=` が付いているかを確認する。付いていなければ、`select` を呼んでいない。付いているのに選ばれなければ、`getSelectedId` を確認する。
