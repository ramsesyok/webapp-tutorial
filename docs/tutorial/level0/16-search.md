[目次](README.md) ・ [前へ](15-url-state.md) ・ [次へ](17-detail.md)

## ステップ16: キーワードとカテゴリで検索する

### このステップで学ぶこと

検索フォームを作り、検索条件をURLに入れて、APIに渡す。入力欄の値は、フォームのコンポーネントが自分の state として持つ。URLの検索条件が「戻る」などで外から変わったときは、`key` を変えてフォームを作り直し、入力欄をURLに合わせる。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| 制御されたコンポーネント（controlled component） | テキストフィールドとモデルのバインディング | 入力欄の値を state に持ち、入力のたびに state を更新し、state の値を入力欄に表示する |
| `event.preventDefault()` | なし | ブラウザーの既定の動作（フォーム送信でページを読み込み直す）を止める |
| `key` を変える | オブジェクトを `new` で作り直す | React は `key` が変わったコンポーネントを捨て、新しく作る。中の state も初期値からやり直す |

### 手順

1. `src/places.ts` に、検索条件の型と、URLから検索条件を読む関数を追加する。`getSelectedId` の前に置く。

   ```ts
   export type SearchFilters = { q?: string; category?: Category };

   // URLの文字列がカテゴリのどれかに一致するかを確かめる。ステップ20でZodの検証に置き換える。
   function isCategory(value: string | null): value is Category {
     return categories.some((category) => category === value);
   }

   export function getSearchFilters(params: URLSearchParams): SearchFilters {
     const category = params.get('category');
     return {
       q: params.get('q')?.trim() || undefined,
       category: isCategory(category) ? category : undefined,
     };
   }
   ```

2. `src/api/use-places.ts` を次の内容に置き換える。検索条件を受け取り、生成したフックに渡す。

   ```ts
   import type { SearchFilters } from '../places';
   import { useListPlaces } from './generated/places';

   // Orvalが生成したフックを呼ぶ。HTTPレスポンスから画面で使う本文を取り出す。
   export function usePlaces(filters: SearchFilters) {
     return useListPlaces(filters, { query: { select: (response) => response.data } });
   }
   ```

3. `src/App.tsx` の import を次のようにする。

   ```tsx
   import CloseRounded from '@mui/icons-material/CloseRounded';
   import ExploreRounded from '@mui/icons-material/ExploreRounded';
   import PlaceOutlined from '@mui/icons-material/PlaceOutlined';
   import SearchRounded from '@mui/icons-material/SearchRounded';
   import {
     Alert, Button, Chip, CircularProgress, IconButton, List, ListItemButton, ListItemText, MenuItem, Paper, Stack, TextField,
     Typography,
   } from '@mui/material';
   import { useState, type FormEvent } from 'react';
   import { useSearchParams } from 'react-router';
   import { usePlaces } from './api/use-places';
   import { PlaceMap } from './PlaceMap';
   import {
     categories, categoryColors, categoryLabels, errorMessage, getSearchFilters, getSelectedId,
     type Category, type PlaceSummary, type SearchFilters,
   } from './places';
   ```

4. `emptyPlaces` の後ろ、`App` 関数の前に、検索フォームのコンポーネントを追加する。

   ```tsx
   type SearchProps = {
     filters: SearchFilters;
     onApply: (filters: SearchFilters) => void;
   };

   function SearchForm({ filters, onApply }: SearchProps) {
     const [q, setQ] = useState(filters.q ?? '');
     const [category, setCategory] = useState<Category | ''>(filters.category ?? '');
     function submit(event: FormEvent) {
       event.preventDefault();
       onApply({ q: q.trim() || undefined, category: category || undefined });
     }
     return (
       <form className="search-form" onSubmit={submit}>
         <TextField label="キーワード" value={q} onChange={(e) => setQ(e.target.value)} size="small"
           placeholder="名前やメモで探す" slotProps={{ htmlInput: { maxLength: 100 } }} fullWidth />
         <div className="search-actions">
           <TextField label="カテゴリ" select value={category} size="small" fullWidth
             onChange={(e) => setCategory(e.target.value as Category | '')}>
             <MenuItem value="">すべて</MenuItem>
             {categories.map((item) => <MenuItem key={item} value={item}>{categoryLabels[item]}</MenuItem>)}
           </TextField>
           <Button type="submit" variant="contained" startIcon={<SearchRounded />} sx={{ flexShrink: 0 }}>検索</Button>
           <Button type="button" sx={{ flexShrink: 0 }} onClick={() => {
             setQ('');
             setCategory('');
             onApply({});
           }}>クリア</Button>
         </div>
       </form>
     );
   }
   ```

