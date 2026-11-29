[目次](README.md) ・ [前へ](17-detail.md) ・ [次へ](19-editor-form.md)

## ステップ18: 地図で登録位置を選ぶモードを作る

### このステップで学ぶこと

「場所を追加」を押すと、地図のクリックでピンを選ぶ代わりに、クリックした位置の経度・緯度を受け取るモード（位置選択モード）にする。このモードは `App` と `PlaceMap` の両方が使い、地図のクリックのリスナーからも読む。このような、複数のコンポーネントが共有する一時的な画面の状態を、Zustand のストア（store）に置く。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| Zustand のストア | アプリケーション全体で共有するモデル（シングルトン） | `create` で作ったストアを、どのコンポーネントからもフックで読める。値が変わると、それを読んでいるコンポーネントだけが再描画される |
| `useMapStore((state) => state.picking)` | モデルの getter と変更通知の購読 | 関数で選んだ値が変わったときだけ再描画される |
| `useMapStore.getState()` | シングルトンの getter を直接呼ぶ | フックではないので、React の外（地図のリスナーなど）からも、いつでも最新の値を読める |
| `toLonLat` | 座標の逆変換 | ステップ12の `fromLonLat` の逆。地図の座標から経度・緯度に戻す |

### 手順

1. 開発サーバーを止め、Zustand を入れる。

   ```powershell
   npm install -E zustand@5.1.0
   ```

2. `src/map-store.ts` を新しく作る。

   ```ts
   import { create } from 'zustand';

   type MapState = {
     picking: boolean;
     setPicking: (value: boolean) => void;
   };

   // 選択ID・適用済み検索条件は共有URLから読む。Zustandは一時的な地図操作に使う。
   export const useMapStore = create<MapState>((set) => ({
     picking: false,
     setPicking: (picking) => set({ picking }),
   }));
   ```

3. `src/places.ts` に、経度・緯度の組の型を追加する。`SearchFilters` の前に置く。

   ```ts
   export type Coordinates = { longitude: number; latitude: number };
   ```

4. `src/PlaceMap.tsx` を次のように変える。
   - import で、`toLonLat`、`useMapStore`、`Coordinates` を読み込む。

     ```tsx
     import { fromLonLat, toLonLat } from 'ol/proj.js';
     ```

     ```tsx
     import { useMapStore } from './map-store';
     import { categoryColors, type Coordinates, type PlaceSummary } from './places';
     ```

   - props に `onPick` を追加し、`actions` にも入れる。ストアから `picking` を読む。

     ```tsx
     type Props = {
       places: PlaceSummary[];
       selectedId: number | undefined;
       selectedPlace: PlaceSummary | undefined;
       onSelect: (id: number) => void;
       onPick: (coordinates: Coordinates) => void;
     };

     export function PlaceMap(props: Props) {
       const target = useRef<HTMLDivElement>(null);
       const actions = useRef({ onSelect: props.onSelect, onPick: props.onPick });
       const mapRef = useRef<Map | null>(null);
       const [pins] = useState(() => new VectorSource<Feature<Point>>({ wrapX: false }));
       const [tileError, setTileError] = useState(false);
       const picking = useMapStore((state) => state.picking);

       useEffect(() => {
         actions.current = { onSelect: props.onSelect, onPick: props.onPick };
       }, [props.onSelect, props.onPick]);
     ```

   - `singleclick` のリスナーの先頭に、位置選択モードのときの処理を追加する。

     ```tsx
         map.on('singleclick', (event) => {
           if (useMapStore.getState().picking) {
             const [longitude, latitude] = toLonLat(event.coordinate);
             actions.current.onPick({
               longitude: Number(longitude.toFixed(6)),
               latitude: Number(latitude.toFixed(6)),
             });
             return;
           }
     ```

   - `return` の外側の `div` に、位置選択モードのときだけ `is-picking` のクラスを付ける。

     ```tsx
         <div className={picking ? 'map-shell is-picking' : 'map-shell'}>
     ```

5. `src/App.tsx` を次のように変える。
   - import に、追加のアイコンとストアを加える。

     ```tsx
     import AddRounded from '@mui/icons-material/AddRounded';
     ```

     ```tsx
     import { useMapStore } from './map-store';
     ```

   - `selectedPlace` の行の後ろで、ストアの値と関数を読み、通知のメッセージの state を作る。

     ```tsx
       const picking = useMapStore((state) => state.picking);
       const setPicking = useMapStore((state) => state.setPicking);
       const [notice, setNotice] = useState('');
     ```

   - 「世界地図」の見出しの `div` の中、説明文の `div` の後ろに「場所を追加」ボタンを置く。見出しの `div` の後ろに、位置選択モードの案内を置く。`PlaceMap` に `onPick` を渡す。

     ```tsx
             <div className="panel-heading map-heading">
               <div>
                 <Typography id="map-title" variant="h6" component="h2" sx={{ fontWeight: 700 }}>世界地図</Typography>
                 <Typography variant="body2" color="text.secondary">ピンを選ぶと詳細を表示します</Typography>
               </div>
               <Button variant="contained" startIcon={<AddRounded />} onClick={() => {
                 setPicking(true);
                 setNotice('');
               }} disabled={picking}>場所を追加</Button>
             </div>
             {picking && (
               <Alert severity="info" className="picking-alert" action={
                 <Button color="inherit" size="small" onClick={() => setPicking(false)}>キャンセル</Button>
               }>地図をクリックして登録位置を決めてください。</Alert>
             )}
             <PlaceMap places={places} selectedId={selectedId} selectedPlace={selectedPlace}
               onSelect={(id) => select(id)}
               onPick={(coordinates) => {
                 // 登録フォームはステップ19で作る。ここでは選んだ座標を通知に表示する。
                 setPicking(false);
                 setNotice(`経度 ${coordinates.longitude}、緯度 ${coordinates.latitude} を選びました。`);
               }} />
     ```

   - `<div className="side-panel">` の直後に、通知を表示する。

     ```tsx
             <div className="side-panel">
               {notice && <Alert severity="success" onClose={() => setNotice('')}>{notice}</Alert>}
     ```

