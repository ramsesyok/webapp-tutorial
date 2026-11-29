[目次](README.md) ・ [前へ](13-pins.md) ・ [次へ](15-url-state.md)

## ステップ14: ピンをクリックして場所を選ぶ

### このステップで学ぶこと

子のコンポーネントから親に「何かが起きた」と知らせるには、親が関数を props で渡し、子がそれを呼ぶ（コールバック props）。地図のクリックのように、一度だけ登録するイベントリスナーから props の関数を呼ぶときは、登録した時点の古い関数を呼び続けないよう、`useRef` に最新の関数を入れておく。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| `onSelect: (id: number) => void` | リスナーのインターフェース（`interface SelectListener { void onSelect(int id); }`） | インターフェースを宣言せず、関数の型をそのまま props の型に書く |
| クロージャー（closure） | ラムダ式が外側の実質的 final な変数を捕まえる | JavaScript の関数も外側の変数を捕まえる。描画のたびに新しい変数ができるので、古い描画で作った関数は古い値を見続ける |
| `actions.current` | リスナーが参照するフィールドを、後から差し替える | `useRef` の入れ物の中身を書き換えても再描画されない |

### 手順

1. `src/PlaceMap.tsx` を次の内容に置き換える。ステップ13からの変更は次の4つである。
   - props に `selectedPlace` と `onSelect` を追加する。
   - `actions` と `mapRef` の2つの `useRef` を作り、最新の `onSelect` を `actions` に入れる effect を追加する。
   - 地図を作る effect で、`singleclick` のリスナーを登録する。
   - 選択中の場所へ地図を動かす effect を追加する。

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

   const land = new Style({
     fill: new Fill({ color: '#eef0dd' }),
     stroke: new Stroke({ color: '#9ba88e', width: 0.85 }),
   });
   const referenceLine = new Style({
     stroke: new Stroke({ color: '#a6b7ac', width: 0.65, lineDash: [4, 5] }),
   });

   type Props = {
     places: PlaceSummary[];
     selectedId: number | undefined;
     selectedPlace: PlaceSummary | undefined;
     onSelect: (id: number) => void;
   };

   export function PlaceMap(props: Props) {
     const target = useRef<HTMLDivElement>(null);
     const actions = useRef({ onSelect: props.onSelect });
     const mapRef = useRef<Map | null>(null);
     const [pins] = useState(() => new VectorSource<Feature<Point>>({ wrapX: false }));
     const [tileError, setTileError] = useState(false);

     useEffect(() => {
       actions.current = { onSelect: props.onSelect };
     }, [props.onSelect]);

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
       mapRef.current = map;
       // ol-pmtiles 2.0.2は背景地図を取得できなくてもtileloaderrorイベントを出さないため、次の2か所で確かめる。
       // 起動時に地図ファイルのヘッダーを取得できないと、タイルの読み込みが始まらない。
       tiles.pmtiles_.getHeader().catch(() => setTileError(true));
       // 取得に失敗したタイルは、tileloadendを出した直後にERROR状態へ変わる。状態が確定してから確かめる。
       tiles.on('tileloadend', (event) => {
         setTimeout(() => setTileError(event.tile.getState() === TileState.ERROR));
       });

       map.on('singleclick', (event) => {
         const id = map.forEachFeatureAtPixel(event.pixel, (feature) => feature.getId(), {
           layerFilter: (layer) => layer === pinLayer,
           hitTolerance: 5,
         });
         if (typeof id === 'number') actions.current.onSelect(id);
       });
       return () => {
         mapRef.current = null;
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

     const longitude = props.selectedPlace?.longitude;
     const latitude = props.selectedPlace?.latitude;
     useEffect(() => {
       if (longitude === undefined || latitude === undefined) return;
       mapRef.current?.getView().animate({
         center: fromLonLat([longitude, latitude]),
         duration: 250,
       });
     }, [longitude, latitude]);

     return (
       <div className="map-shell">
         <div ref={target} className="map-target" aria-label="世界地図" tabIndex={0} />
         {tileError && <Alert severity="warning" className="map-warning">背景地図を取得できませんでした。</Alert>}
       </div>
     );
   }
   ```

2. `src/App.tsx` で、`PlaceMap` に選択中の場所と、ピンが選ばれたときの関数を渡す。

   ```tsx
             <PlaceMap places={places} selectedId={selectedId} selectedPlace={selectedPlace}
               onSelect={(id) => setSelectedId(id)} />
   ```

### 実行して確認する

1. `http://127.0.0.1:5173/` を開き、台北のピンをクリックする。ピンが大きくなり、一覧で「台北の夜市」が選択され、詳細に「台北の夜市」が表示される。地図は、台北が中心に来るように動く。
2. 一覧で「ブランデンブルク門」をクリックする。地図がベルリンへ動く。
3. 地図の何もないところをクリックしても、選択は変わらない。
4. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

### コードの解説

**コールバック props。** `PlaceMap` は、どの場所が選ばれているかを自分では持たない。選択は `App` の state である。ピンがクリックされたら、`PlaceMap` は props で受け取った `onSelect(id)` を呼んで `App` に知らせ、`App` が `setSelectedId(id)` で state を変える。state が変わると `App` が再描画され、新しい `selectedId` が `PlaceMap` に渡り、ステップ13の effect がピンを描き直す。データは親から子へ props で流れ、出来事は子から親へ関数呼び出しで伝わる。

`onSelect: (id: number) => void` は、「数値を1つ受け取り、何も返さない関数」という型である。Java ならリスナーのインターフェースを宣言するところを、関数の型として直接書く。

**クリックされたピンを探す。** `map.on('singleclick', ...)` は、地図がクリックされたときのリスナーを登録する。`singleclick` は、ダブルクリック（拡大）と区別するため、少し待ってから呼ばれる。`map.forEachFeatureAtPixel(event.pixel, ...)` は、クリックした画面上の位置にある地物を順に調べ、関数が値を返したらそれを結果にする。ここでは地物のID（ステップ13の `pin.setId(place.id)`）を返す。

- `layerFilter: (layer) => layer === pinLayer`：ピンのレイヤーだけを調べる。背景地図の陸地などは対象にしない。
- `hitTolerance: 5`：クリックした位置から5ピクセルまでずれても当たりにする。小さなピンを押しやすくする。
- 何もないところをクリックすると `id` は `undefined` になる。`typeof id === 'number'` のときだけ `onSelect` を呼ぶ。

**古い関数を呼び続ける問題。** `singleclick` のリスナーは、地図を作る effect の中で一度だけ登録する（依存配列は `[pins]`）。もしリスナーの中で `props.onSelect(id)` と書くと、その `props` は最初の描画のときの `props` である。JavaScript の関数は、作られたときの外側の変数を捕まえる（クロージャー）。`App` は描画のたびに `(id) => setSelectedId(id)` という新しい関数を作って渡すが、リスナーが見ているのは最初の関数のままになる。

今の `App` の `onSelect` は `setSelectedId` を呼ぶだけで、`setSelectedId` は描画のたびに同じ関数なので、古い関数を呼んでも結果は変わらない。ステップ15で、`onSelect` が「今のURLの状態」を使うようになると、古い関数では古い状態を使ってしまう。地図を作り直せば新しい関数を登録できるが、地図を作り直すと表示位置や拡大率が初期状態に戻ってしまう。

**`actions` に最新の関数を入れる。** そこで、`useRef` の入れ物 `actions` を作り、`onSelect` が変わるたびに effect で `actions.current` を書き換える。リスナーは `actions.current.onSelect(id)` と、呼ぶ時点で入れ物の中身を読むので、いつも最新の関数を呼ぶ。`useRef` の中身を書き換えても再描画は起きないので、描画とは関係のない値の置き場所として使える。

**`mapRef` で地図を他の effect から使う。** 地図のオブジェクトは、地図を作る effect の中のローカル変数 `map` である。選択した場所へ地図を動かす effect からも使えるよう、`mapRef.current = map` で入れ物に入れておく。後片付けでは `mapRef.current = null` に戻し、破棄した地図を使わないようにする。`mapRef.current?.getView()` の `?.` は、地図がない（`null`）ときは何もしない書き方である。

**地図を動かす effect。** `getView().animate({ center, duration: 250 })` は、地図の中心を250ミリ秒かけて動かす。依存配列には、`props.selectedPlace` そのものではなく、取り出した経度と緯度を書いている。オブジェクトは参照で比べるので、一覧を取り直すと、同じ場所でも別のオブジェクトになる（ステップ10の `emptyPlaces` と同じ理由）。数値で比べれば、座標が変わったときだけ地図が動く。選択を外したとき（`undefined`）は、何もせずに `return` する。

### よくあるつまずき

- ピンをクリックしても何も起きない → ステップ13の `pin.setId(place.id)` が抜けていると、`forEachFeatureAtPixel` が数値のIDを返せない。また、`singleclick` はダブルクリックと区別するために少し遅れて呼ばれるので、クリックの直後に詳細が変わらなくても、一呼吸待って確認する。
- 地図のリスナーの中で `props.onSelect(id)` と直接書いた → 今は動くが、ステップ15で選択を変えたときに古い状態が使われる。`actions.current.onSelect(id)` と書く。
- 一覧で選んでも地図が動かない → `App.tsx` で `selectedPlace={selectedPlace}` を渡したか、`mapRef.current = map;` を書いたかを確認する。
