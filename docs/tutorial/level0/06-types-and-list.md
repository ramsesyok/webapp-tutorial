[目次](README.md) ・ [前へ](05-mui-layout.md) ・ [次へ](07-state.md)

## ステップ6: 型でデータの形を書き、一覧を表示する

### このステップで学ぶこと

TypeScript の `type` で、APIが返すデータの形を書く。TypeScript の型は、名前ではなく形で互換性を判断する（構造的型付け、structural typing）。型は実行時には消える。あわせて、配列から一覧を描くときに必要な `key` を知る。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| `type PlaceSummary = { ... }` | Java の `record`、C++ の `struct` | 実装を持たない「データの形」の宣言。`new` で作るクラスではなく、`{ id: 1, ... }` のようなオブジェクトがその形に合うかを調べる |
| `'sightseeing' \| 'nature' \| 'food'` | `enum Category { ... }` | 文字列の値そのものを型にできる（リテラル型の共用体）。実行時は普通の文字列 |
| 構造的型付け | 名前的型付け（`implements` を書いた型だけが互換） | 宣言で関係を書かなくても、必要なプロパティが揃っていれば代入できる |
| `Record<Category, string>` | `EnumMap<Category, String>` | すべてのキーに値を書かないとコンパイルエラーになる |
| 型の消去 | Java のジェネリクスの型消去 | TypeScript では型注釈がすべて消える。実行時に型を調べる手段はない |

### 手順

1. `src/places.ts` を新しく作る。場所のカテゴリと、一覧で使う場所の型を書く。

   ```ts
   // ステップ20で、Zodのスキーマから型を作る形に書き換える。
   export type Category = 'sightseeing' | 'nature' | 'food';
   export const categories: Category[] = ['sightseeing', 'nature', 'food'];
   export const categoryLabels: Record<Category, string> = {
     sightseeing: '観光',
     nature: '自然',
     food: '食事',
   };
   export const categoryColors: Record<Category, string> = {
     sightseeing: '#176857',
     nature: '#576d2e',
     food: '#a34a32',
   };

   export type PlaceSummary = {
     id: number;
     name: string;
     category: Category;
     longitude: number;
     latitude: number;
   };
   ```

   OpenAPI定義の `PlaceSummary`（ステップ1）と同じ項目を持たせている。

2. `src/App.tsx` を次の内容に置き換える。初期データと同じ3件の仮データを一覧に表示し、カテゴリごとの件数を数える。

   ```tsx
   import ExploreRounded from '@mui/icons-material/ExploreRounded';
   import PlaceOutlined from '@mui/icons-material/PlaceOutlined';
   import { Chip, List, ListItemButton, ListItemText, Paper, Typography } from '@mui/material';
   import { categories, categoryColors, categoryLabels, type PlaceSummary } from './places';

   // APIから取得するまでの仮データ。ステップ9でAPIの結果に置き換える。
   const samplePlaces: PlaceSummary[] = [
     { id: 1, name: 'ブランデンブルク門', category: 'sightseeing', longitude: 13.3777, latitude: 52.5163 },
     { id: 2, name: 'ベルリン動物園', category: 'nature', longitude: 13.3377, latitude: 52.5075 },
     { id: 3, name: '台北の夜市', category: 'food', longitude: 121.5246, latitude: 25.0879 },
   ];

   export function App() {
     const places = samplePlaces;

     const categoryCounts = { sightseeing: 0, nature: 0, food: 0 };
     for (const place of places) categoryCounts[place.category] += 1;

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
                 <Chip label={`${places.length} 件`} size="small" />
               </div>
               <List className="place-list" disablePadding>
                 {places.map((place) => (
                   <ListItemButton key={place.id}>
                     <PlaceOutlined sx={{ mr: 1, color: categoryColors[place.category] }} />
                     <ListItemText primary={place.name} />
                     <Chip label={categoryLabels[place.category]} size="small" variant="outlined" />
                   </ListItemButton>
                 ))}
               </List>
               <div className="list-footer">
                 {categories.map((category) => (
                   <span key={category}>{categoryLabels[category]} <strong>{categoryCounts[category]}</strong></span>
                 ))}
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

1. `http://localhost:5173/` を開く。「場所を探す」に「3 件」のチップと、「ブランデンブルク門」「ベルリン動物園」「台北の夜市」が、カテゴリ色のピンのアイコンとカテゴリ名付きで並ぶ。一覧の下に「観光 1　自然 1　食事 1」が表示される。
2. 型の検査を試す。`samplePlaces` の「台北の夜市」の `category: 'food'` を `category: 'shopping'` に書き換え、`npx tsc --noEmit` を実行する。`'shopping'` は `Category` に含まれないので、次のエラーになる。確かめたら `'food'` に戻す。

   ```text
   src/App.tsx(10,27): error TS2322: Type '"shopping"' is not assignable to type 'Category'.
   ```

3. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

### コードの解説

**`type` は形の宣言である。** `PlaceSummary` は、5つのプロパティを持つオブジェクトという「形」に名前を付けている。Java の `record` に近いが、`new PlaceSummary(...)` で作るのではない。`{ id: 1, name: 'ブランデンブルク門', ... }` というオブジェクトを書くと、TypeScript がその形が `PlaceSummary` に合うかを調べる。

**構造的型付け。** Java では、`class A implements Shape` と宣言した型だけが `Shape` として扱われる（名前的型付け）。TypeScript は宣言を見ず、形を見る。必要なプロパティが揃っていれば、どこで作ったオブジェクトでも代入できる。ステップ11で、OpenAPI定義から生成した型と、ここで手書きした型を混ぜて使う。名前は違っても形が同じなので、そのまま代入できる。

**型は実行時に消える。** TypeScript は JavaScript に型注釈を加えた言語で、実行前に型注釈をすべて取り除く。`samplePlaces: PlaceSummary[]` は、ブラウザーで動くときには `samplePlaces` だけになる。Java のようにリフレクションで実行時に型を調べることはできない。APIから届いたJSONが本当にこの形かどうかは、型では保証されない。実行時に値を検査する方法はステップ20で扱う。

**文字列リテラル型の共用体。** `'sightseeing' | 'nature' | 'food'` は、「この3つの文字列のどれか」という型である。Java の `enum` に近いが、値は普通の文字列なので、APIのJSONの値（`"category":"sightseeing"`）をそのまま入れられる。`Record<Category, string>` は「`Category` のすべての値をキーに持つオブジェクト」の型で、1つでも書き忘れるとコンパイルエラーになる。

**一覧の描画と `key`。** JSX の中で `places.map((place) => (<ListItemButton ...>))` と書くと、配列の要素ごとに JSX を作り、その配列を並べて描く。`map` は Java の `stream().map()` に近い。`(place) => (...)` はアロー関数（arrow function）で、Java のラムダ式 `place -> ...` に相当する。

React は、一覧のどの要素が前回のどの要素に当たるかを `key` で判断する。データが追加・削除されたとき、`key` が同じ要素は再利用し、違う要素だけを作り直す。そのため、`key` には配列の位置ではなく、データごとに変わらない値（ここではサーバーが発行した `id`）を使う。

**件数の数え方。** `const categoryCounts = { sightseeing: 0, nature: 0, food: 0 };` から、TypeScript は `{ sightseeing: number; nature: number; food: number }` という型を推論する。`place.category` は `Category` 型なので、`categoryCounts[place.category]` は必ず存在するキーになる。

`categoryCounts` は `const` で宣言しているが、`+= 1` で中身を書き換えている。`const` は変数への再代入（`categoryCounts = ...`）を禁止するだけで、変数が指すオブジェクトの中身は変えられる。Java の `final` を付けた参照と同じである。ステップ19で、state のオブジェクトの中身を書き換えてはいけない理由を扱う。

`` `${places.length} 件` `` は、テンプレートリテラル（template literal）である。バッククォートで囲み、`${}` の中に式を書く。Java の `String.format` に近い。

`type PlaceSummary` を import するとき、`import { ..., type PlaceSummary } from './places';` と `type` を付けている。型だけの import であることを示す書き方で、JavaScript に変換するときに消える。

### よくあるつまずき

- `key` を書き忘れた → 画面は表示されるが、開発者ツールの Console に次の警告が出る。`map` で作るいちばん外側の要素に `key` を付ける。

  ```text
  Each child in a list should have a unique "key" prop.
  ```

- `categoryLabels` に `food` を書き忘れた → `Property 'food' is missing in type ...` というエラーになる。`Record<Category, string>` はすべてのカテゴリの値を求める。
- `import { PlaceSummary } from './places';` と書いても動くか → このプロジェクトの設定では動くが、型だけを読み込むときは `type` を付けて、実行時に残らないことを明示する。
