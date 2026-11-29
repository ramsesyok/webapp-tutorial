[目次](README.md) ・ [前へ](06-types-and-list.md) ・ [次へ](08-proxy.md)

## ステップ7: 一覧で選んだ場所を詳細に表示する

### このステップで学ぶこと

コンポーネントが覚えておく値を state（状態）と呼ぶ。`useState` で state を作り、セッター関数で新しい値を渡すと、React がコンポーネントを呼び直して画面を描き直す。これを再レンダリング（re-render）と呼ぶ。この教材では、以降「再描画」とも書く。どちらも同じ意味である。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| `useState` | フィールド変数 | 直接代入しない。セッター関数に新しい値を渡すと、React が再レンダリングする |
| 再レンダリング | `repaint()` | 関数コンポーネント全体が呼び直される。React が前回との差分だけを DOM に反映する |
| `onClick={() => ...}` | `addActionListener(e -> ...)` | JSX の属性に関数を渡す。リスナーの登録・解除は React が行う |
| `undefined` | `null`、`nullptr` | JavaScript には「値がない」を表す値が `null` と `undefined` の2つある。この教材では主に `undefined` を使う |

### 手順

1. `src/App.tsx` の import を次のように変える。閉じるボタンのアイコン、`IconButton`、`Stack`、`useState` を追加する。

   ```tsx
   import CloseRounded from '@mui/icons-material/CloseRounded';
   import ExploreRounded from '@mui/icons-material/ExploreRounded';
   import PlaceOutlined from '@mui/icons-material/PlaceOutlined';
   import { Chip, IconButton, List, ListItemButton, ListItemText, Paper, Stack, Typography } from '@mui/material';
   import { useState } from 'react';
   ```

2. `App` 関数の先頭、`const places = samplePlaces;` の下に、選択中の場所のIDを覚える state を追加する。

   ```tsx
   export function App() {
     const places = samplePlaces;
     // 選択中の場所のID。何も選んでいないときは undefined。ステップ15でURLへ移す。
     const [selectedId, setSelectedId] = useState<number>();
     const selectedPlace = places.find((item) => item.id === selectedId);
   ```

3. 一覧の `ListItemButton` に、選択中かどうかの表示とクリック時の処理を追加する。

   ```tsx
                   <ListItemButton key={place.id} selected={place.id === selectedId} onClick={() => setSelectedId(place.id)}>
   ```

4. 「場所の詳細」の `Paper` の中を、次のように変える。見出しの横に閉じるボタンを置き、選択中の場所があれば名前・カテゴリ・座標を表示する。

   ```tsx
             <Paper component="section" variant="outlined" aria-labelledby="detail-title">
               <div className="panel-heading side-heading">
                 <Typography id="detail-title" variant="h6" component="h2" sx={{ fontWeight: 700 }}>場所の詳細</Typography>
                 {selectedId !== undefined && <IconButton aria-label="詳細を閉じる" onClick={() => setSelectedId(undefined)} size="small"><CloseRounded /></IconButton>}
               </div>
               <div className="detail-content">
                 {selectedPlace === undefined && <Typography color="text.secondary" variant="body2">地図または一覧から場所を選んでください。</Typography>}
                 {selectedPlace && (
                   <Stack spacing={1.5}>
                     <Typography variant="h6" component="h3" sx={{ fontWeight: 650 }}>{selectedPlace.name}</Typography>
                     <Typography variant="body2" color="text.secondary">
                       {categoryLabels[selectedPlace.category]} ・ {selectedPlace.latitude.toFixed(4)}, {selectedPlace.longitude.toFixed(4)}
                     </Typography>
                   </Stack>
                 )}
               </div>
             </Paper>
   ```

### 実行して確認する

1. `http://localhost:5173/` で「ベルリン動物園」をクリックする。一覧の項目が選択状態の色になり、「場所の詳細」に「ベルリン動物園」と「自然 ・ 52.5075, 13.3377」が表示される。
2. 別の場所をクリックすると、選択と詳細がその場所に切り替わる。
3. 詳細の右上の「×」を押すと、選択が外れて「地図または一覧から場所を選んでください。」に戻る。
4. ブラウザーを再読み込みすると、選択は消える。state はページを読み込み直すと初期値に戻る。ステップ15で、選択をURLに持たせて再読み込みしても残るようにする。
5. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