5. `App` 関数の先頭で、URLから検索条件を読み、`usePlaces` に渡す。

   ```tsx
   export function App() {
     const [params, setParams] = useSearchParams();
     const filters = getSearchFilters(params);
     const selectedId = getSelectedId(params);
     const list = usePlaces(filters);
   ```

6. `select` 関数の後ろに、検索条件をURLに書く関数を追加する。

   ```tsx
     function applySearch(nextFilters: SearchFilters) {
       const next = new URLSearchParams(params);
       next.delete('q');
       next.delete('category');
       if (nextFilters.q) next.set('q', nextFilters.q);
       if (nextFilters.category) next.set('category', nextFilters.category);
       if (next.toString() !== params.toString()) setParams(next);
     }
   ```

7. 「場所を探す」の見出しの `div` の後ろに、検索フォームを置く。

   ```tsx
               <SearchForm key={JSON.stringify(filters)} filters={filters} onApply={applySearch} />
   ```

> **Hey API版の場合**
>
> **生成物の使い方。** 生成したオプションには、検索条件を `query` に入れて渡す。手順2の `src/api/use-places.ts` は次のとおり。キャッシュのキーも、生成したオプションが条件から作る。
>
> ```ts
> import { useQuery } from '@tanstack/react-query';
> import type { SearchFilters } from '../places';
> import { listPlacesOptions } from './generated/@tanstack/react-query.gen';
>
> // Hey APIが生成したオプションをTanStack Queryのフックに渡す。
> // 生成オプションがAPIを呼び、成功時は本文を返し、非2xxはrejectする。
> export function usePlaces(filters: SearchFilters) {
>   return useQuery(listPlacesOptions({ query: filters }));
> }
> ```

### 実行して確認する

1. `http://127.0.0.1:5173/` を開く。「場所を探す」に、キーワードとカテゴリの入力欄と、「検索」「クリア」のボタンが表示される。
2. キーワードに「ベルリン」と入力して Enter を押す（または「検索」を押す）。URLが `?q=ベルリン` を含む形（アドレスバーでは `%E3%83%99...` と表示されることもある）になり、一覧が「ブランデンブルク門」「ベルリン動物園」の2件になる。地図のピンも2つになる。「ブランデンブルク門」は名前に「ベルリン」を含まないが、メモ（「ベルリン観光の初日に訪れたい」）に含むので一致する。
3. カテゴリで「観光」を選んで「検索」を押す。「ブランデンブルク門」の1件になる。
4. キーワードを「xyz」にして検索する。「条件に一致する場所がありません。」と表示され、件数は「0 件」になる。
5. ブラウザーの「戻る」を押す。URLが1つ前の条件に戻り、入力欄の値も一覧も、その条件に戻る。
6. 「クリア」を押す。入力欄が空になり、URLから `q` と `category` が消え、3件に戻る。
7. Network タブで、検索のたびに `places?q=...` へのリクエストが送られていることを確認する。
8. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

### コードの解説

**検索はサーバーで行う。** 一覧を全件取ってから画面で絞り込むこともできるが、業務アプリではデータが多く、全件は取れない。検索条件をAPIに渡し、サーバーが絞り込んだ結果を受け取る。`useListPlaces(filters, ...)` は、`filters` からURLのクエリ（`/api/places?q=...&category=...`）を作る。値が `undefined` の条件は、クエリに入れない。

