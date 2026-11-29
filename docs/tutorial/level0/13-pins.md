[目次](README.md) ・ [前へ](12-map.md) ・ [次へ](14-pin-click.md)

## ステップ13: 一覧の場所を地図のピンにする

### このステップで学ぶこと

`App` が持つ一覧と選択中のIDを props で地図に渡し、ピンとして描く。地図は React の外の部品なので、props が変わっても自動では描き直されない。`useEffect` の依存配列に props を書き、値が変わるたびにピンを描き直して、React の状態と地図を同期させる。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| 依存配列 `[pins, props.places, props.selectedId]` | オブザーバーパターン（`PropertyChangeListener`） | 変更を通知するのではなく、描画のたびに React が前回の値と比べ、変わっていれば effect を呼び直す |
| `useState(() => new VectorSource(...))` | フィールドの遅延初期化 | 最初の描画のときだけ関数を呼んで値を作り、以降は同じオブジェクトを返す |

### 手順

1. `src/PlaceMap.tsx` の import を次のようにする。ピン（点の図形）を描くための部品と、カテゴリの色を追加する。

   ```tsx
   import Alert from '@mui/material/Alert';
   import Feature from 'ol/Feature.js';
   import Map from 'ol/Map.js';
   import TileState from 'ol/TileState.js';
   import View from 'ol/View.js';
   import Point from 'ol/geom/Point.js';
   import VectorLayer from 'ol/layer/Vector.js';
   import VectorTileLayer from 'ol/layer/VectorTile.js';
   import { fromLonLat } from 'ol/proj.js';
   import VectorSource from 'ol/source/Vector.js';
   import { Circle, Fill, Stroke, Style } from 'ol/style.js';
   import { PMTilesVectorSource } from 'ol-pmtiles';
   import { useEffect, useRef, useState } from 'react';
   import { categoryColors, type PlaceSummary } from './places';
   ```

2. `PlaceMap` 関数を、次のように変える。props の型を決め、ピンを入れるデータソースを作り、地図にピンのレイヤーを加え、ピンを描く `useEffect` を追加する。ステップ12の背景地図の警告の処理はそのまま残す。`return` の JSX は変えない。

   ```tsx
   type Props = {
     places: PlaceSummary[];
     selectedId: number | undefined;
   };

   export function PlaceMap(props: Props) {
     const target = useRef<HTMLDivElement>(null);
     const [pins] = useState(() => new VectorSource<Feature<Point>>({ wrapX: false }));
     const [tileError, setTileError] = useState(false);

     useEffect(() => {
       const tiles = new PMTilesVectorSource({
         url: new URL('/map/world.pmtiles', window.location.origin).href,
         wrapX: false,
       });
       const pinLayer = new VectorLayer({ source: pins });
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
           pinLayer,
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
     }, [pins]);

     useEffect(() => {
       pins.clear();
       pins.addFeatures(props.places.map((place) => {
         const pin = new Feature(new Point(fromLonLat([place.longitude, place.latitude])));
         pin.setId(place.id);
         const selected = place.id === props.selectedId;
         pin.setStyle(new Style({
           zIndex: selected ? 1 : 0,
           image: new Circle({
             radius: selected ? 10 : 7,
             fill: new Fill({ color: categoryColors[place.category] }),
             stroke: new Stroke({ color: selected ? '#17372c' : '#ffffff', width: selected ? 3 : 2 }),
           }),
         }));
         return pin;
       }));
     }, [pins, props.places, props.selectedId]);
   ```

3. `src/App.tsx` で、`PlaceMap` に一覧と選択中のIDを渡す。

   ```tsx
             <PlaceMap places={places} selectedId={selectedId} />
   ```

### 実行して確認する

1. `http://127.0.0.1:5173/` を開く。ベルリン付近に緑系の2つのピン（観光と自然）、台北付近に赤茶色のピン（食事）が表示される。ベルリンの2つは近いので、重なって見える。地図を拡大すると分かれる。
2. 一覧で「台北の夜市」をクリックする。台北のピンが大きくなり、濃い緑の縁取りが付く。別の場所を選ぶと、そちらのピンが大きくなる。
3. 詳細の「×」で選択を外すと、すべてのピンが元の大きさに戻る。
4. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

