[目次](README.md) ・ [前へ](16-search.md) ・ [次へ](18-zustand.md)

## ステップ17: 選んだ場所の詳細をAPIから取得する

### このステップで学ぶこと

一覧のAPIはメモを返さないので、場所を選んだら詳細のAPI（`GET /api/places/{placeId}`）からメモを含む詳細を取得する。場所を選んでいないときは取得しない。フックは条件によって呼んだり呼ばなかったりできない（フックのルール、Rules of Hooks）ので、フックは毎回呼び、TanStack Query の `enabled` で取得するかどうかを切り替える。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| フックのルール | なし | React は、フックを呼んだ順番で state を対応づける。`if` の中で呼ぶと順番がずれる |
| `enabled: false` | 遅延ロード（`FetchType.LAZY`） | フックは呼ぶが、条件が整うまで取得を始めない |
| `setParams(next, { replace: true })` | なし | 履歴に新しい項目を積まず、今の項目を置き換える |

### 手順

1. `src/api/use-places.ts` を次の内容に置き換える。詳細を取得する `usePlace` を追加する。

   ```ts
   import type { SearchFilters } from '../places';
   import { useGetPlace, useListPlaces } from './generated/places';

   // Orvalが生成したフックを呼ぶ。HTTPレスポンスから画面で使う本文を取り出す。
   export function usePlaces(filters: SearchFilters) {
     return useListPlaces(filters, { query: { select: (response) => response.data } });
   }

   export function usePlace(id: number | undefined) {
     return useGetPlace(id ?? 0, {
       query: { enabled: id !== undefined, select: (response) => response.data },
     });
   }
   ```

2. `src/App.tsx` の import で、`react` から `useEffect` を、`./api/use-places` から `usePlace` を読み込む。

   ```tsx
   import { useEffect, useState, type FormEvent } from 'react';
   import { useSearchParams } from 'react-router';
   import { usePlace, usePlaces } from './api/use-places';
   ```

3. `App` 関数の中の、`const list = usePlaces(filters);` から `const selectedPlace = ...;` までの3行を、次の4行に置き換える。`detail` の行を加えて詳細を取得し、`selectedPlace` の末尾に `?? detail.data` を付けて、一覧になければ詳細の結果を使う。

   ```tsx
     const list = usePlaces(filters);
     const detail = usePlace(selectedId);
     const places = list.data ?? emptyPlaces;
     const selectedPlace = places.find((item) => item.id === selectedId) ?? detail.data;
   ```

4. `applySearch` 関数の後ろに、選択中の場所が検索結果から外れたら選択を外す effect を追加する。

   ```tsx
     const outsideResult = selectedId !== undefined && !places.some((item) => item.id === selectedId);
     useEffect(() => {
       if (!list.isSuccess || list.isFetching || !detail.isSuccess || !outsideResult) return;
       const next = new URLSearchParams(params);
       next.delete('place');
       setParams(next, { replace: true });
     }, [detail.isSuccess, list.isFetching, list.isSuccess, outsideResult, params, setParams]);
   ```

5. 「場所の詳細」の `<div className="detail-content">` の中を、次のように変える。詳細の取得中、エラー、取得済みで表示を分け、メモも表示する。

   ```tsx
               <div className="detail-content">
                 {selectedId === undefined && <Typography color="text.secondary" variant="body2">地図または一覧から場所を選んでください。</Typography>}
                 {selectedId !== undefined && detail.isPending && <CircularProgress size={24} aria-label="詳細を取得中" />}
                 {selectedId !== undefined && detail.isError && <Alert severity="error">{errorMessage(detail.error)}</Alert>}
                 {selectedId !== undefined && detail.data && (
                   <Stack spacing={1.5}>
                     <Typography variant="h6" component="h3" sx={{ fontWeight: 650 }}>{detail.data.name}</Typography>
                     <Typography variant="body2" color="text.secondary">
                       {categoryLabels[detail.data.category]} ・ {detail.data.latitude.toFixed(4)}, {detail.data.longitude.toFixed(4)}
                     </Typography>
                     <Typography className="place-memo" variant="body2">{detail.data.memo || 'メモはありません。'}</Typography>
                   </Stack>
                 )}
               </div>
   ```