**検索条件ごとにキャッシュされる。** 生成したフックは、`filters` をキャッシュのキーに含める。条件を変えると別のキーになるので、新しく取得する。「戻る」で前の条件に戻ると、同じキーの結果がキャッシュにあるので、すぐに表示してから取り直す（ステップ10の `staleTime: 0`）。

**検索条件もURLに持たせる。** ステップ15と同じ理由で、検索条件もURLに入れる。`applySearch` は、今のクエリをコピーして `q` と `category` だけを書き換えるので、選択中の場所（`place`）は残る。

**URLの値を型に合わせる。** `getSearchFilters` は、URLの `category` が3つのカテゴリのどれかのときだけ採用する。`isCategory` の戻り値の型 `value is Category` は型の述語（type predicate）で、`true` を返したときは `value` を `Category` として扱ってよいと TypeScript に伝える。ステップ7の `&&` による型の絞り込みと同じ仕組みを、自分で書いた関数で使えるようにしている。

**制御されたコンポーネント。** `TextField` に `value={q}` と `onChange={(e) => setQ(e.target.value)}` を渡している。入力するたびに `onChange` が呼ばれて state が変わり、再描画で新しい `q` が入力欄に表示される。入力欄の値の持ち主は React の state で、DOM はそれを表示しているだけ、という形にする。このような入力欄を制御されたコンポーネントと呼ぶ。`e.target` は、イベントが起きた DOM の要素（ここでは `<input>`）である。

**入力中の値と、確定した条件を分ける。** 入力欄に1文字打つたびに検索すると、APIを何度も呼ぶ。入力中の値は `SearchForm` の state に持ち、「検索」を押したときだけ `onApply` で `App` に渡してURLに書く。

**フォームの送信。** `<form onSubmit={submit}>` の中で Enter を押すか、`type="submit"` のボタンを押すと、`submit` が呼ばれる。ブラウザーの既定の動作では、フォームの送信はページを読み込み直してサーバーに送る。`event.preventDefault()` でそれを止め、JavaScript で処理する。「クリア」のボタンは `type="button"` を明示して、フォームの送信ではなく `onClick` の処理だけを行うようにしている。

**`key` でフォームを作り直す。** `SearchForm` の state の初期値は `useState(filters.q ?? '')` で、最初の描画のときだけ使われる。その後 `filters` の props が変わっても、state は変わらない。「戻る」でURLの条件が変わったとき、入力欄が古い値のまま残ってしまう。

そこで `key={JSON.stringify(filters)}` を付けた。`JSON.stringify` は、オブジェクトをJSONの文字列にする関数で、条件が変われば文字列も変わる。ステップ6で見たように、React は `key` で「同じコンポーネントか」を判断する。`key` が変わると、前の `SearchForm` を捨てて新しく作るので、state も新しい `filters` から作り直される。

**その他の書き方。**

- `function SearchForm({ filters, onApply }: SearchProps)` は、props のオブジェクトを分割代入で受け取っている。`props.filters` と書く代わりに、`filters` で使える。
- `q.trim() || undefined` は、前後の空白を除いて空文字になったら `undefined` にする。`||` は、左辺が偽（空文字を含む）なら右辺を返す。
- `slotProps={{ htmlInput: { maxLength: 100 } }}` は、MUI の `TextField` の中にある `<input>` に `maxLength` を渡す書き方である。OpenAPI定義の `q` の最大長100文字に合わせた。
- `select` を付けた `TextField` は、選択式の入力欄になる。`e.target.value` は文字列なので、`as Category | ''` で型を付けている。

### よくあるつまずき

- 検索を押すと、ページ全体が読み込み直され、URLが `http://127.0.0.1:5173/?` になって検索条件も選択も消える → `submit` の中で `event.preventDefault()` を呼んでいない。ブラウザーが既定の動作でフォームを送信している。
- 「戻る」でURLと一覧は戻るのに、入力欄に検索した文字が残ったままになる → `SearchForm` に `key={JSON.stringify(filters)}` を付けていない。
- 検索してもピンの数が変わらない → `App.tsx` で `PlaceMap` に `places={places}` を渡しているか、`usePlaces(filters)` と条件を渡しているかを確認する。