### コードの解説

**ピンの描き方。** OpenLayers では、地図に描く図形を Feature（地物）と呼ぶ。`new Feature(new Point(座標))` で点の地物を作り、`VectorSource`（地物の入れ物）に入れる。`VectorLayer` は、`VectorSource` の地物を地図に重ねて描くレイヤーである。`layers` の配列では後ろのレイヤーほど上に描かれるので、`pinLayer` を背景地図の後ろに置いている。`pin.setId(place.id)` は、ステップ14でクリックされたピンから場所のIDを知るために使う。

**依存配列で同期する。** 2つめの `useEffect` は、依存配列に `props.places` と `props.selectedId` を書いている。React は描画のたびに依存配列の値を前回と比べ、どれかが変わっていれば effect を呼び直す。一覧が届いたとき、または選択が変わったときに、ピンを全部消して（`pins.clear()`）描き直す。地図そのものは作り直さない。

依存配列は「effect の中で使っている、描画のたびに変わりうる値」をすべて書く。`props.selectedId` を書き忘れると、選択を変えても effect が呼ばれず、ピンの大きさが変わらない。

**ステップ10の `emptyPlaces` はここで効く。** `App` の `list.data ?? emptyPlaces` は、取得前は毎回同じ `emptyPlaces` を返す。`?? []` と書くと描画のたびに新しい配列になり、中身が空のままでも `props.places` が「変わった」と判断され、そのたびにピンを描き直すことになる。

**`useState` でデータソースを1つだけ作る。** `pins` は、地図を作る effect とピンを描く effect の両方で使う。コンポーネントの関数の中で `const pins = new VectorSource()` と書くと、描画のたびに新しい入れ物ができてしまい、地図に登録した入れ物とピンを入れる入れ物が別物になる。`useState(() => new VectorSource(...))` と関数を渡すと、React は最初の描画のときだけその関数を呼び、以降は同じオブジェクトを返す。セッターは使わないので、`const [pins] = ...` と1つめだけを受け取っている。

ステップ12の `useRef` も、描画をまたいで同じ値を保つ。しかし `useRef(new VectorSource())` と書くと、引数の `new VectorSource()` は描画のたびに実行され、2回目以降に作ったものは使われずに捨てられる。`useState` に関数を渡す書き方なら、最初の1回しか作らない。

`pins` は変わらないので、地図を作る effect の依存配列 `[pins]` は、実質的には「最初に一度だけ」である。effect の中で使っている値なので、依存配列に書いておく。

**選択中のピンを目立たせる。** 選択中のピンは、半径を7から10に、縁取りを白から濃い緑にし、`zIndex: 1` で他のピンより上に描く。ベルリンのように近くにピンがあっても、選んだピンが隠れない。

### よくあるつまずき

- 一覧で選んでもピンの大きさが変わらない → ピンを描く `useEffect` の依存配列に `props.selectedId` を書き忘れている。
- ピンが1つも表示されない → `layers` の配列に `pinLayer` を加えたか、`App.tsx` で `places={places}` を渡したかを確認する。どちらも正しい場合は、開発サーバーを止めて起動し直し、ブラウザーを再読み込みする。ステップ12で OpenLayers を入れた直後は、Vite が読み込んだライブラリーを最適化し直していて、古い状態が残ることがある。
- `npx tsc --noEmit` が `App.tsx` で次のエラーを出す → `PlaceMap.tsx` で、関数の引数 `props: Props` を書き忘れている。props を受け取らないコンポーネントに `places` を渡したことになる。

  ```text
  error TS2322: Type '{ places: PlaceSummary[]; selectedId: number | undefined; }' is not assignable to type 'IntrinsicAttributes'.
    Property 'places' does not exist on type 'IntrinsicAttributes'.
  ```

- ベルリンのピンがアラビア半島の南に出て、台北のピンが見えない → `fromLonLat([place.latitude, place.longitude])` と、緯度と経度を逆に書いている。経度が先である。
