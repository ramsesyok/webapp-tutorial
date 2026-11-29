[目次](README.md) ・ [前へ](11-orval.md) ・ [次へ](13-pins.md)

## ステップ12: OpenLayersで世界地図を表示する

### このステップで学ぶこと

地図ライブラリーの OpenLayers は、React とは関係なく、自分で DOM を作って地図を描く。React の画面の中に、React が管理しない部品を置くには、`useRef` で DOM の要素を受け取り、`useEffect` で地図を作り、後片付け（cleanup）の関数で地図を破棄する。地図の座標は、経度・緯度を、地図の投影法（projection）の座標に変換して使う。背景地図のデータを取得できなかったときは、地図の上に警告を出す。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| `useRef` | フィールドに保持した部品への参照 | 値を変えても再描画されない入れ物。`ref={target}` と書くと、React が DOM の要素を入れる |
| `useEffect` の後片付け | `dispose()`、`close()`、デストラクター | `useEffect` に渡した関数が返す関数。コンポーネントが画面から消えるときや、effect を呼び直す前に呼ばれる |
| `fromLonLat` | 座標変換ライブラリー（GeoTools の `CRS.findMathTransform` など） | 経度・緯度（度）を、ウェブ地図で使う Web メルカトル（EPSG:3857、単位はメートル）に変換する |

### 手順

1. 開発サーバーを止め、OpenLayers と、PMTiles 形式の地図を読む拡張を入れる。

   ```powershell
   npm install -E ol@10.11.0 ol-pmtiles@2.0.2
   ```

2. `src/main.tsx` に、OpenLayers のCSSを読み込む1行を追加する。`./styles.css` より前に置き、教材のCSSで一部を上書きできるようにする。

   ```tsx
   import { App } from './App';
   import 'ol/ol.css';
   import './styles.css';
   ```

3. `src/PlaceMap.tsx` を新しく作る。

   ```tsx
   import Alert from '@mui/material/Alert';
   import Map from 'ol/Map.js';
   import TileState from 'ol/TileState.js';
   import View from 'ol/View.js';
   import VectorTileLayer from 'ol/layer/VectorTile.js';
   import { fromLonLat } from 'ol/proj.js';
   import { Fill, Stroke, Style } from 'ol/style.js';
   import { PMTilesVectorSource } from 'ol-pmtiles';
   import { useEffect, useRef, useState } from 'react';

   const land = new Style({
     fill: new Fill({ color: '#eef0dd' }),
     stroke: new Stroke({ color: '#9ba88e', width: 0.85 }),
   });
   const referenceLine = new Style({
     stroke: new Stroke({ color: '#a6b7ac', width: 0.65, lineDash: [4, 5] }),
   });

   export function PlaceMap() {
     const target = useRef<HTMLDivElement>(null);
     const [tileError, setTileError] = useState(false);

     useEffect(() => {
       const tiles = new PMTilesVectorSource({
         url: new URL('/map/world.pmtiles', window.location.origin).href,
         wrapX: false,
       });
       const map = new Map({
         target: target.current!,
         layers: [
           new VectorTileLayer({
             source: tiles,
             style: (feature) => {
               const type = feature.getGeometry()?.getType();
               if (type === 'Polygon' || type === 'MultiPolygon') return land;
               if (type === 'LineString' || type === 'MultiLineString') return referenceLine;
             },
           }),
         ],
         view: new View({
           center: fromLonLat([22, 19]),
           zoom: 1.8,
           minZoom: 1,
           maxZoom: 10,
         }),
       });
       // ol-pmtiles 2.0.2は背景地図を取得できなくてもtileloaderrorイベントを出さないため、次の2か所で確かめる。
       // 起動時に地図ファイルのヘッダーを取得できないと、タイルの読み込みが始まらない。
       tiles.pmtiles_.getHeader().catch(() => setTileError(true));
       // 取得に失敗したタイルは、tileloadendを出した直後にERROR状態へ変わる。状態が確定してから確かめる。
       tiles.on('tileloadend', (event) => {
         setTimeout(() => setTileError(event.tile.getState() === TileState.ERROR));
       });

       return () => {
         map.dispose();
       };
     }, []);

     return (
       <div className="map-shell">
         <div ref={target} className="map-target" aria-label="世界地図" tabIndex={0} />
         {tileError && <Alert severity="warning" className="map-warning">背景地図を取得できませんでした。</Alert>}
       </div>
     );
   }
   ```

4. `src/App.tsx` に `PlaceMap` の import を追加する。

   ```tsx
   import { PlaceMap } from './PlaceMap';
   ```