> **Hey API版の場合**
>
> **生成物の使い方。** 詳細のオプションには、パスのパラメーターを `path` に入れて渡す。`enabled` は、生成したオプションを展開した後ろに追加する。手順1の `src/api/use-places.ts` は次のとおり。
>
> ```ts
> import { useQuery } from '@tanstack/react-query';
> import type { SearchFilters } from '../places';
> import { getPlaceOptions, listPlacesOptions } from './generated/@tanstack/react-query.gen';
>
> // Hey APIが生成したオプションをTanStack Queryのフックに渡す。
> // 生成オプションがAPIを呼び、成功時は本文を返し、非2xxはrejectする。
> export function usePlaces(filters: SearchFilters) {
>   return useQuery(listPlacesOptions({ query: filters }));
> }
>
> export function usePlace(id: number | undefined) {
>   return useQuery({
>     ...getPlaceOptions({ path: { placeId: id ?? 0 } }),
>     enabled: id !== undefined,
>   });
> }
> ```
>
> **エラーの扱い。** 404のとき、Hey API の生成オプションは本文の `{ code, message }` を投げる。ステップ11で追加した `errorMessage` がその `message` を取り出すので、表示は Orval版と同じ「指定した場所が見つかりません。」になる。

### 実行して確認する

1. `http://127.0.0.1:5173/` で「ブランデンブルク門」を選ぶ。詳細に、名前と座標の下にメモ「ベルリン観光の初日に訪れたい」が表示される。Network タブには `places/1` へのリクエストが記録される。
2. 何も選んでいない状態で再読み込みし、Network タブを見る。`places/...` の詳細のリクエストは送られない。
3. アドレスバーで `http://127.0.0.1:5173/?place=999` を開く。存在しないIDなので、詳細に「指定した場所が見つかりません。」と表示される。Network タブでは `places/999` が `404 Not Found` になっている。このメッセージは、ステップ11の `errorMessage` が、404の本文の `message` から取り出したものである。
4. 「ブランデンブルク門」を選んだまま、キーワード「動物園」で検索する。一覧が「ベルリン動物園」だけになり、選択していた「ブランデンブルク門」が結果から外れるので、URLから `place=1` が消えて、詳細は「地図または一覧から場所を選んでください。」に戻る。
5. 続けてブラウザーの「戻る」を押す。検索前の状態（3件、「ブランデンブルク門」を選択）に戻る。
6. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

### コードの解説

**一覧と詳細を分ける理由。** 一覧のAPIは、地図のピンと一覧に必要な項目だけを返す。メモのように長くなりうる項目は、詳細のAPIで1件ずつ取得する。業務アプリでは、一覧に全項目を載せると通信量が増えるので、このように分けることが多い。

**フックのルール。** React は、コンポーネントの中でフックが呼ばれた順番で、それぞれの state を覚えている。1回目の描画で「1番目は `useSearchParams`、2番目は `usePlaces`…」と記録し、2回目以降も同じ順番で呼ばれる前提で値を返す。選択しているときだけ `usePlace` を呼ぶように書くと、選択した瞬間にフックの数が増え、React が対応づけを失って画面が止まる。そのため、フックは次の規則で呼ぶ。

- コンポーネント（または `use` で始まる関数）のトップレベルで呼ぶ。`if`、ループ、入れ子の関数（`select` やイベントハンドラーなど）の中では呼ばない。
- 途中で `return` する場合は、その `return` より前で呼ぶ。

トップレベルであれば、関数の定義や他の変数の後ろに書いてもよい。手順4の `useEffect` を `applySearch` の後ろに置いているのはこのためで、描画のたびに必ず同じ順番で呼ばれる。