### 実行して確認する

1. `npm run dev` で起動し、`http://127.0.0.1:5173/` を開く。「世界地図」の見出しの右に「場所を追加」ボタンが出る。
2. 「場所を追加」を押す。地図の上に「地図をクリックして登録位置を決めてください。」と「キャンセル」が表示され、「場所を追加」ボタンは押せなくなる。地図の上でマウスカーソルが十字になる。
3. 地図の台湾のあたりをクリックする。案内が消え、右上に「経度 120.7387、緯度 24.815876 を選びました。」のような通知が出る（数値はクリックした位置で変わる）。ピンの上をクリックしても、位置選択モードでは場所は選ばれず、URLも変わらない。
4. 通知の「×」で通知が消える。もう一度「場所を追加」を押してから「キャンセル」を押すと、何もせずに元に戻る。
5. 位置選択モードでないときに台湾のピンをクリックすると、これまでどおり「台北の夜市」が選ばれる。
6. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

### コードの解説

**どこに状態を置くか。** ここまでで、状態の置き場所が3つになった。

| 置き場所 | 例 | 向いているもの |
|---|---|---|
| URL（ステップ15） | 選択中の場所、検索条件 | 共有・再読み込み・「戻る」で復元したい状態 |
| TanStack Query のキャッシュ（ステップ10） | 一覧、詳細 | サーバーが持っているデータ |
| コンポーネントの state（ステップ7） | 検索フォームの入力中の値、通知 | 1つのコンポーネントの中で完結する一時的な状態 |

位置選択モードは、URLに残す必要はない一時的な状態だが、`App`（ボタンと案内の表示）と `PlaceMap`（カーソルとクリックの処理）の両方が使う。`App` の state にして props で渡すこともできるが、地図のクリックのリスナーは一度だけ登録するので、ステップ14の `actions` と同じく、最新の値を読む工夫が要る。Zustand のストアに置くと、どちらの問題も解ける。`map-store.ts` のコメントのとおり、選択や検索条件はURLから読み、Zustand は一時的な地図の操作にだけ使う。

**ストアの作り方。** `create<MapState>((set) => ({ ... }))` は、`picking` という値と、それを変える `setPicking` 関数を持つストアを作り、それを読むフック `useMapStore` を返す。`set({ picking })` は、ストアの `picking` を新しい値にする。`{ picking }` は `{ picking: picking }` の省略形である。ストアはモジュールの中で一度だけ作られ、どのコンポーネントから読んでも同じものになる。

**フックで読む。** `useMapStore((state) => state.picking)` は、ストアから `picking` だけを取り出す。`picking` が変わると、これを呼んでいるコンポーネントが再描画される。`setPicking` も同じ方法で取り出している。

**React の外から読む。** 地図の `singleclick` のリスナーは、地図を作る effect の中で一度だけ登録した関数である。その中で `picking` の変数を使うと、登録した時点の値（`false`）のまま変わらない（ステップ14のクロージャーの問題）。`useMapStore.getState().picking` は、呼んだ時点のストアの値を直接読むので、いつでも最新の値になる。`getState` はフックではないので、リスナーの中から呼んでよい。

**`toLonLat`。** `event.coordinate` は、クリックした位置の Web メルカトルの座標（メートル）である。`toLonLat` で経度・緯度に戻す。`toFixed(6)` で小数点以下6桁（約10センチメートル）に丸めた文字列にし、`Number` で数値に戻している。末尾の0は数値にすると消えるので、`120.738700` は `120.7387` と表示される。

**位置選択モードの終わらせ方。** 位置を選んだとき、「キャンセル」を押したときに `setPicking(false)` でモードを終える。モードの間は `disabled={picking}` で「場所を追加」を押せなくしている。

**`is-picking` のクラス。** `styles.css` には、ステップ4の時点で `.is-picking .ol-viewport { cursor: crosshair; }` が入っている。`picking` のときだけ外側の `div` にこのクラスを付けて、地図の上のカーソルを十字にする。

**`onClose` を渡した `Alert`。** MUI の `Alert` に `onClose` を渡すと、右に「×」のボタンが付き、押すとその関数が呼ばれる。

### よくあるつまずき

- 「場所を追加」を押した後に地図をクリックしても、通知が出ず、ピンの選択になる → リスナーの中で、ストアの値を `useMapStore.getState().picking` で読んでいるかを確認する。コンポーネントで読んだ `picking` の変数をリスナーの中で使うと、地図を作った時点の `false` のままになる。
- カーソルが十字にならない → `PlaceMap` の外側の `div` の `className` を、`picking` によって切り替えているかを確認する。