5. 「世界地図」の `Paper` の中、見出しの `div` の後ろに、地図と凡例を置く。

   ```tsx
           <Paper component="section" variant="outlined" className="map-panel" aria-labelledby="map-title">
             <div className="panel-heading map-heading">
               <div>
                 <Typography id="map-title" variant="h6" component="h2" sx={{ fontWeight: 700 }}>世界地図</Typography>
                 <Typography variant="body2" color="text.secondary">ピンを選ぶと詳細を表示します</Typography>
               </div>
             </div>
             <PlaceMap />
             <div className="map-footer">
               {categories.map((category) => <span key={category}>
                 <span className="category-dot" style={{ backgroundColor: categoryColors[category] }} />
                 {categoryLabels[category]}
               </span>)}
               <span className="map-credit">Rendered with MapTiler Desktop</span>
             </div>
           </Paper>
   ```

### 実行して確認する

1. `npm run dev` で起動し、`http://127.0.0.1:5173/` を開く。「世界地図」の区画に、薄い緑の陸地と水色の海の世界地図が表示される。地図の下には、カテゴリの色の凡例と「Rendered with MapTiler Desktop」が表示される。
2. 地図をドラッグすると動き、マウスホイールや左上の「＋」「−」で拡大・縮小できる。
3. Network タブで、`world.pmtiles` へのリクエストが複数並ぶことを確認する。多くはステータスが `206 Partial Content` になる。
4. 開発者ツールの Elements タブで、`<div class="map-target" ...>` の中に、OpenLayers が作った `<div class="ol-viewport">` が **1つだけ** あることを確認する。
5. 背景地図を取得できないときの警告を確かめる。バックエンドのターミナルで Ctrl+C を押してバックエンドを止め、画面を再読み込みする。地図の区画は水色だけになり、右上に「背景地図を取得できませんでした。」の警告が出る。
6. バックエンドを起動し直して、画面を再読み込みする。世界地図が表示され、警告は出ない。
7. 地図が表示された状態で、もう一度バックエンドを止め、左上の「＋」で2回拡大する。新しいタイルを取得できないので、警告が出る。バックエンドを起動し直して「＋」でもう1回拡大すると、地図が表示され、警告が消える。
8. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

### コードの解説

**地図のデータ。** `world.pmtiles` はバックエンドが配信する地図のファイルで、PMTiles という形式で、世界地図をズームの段階ごとの小さな区画（タイル、tile）に分けて1つのファイルに収めている。`ol-pmtiles` の `PMTilesVectorSource` は、表示に必要なタイルの部分だけを、HTTP の Range リクエスト（ファイルの一部だけを要求する）で取得する。`206 Partial Content` は、ファイルの一部を返したという応答である。`/map` で始まるので、ステップ8のプロキシを通ってバックエンドへ転送される。

`url` には、`new URL('/map/world.pmtiles', window.location.origin).href` で、ページのオリジンを付けた完全なURL（`http://127.0.0.1:5173/map/world.pmtiles`）を渡している。

**`ol/Map.js` の import。** ステップ4では「自分のファイルの import には拡張子を付けない」とした。`ol/Map.js` は自分のファイルではなく、`node_modules/ol` に入っている JavaScript のファイル `Map.js` を直接指している。OpenLayers は機能ごとにファイルを分けて提供していて、使うファイルだけを import する。OpenLayers の資料もこの `.js` 付きの書き方を使っているので、それに合わせている。なお、ここで import した `Map` は OpenLayers の地図のクラスで、JavaScript に組み込みの `Map`（キーと値の対応表）を、このファイルの中では隠している。

**`useRef` で DOM の要素を受け取る。** OpenLayers の `Map` は、地図を描く先の DOM 要素を `target` に受け取る。`const target = useRef<HTMLDivElement>(null);` で入れ物を作り、JSX で `<div ref={target} ...>` と書くと、React がその `div` を描いた後に `target.current` に入れる。`useEffect` は描画が画面に反映された後に呼ばれる（ステップ9）ので、その中では `target.current` に要素が入っている。`target.current!` の `!` は、ステップ4と同じく「`null` ではない」と TypeScript に伝える書き方である。

`useRef` の値は、`useState` と違い、書き換えても再描画されない。コンポーネントが呼び直されても同じ入れ物が返るので、描画に関係しない値を覚えておくのにも使う（ステップ14）。

**React が管理しない部品。** `<div ref={target} className="map-target" ... />` の中身は、React ではなく OpenLayers が作る。React はこの `div` の中を描き直さないので、両者がぶつかることはない。地図の作成と破棄は React の描画とは別の「外部との同期」なので、`useEffect` の中で行う。

**後片付け（cleanup）。** `useEffect` に渡した関数が関数を返すと、React はそれを後片付けとして覚え、コンポーネントが画面から消えるときに呼ぶ。ここでは `map.dispose()` で地図を破棄し、OpenLayers が作った DOM とイベントの登録を取り除く。

ステップ9で見たように、`StrictMode` は開発時に、表示した直後にコンポーネントを一度片付けて、もう一度表示する。後片付けがあれば、1つめの地図が破棄されてから2つめの地図が作られるので、`ol-viewport` は1つになる。後片付けを書き忘れると、地図が2つ重なる。`StrictMode` は、このような書き忘れを開発中に見つけるための仕組みである。