**`enabled` で取得を止める。** `usePlace` は、選択していないときも毎回呼ぶ。そのとき `id` は `undefined` だが、生成したフックは数値のIDを求めるので、`id ?? 0` で仮の値を渡す。`enabled: id !== undefined` を指定しているので、`id` が `undefined` のうちは取得を始めず、仮の `0` でAPIが呼ばれることはない。`id` が決まると `enabled` が `true` になり、取得が始まる。

**詳細の表示の条件。** `selectedId !== undefined && detail.isPending` のように、どの表示も「選択しているとき」に限っている。`enabled: false` のクエリは、取得していなくても `isPending` が `true` になるので、選択していないときに読み込み中の表示を出さないためである。

**`selectedPlace` の補い。** 地図を選択中の場所へ動かすには、`selectedPlace`（ステップ14）が要る。`?place=1` を直接開いたとき、一覧より先に詳細が届くことがある。`?? detail.data` で、一覧にないときは詳細の結果を使い、どちらか早く届いた方で地図を動かす。

**検索結果から外れた選択を外す。** 選択した場所が検索で一覧から消えたとき、詳細だけが残ると、地図にピンがないのに詳細が表示されて分かりにくい。`outsideResult` は「選択しているが、一覧にない」ことを表す。effect の条件は次のとおり。

- `list.isSuccess` かつ `!list.isFetching`：一覧の取得が終わっている。`isFetching` は、リクエストを送っている間 `true` になる。`isPending`（ステップ10）は「まだ結果が一度もない」ときだけ `true` だが、`isFetching` は、キャッシュの結果があって `isSuccess` が `true` のまま取り直している間も `true` になる。検索条件を変えた直後は、古い一覧が残っていることがあるので、取り直しが終わるまで待つ。
- `detail.isSuccess`：詳細が取得できた（場所が存在する）。`?place=999` のように存在しない場所では選択を外さず、「指定した場所が見つかりません。」を表示したままにする。

選択を外すときは `setParams(next, { replace: true })` で、履歴に新しい項目を積まずに今のURLを置き換える。検索した操作と、それに伴って選択が外れたことを、1つの操作として履歴に残すためである。「戻る」を1回押せば、検索前の状態に戻れる。新しい項目を積むと、「戻る」で選択付きのURLに戻った直後に、この effect がまた選択を外して履歴を積むので、検索前に戻れなくなる。

**依存配列。** この effect の中で使っている、描画のたびに変わりうる値（`detail.isSuccess`、`list.isFetching`、`list.isSuccess`、`outsideResult`、`params`、`setParams`）をすべて依存配列に書いている（ステップ13）。

**`detail.data.memo || 'メモはありません。'`。** メモが空文字のときに、代わりの文を表示する。

### よくあるつまずき

- 場所を選んだ瞬間に画面が真っ白になり、Console に次のエラーが出る → `usePlace` を `if` や三項演算子の中で呼んでいる。フックは毎回、同じ順番で呼び、取得するかどうかは `enabled` で決める。

  ```text
  Uncaught Error: Rendered more hooks than during the previous render.
  ```

- 何も選んでいないのに、詳細に読み込み中の丸いアイコンが出続ける → 詳細の表示の条件に `selectedId !== undefined &&` を書き忘れている。`enabled: false` のクエリは `isPending` が `true` のままである。
- 何も選んでいないのに、Network タブに `places/0` へのリクエストが出て `400 Bad Request` になる → `usePlace` の `enabled: id !== undefined` を書き忘れている。
- 検索で選択が外れた後、「戻る」を押しても検索前に戻れない → `setParams(next, { replace: true })` の `{ replace: true }` を書き忘れている。「戻る」で `place=1` 付きのURLに戻った直後に、effect がまた選択を外して新しい履歴を積むので、いつまでも検索後の画面から出られない。