### コードの解説

**`useState` の戻り値。** `useState<number>()` は、`[現在の値, 値を変える関数]` の2要素の配列を返す。`const [selectedId, setSelectedId] = ...` は分割代入（destructuring）で、配列の要素を2つの変数に取り出している。初期値を渡していないので、最初の値は `undefined` で、型は `number | undefined` になる。

**なぜ普通の変数ではだめか。** 関数コンポーネントは、描くたびに先頭から呼び直される（ステップ4）。`let selectedId` と書いて `onClick` で代入しても、React は値が変わったことを知らないので描き直さない。仮に描き直しても、次の呼び出しで `let selectedId` が初期化されてしまう。`useState` の値は、React がコンポーネントの外に保存しておき、呼び直されるたびに最新の値を返す。

**セッターを呼ぶと再レンダリングされる。** `setSelectedId(place.id)` を呼ぶと、React は `App` を呼び直す。今度は `selectedId` に新しい値が入っているので、`selectedPlace` も選んだ場所になり、詳細が描かれる。セッターを呼んでも、その場で変数の値が変わるわけではない。新しい値は、次に `App` が呼ばれたときに `useState` から返る。

**state は直接書き換えない。** `selectedId = 2` のような代入はしない（`const` なのでコンパイルエラーになる）。必ずセッターに新しい値を渡す。オブジェクトの state を更新する方法はステップ19で扱う。

**`useState` のような `use` で始まる関数をフック（Hook）と呼ぶ。** フックは、コンポーネント関数のトップレベル（`if` やループ、入れ子の関数の中ではない場所）で、毎回同じ順序で呼ぶ。`if` の中で呼ぶと、React がどの state がどれかを取り違える。

**条件付きの描画。** `{selectedPlace && (...)}` は、`selectedPlace` が `undefined` のときは何も描かず、値があるときだけ `(...)` を描く。`&&` は、左辺が偽なら左辺を、真なら右辺を返す JavaScript の演算子である。

**`find` は見つからないと `undefined` を返す。** Java の `Optional` に近いが、包むのではなく、値そのものか `undefined` かになる。型は `PlaceSummary | undefined` で、`strict` の設定では、`undefined` の可能性を外さないとプロパティを読めない。`{selectedPlace && ...}` の内側では、TypeScript が `undefined` ではないと判断する（型の絞り込み、narrowing）。

**イベントハンドラー。** `onClick={() => setSelectedId(place.id)}` は、「クリックされたら `setSelectedId(place.id)` を呼ぶ関数」を渡している。`onClick={setSelectedId(place.id)}` と書くと、描画するたびにその場で呼ばれてしまうので、必ず関数で包む。

### よくあるつまずき

- `onClick={setSelectedId(place.id)}` と書いた → 描画のたびにセッターが呼ばれ、再レンダリングが止まらなくなる。画面は真っ白になり、Console に次のエラーが出る。`npx tsc --noEmit` も、`onClick` に関数ではなく `void` を渡しているとして `error TS2769: No overload matches this call.` を報告する。`onClick={() => setSelectedId(place.id)}` と関数で包む。

  ```text
  Uncaught Error: Too many re-renders. React limits the number of renders to prevent an infinite loop.
  ```

- `let selectedId` を作って代入したが画面が変わらない → React は普通の変数の変化を知らない。`useState` のセッターを使う。
- `{selectedPlace && (` を書かずに `selectedPlace.name` を使った → `npx tsc --noEmit` が `error TS18048: 'selectedPlace' is possibly 'undefined'.` と指摘する。`find` の戻り値は `undefined` になりうる。`{selectedPlace && ...}` の内側で使う。
- `useState` を `if` の中で呼んだ → フックは毎回同じ順序で呼ぶ必要がある。コンポーネント関数のトップレベルで、条件なしに呼ぶ。