**投影法と `fromLonLat`。** 地球は丸いので、平らな画面に描くには投影法が要る。OpenLayers の既定の投影法は Web メルカトル（EPSG:3857）で、座標の単位はメートルである。一方、APIや人が扱う座標は経度・緯度（度）である。`fromLonLat([22, 19])` は、経度22度・緯度19度を Web メルカトルの座標に変換する。経度が先、緯度が後の順に書く。地図の中心をこの点にし、`zoom: 1.8` で世界全体が見える大きさにしている。

**`style` の関数。** 背景地図のタイルには、陸地の多角形（Polygon）と、経緯線などの線（LineString）が入っている。`style` に関数を渡すと、OpenLayers は図形ごとにその関数を呼び、戻り値のスタイルで描く。何も返さなかった図形は描かない。`land` と `referenceLine` は関数の外で一度だけ作り、毎回同じスタイルを使う。

**`wrapX: false`。** 地図を横にずらしたとき、世界地図を左右に繰り返して描かない設定である。

**背景地図を取得できないときの警告。** 地図のデータはバックエンドから取得するので、バックエンドが止まっていると背景地図が描けない。何も出さないと、利用者には地図が壊れたのか読み込み中なのか分からないので、地図の上に MUI の `Alert`（ステップ5の MUI の部品の1つで、警告や通知の枠を描く）を出す。

- `const [tileError, setTileError] = useState(false);`：背景地図の取得に失敗しているかどうかを state にする（ステップ7）。`true` のときだけ、JSX の `{tileError && <Alert ...>}` が警告を描く。
- `tiles.pmtiles_.getHeader().catch(() => setTileError(true));`：地図ファイルの先頭にある情報（ヘッダー）を取得し、失敗したら警告を出す。ページを開いたときにヘッダーを取得できないと、タイルの読み込みが1つも始まらないので、ここで失敗を確かめる。`.catch(関数)` は、Promise が失敗（reject）したときに関数を呼ぶ書き方で、`try` / `catch` の Promise 版である（ステップ9の `.then` の仲間）。`pmtiles_` は `ol-pmtiles` が内部で使っているプロパティで、名前の最後の `_` は「ライブラリーの内部用」を表す OpenLayers の慣習である。ライブラリーを更新すると変わることがあるので、更新したときはこの警告が出るかを確かめ直す。
- `tiles.on('tileloadend', ...)`：タイルを1つ読み終えるたびに呼ばれるイベントのリスナーである。取得に失敗したタイルは、このイベントの直後に `TileState.ERROR`（失敗した状態）に変わる。`setTimeout(関数)` は、渡した関数を、今の処理が終わった後に呼ぶよう予約する。状態が確定してから `event.tile.getState()` で調べ、失敗なら `true`、成功なら `false` にする。成功したタイルが届けば警告は消える。

OpenLayers には、タイルの取得に失敗したことを知らせる `tileloaderror` というイベントもある。しかし、ここで使っている `ol-pmtiles` 2.0.2 は、取得に失敗してもこのイベントを出さない（コードのコメントのとおり）。そのため、上の2か所で確かめている。

**凡例とクレジット。** `style={{ backgroundColor: ... }}` は、JSX でその要素だけに CSS を指定する書き方である。地図の下の「Rendered with MapTiler Desktop」は、背景地図のデータを作ったツールの表記である。地図の出典を画面に示すため、完成形と同じく表示しておく。

### よくあるつまずき

- 地図の区画が空白で、Console に次の警告が並ぶ → 地図を入れる `div` の高さが0になっている。OpenLayers は、入れ物の大きさに合わせて地図を描く。`div` に `className="map-target"` を付けたか、`styles.css` を読み込んでいるかを確認する。

  ```text
  No map visible because the map container's width or height are 0.
  ```

- 地図は出るが、左上の「＋」「−」が地図の外に小さな素のボタンで並び、普段は見えない「⇧」のボタンも出る → `main.tsx` に `import 'ol/ol.css';` を追加していない。
- 地図が出ず、「背景地図を取得できませんでした。」の警告が出る → バックエンドが止まっている。地図のデータもバックエンドから取得している。バックエンドを起動して再読み込みする。
- 警告が出ているとき、Console に `Uncaught (in promise) Error: Bad response code: 502` が赤字で出る → `ol-pmtiles` が内部で出すエラーで、警告の処理を書いても出る。バックエンドを起動すれば出なくなる。
- Elements タブで `ol-viewport` が2つある → `useEffect` の最後の `return () => { map.dispose(); };` を書き忘れている。
- `npm install` の後、地図が表示されない、または画面が古いままになる → 開発サーバーを止めて起動し直す。新しく入れたライブラリーを Vite が読み込み直す。
