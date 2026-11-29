[目次](README.md) ・ [前へ](18-zustand.md) ・ [次へ](20-zod.md)

## ステップ19: 登録フォームを作る

### このステップで学ぶこと

地図で選んだ位置から、名前・カテゴリ・経度・緯度・メモを入力するフォームを開く。フォームの5つの項目は、1つのオブジェクトの state にまとめる。オブジェクトの state は書き換えずに、スプレッド構文（spread syntax、`...`）で新しいオブジェクトを作って渡す（イミュータブルな更新、immutable update）。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| `{ ...current, name: value }` | コピーコンストラクターで複製して1項目だけ変える。`record` なら、1項目だけ違う値で `new` し直す | 元のオブジェクトはそのまま残り、新しいオブジェクトができる |
| イミュータブルな更新 | 不変オブジェクト（`String`、`record`） | React は、state が「別のオブジェクトになったか」で変化を判断する。中身だけ書き換えても、同じオブジェクトなので変化に気付かない |
| `keyof typeof fields` | なし | オブジェクトの型から、プロパティ名の共用体（`'name' \| 'category' \| ...`）を作る |

### 手順

1. `src/places.ts` に、APIに送る入力値の型を追加する。`Coordinates` の前に置く。ステップ20で、Zod のスキーマから作る形に書き換える。

   ```ts
   export type PlaceInput = {
     name: string;
     category: Category;
     longitude: number;
     latitude: number;
     memo: string;
   };
   ```

2. `src/PlaceEditor.tsx` を新しく作る。

   ```tsx
   import { useState, type FormEvent } from 'react';
   import { Button, MenuItem, Paper, Stack, TextField, Typography } from '@mui/material';
   import { categories, categoryLabels, type Category, type Coordinates, type PlaceInput } from './places';

   export type Editor = { mode: 'create'; coordinates?: Coordinates };

   type Props = {
     editor: Editor;
     onClose: () => void;
     onSave: (input: PlaceInput) => void;
   };

   const initialCategory: Category = 'sightseeing';

   export function PlaceEditor({ editor, onClose, onSave }: Props) {
     const coordinates = editor.coordinates;
     const [fields, setFields] = useState({
       name: '',
       category: initialCategory,
       longitude: coordinates?.longitude.toString() ?? '',
       latitude: coordinates?.latitude.toString() ?? '',
       memo: '',
     });

     function change<K extends keyof typeof fields>(name: K, value: (typeof fields)[K]) {
       setFields((current) => ({ ...current, [name]: value }));
     }

     function submit(event: FormEvent) {
       event.preventDefault();
       // 入力中は文字列のまま保持し、送信前にAPIへ渡す数値へ変換する。ステップ20で検証を加える。
       onSave({ ...fields, longitude: Number(fields.longitude), latitude: Number(fields.latitude) });
     }

     return (
       <Paper component="section" variant="outlined" aria-labelledby="editor-title">
         <Stack component="form" onSubmit={submit} noValidate spacing={2} sx={{ p: 2 }}
           onKeyDown={(event) => {
             if (event.key === 'Escape') onClose();
           }}>
           <Typography id="editor-title" variant="h6" component="h2" sx={{ fontWeight: 700 }}>
             場所を登録
           </Typography>
           <TextField label="名前" value={fields.name} onChange={(e) => change('name', e.target.value)}
             required fullWidth autoFocus />
           <TextField label="カテゴリ" name="category" select value={fields.category}
             onChange={(e) => change('category', e.target.value as PlaceInput['category'])} fullWidth>
             {categories.map((category) => <MenuItem key={category} value={category}>{categoryLabels[category]}</MenuItem>)}
           </TextField>
           <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
             <TextField label="経度" value={fields.longitude} onChange={(e) => change('longitude', e.target.value)}
               fullWidth required slotProps={{ htmlInput: { inputMode: 'decimal' } }} />
             <TextField label="緯度" value={fields.latitude} onChange={(e) => change('latitude', e.target.value)}
               fullWidth required slotProps={{ htmlInput: { inputMode: 'decimal' } }} />
           </Stack>
           <TextField label="メモ" value={fields.memo} onChange={(e) => change('memo', e.target.value)}
             fullWidth multiline minRows={3} />
           <Stack direction="row" spacing={1} sx={{ justifyContent: 'flex-end' }}>
             <Button type="button" onClick={onClose}>キャンセル</Button>
             <Button type="submit" variant="contained">保存</Button>
           </Stack>
         </Stack>
       </Paper>
     );
   }
   ```

3. `src/App.tsx` を次のように変える。
   - import に `PlaceEditor` と `PlaceInput` を加える。

     ```tsx
     import { PlaceEditor, type Editor } from './PlaceEditor';
     import { PlaceMap } from './PlaceMap';
     import {
       categories, categoryColors, categoryLabels, errorMessage, getSearchFilters, getSelectedId,
       type Category, type PlaceInput, type PlaceSummary, type SearchFilters,
     } from './places';
     ```

   - `notice` の state の前に、開いているフォームを表す state を追加する。

     ```tsx
       const [editor, setEditor] = useState<Editor>();
     ```

   - `useEffect`（検索結果から外れた選択を外す処理）の後ろに、保存の関数を追加する。

     ```tsx
       function save(input: PlaceInput) {
         // APIへの保存はステップ21で実装する。ここでは入力値をConsoleに出してフォームを閉じる。
         console.log('保存する入力値', input);
         setEditor(undefined);
       }
     ```

   - 「世界地図」の `Paper` の中を次のようにする。フォームを開いている間は説明文を隠し、「場所を追加」を押せなくする。位置選択モードの案内に「座標を入力」ボタンを加え、地図で位置を選んだらフォームを開く。フォームを開いている間は、ピンをクリックしても選択を変えない。

     ```tsx
             <div className="panel-heading map-heading">
               <div>
                 <Typography id="map-title" variant="h6" component="h2" sx={{ fontWeight: 700 }}>世界地図</Typography>
                 {!editor && <Typography variant="body2" color="text.secondary">ピンを選ぶと詳細を表示します</Typography>}
               </div>
               <Button variant="contained" startIcon={<AddRounded />} onClick={() => {
                 setPicking(true);
                 setNotice('');
               }} disabled={picking || Boolean(editor)}>場所を追加</Button>
             </div>
             {picking && (
               <Alert severity="info" className="picking-alert" action={
                 <Button color="inherit" size="small" onClick={() => setPicking(false)}>キャンセル</Button>
               }>地図をクリックして登録位置を決めてください。<Button size="small" onClick={() => {
                 setPicking(false);
                 setEditor({ mode: 'create' });
               }}>座標を入力</Button></Alert>
             )}
             <PlaceMap places={places} selectedId={selectedId} selectedPlace={selectedPlace}
               onSelect={(id) => { if (!editor) select(id); }}
               onPick={(coordinates) => { setPicking(false); setEditor({ mode: 'create', coordinates }); }} />
     ```

   - 右側の通知の後ろにフォームを置き、フォームを開いている間は「場所を探す」と「場所の詳細」の `Paper` を隠す。

     ```tsx
               {editor && <PlaceEditor editor={editor} onClose={() => setEditor(undefined)} onSave={save} />}
               <Paper component="section" variant="outlined" aria-labelledby="list-title" hidden={Boolean(editor)}>
     ```

     ```tsx
               <Paper component="section" variant="outlined" aria-labelledby="detail-title" hidden={Boolean(editor)}>
     ```

### 実行して確認する

1. `http://127.0.0.1:5173/` で「場所を追加」を押し、地図の台湾のあたりをクリックする。右側が「場所を登録」のフォームに変わり、経度と緯度に、クリックした位置の値が入る。カテゴリは「観光」が選ばれている。
2. 名前に「テスト」と入力し、Enter を押す（または「保存」を押す）。フォームが閉じて、一覧と詳細が戻る。開発者ツールの Console に、次のようなオブジェクトが出力される（経度と緯度はクリックした位置で変わり、表示の細部はブラウザーによって異なる）。経度と緯度は、引用符の付いた文字列ではなく数値になっている。

   ```text
   保存する入力値 {name: 'テスト', category: 'sightseeing', longitude: 120.7387, latitude: 28.685768, memo: ''}
   ```

3. もう一度「場所を追加」を押し、案内の「座標を入力」を押す。経度と緯度が空のフォームが開く。
4. フォームの中で Escape キーを押すか、「キャンセル」を押すと、何もせずにフォームが閉じる。
5. フォームを開いている間に地図のピンをクリックしても、選択は変わらない。
6. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

この時点では、名前が空でも、経度に文字を入れても、そのまま保存できてしまう。入力の検証はステップ20で加える。

### コードの解説

**オブジェクトの state。** フォームの5つの項目を、`useState` を5回呼ぶ代わりに、1つのオブジェクト `fields` にまとめた。項目が多いフォームでは、まとめておくと、送信のときにそのまま使える。

**スプレッド構文で新しいオブジェクトを作る。** `change` 関数は、1つの項目だけを変える。

```tsx
setFields((current) => ({ ...current, [name]: value }));
```

- `{ ...current }` は、`current` のプロパティをすべて写した新しいオブジェクトを作る。
- その後ろの `[name]: value` は、プロパティ名を変数 `name` の値にして上書きする（計算されたプロパティ名、computed property name）。
- `setFields` に、値ではなく関数 `(current) => ...` を渡している。React は、その時点の最新の state を `current` に入れて呼ぶ。続けて何度も更新しても、前の更新を取りこぼさない。

`fields.name = value; setFields(fields);` のように、今のオブジェクトの中身を書き換えて渡すと、画面は変わらない。`fields` は `const` だが、`const` は再代入を禁止するだけなので、中身の書き換えはコンパイルエラーにならない（ステップ6）。React は、新しい state が前の state と同じオブジェクトかどうか（参照が同じか）で変化を判断する。同じオブジェクトを渡すと「変化なし」とみなし、再描画しない。Java の `record` のように、state は作ったら変えないものとして扱い、変えるときは新しいオブジェクトを作る。

**`change` の型。** `change<K extends keyof typeof fields>(name: K, value: (typeof fields)[K])` は、ジェネリクスの関数である。

- `typeof fields` は、変数 `fields` の型（`{ name: string; category: Category; ... }`）である。
- `keyof` は、その型のプロパティ名の共用体 `'name' | 'category' | 'longitude' | 'latitude' | 'memo'` である。
- `(typeof fields)[K]` は、プロパティ `K` の型である。

`change('name', ...)` には文字列、`change('category', ...)` には `Category` を渡すよう、TypeScript が検査する。

**入力中は文字列、送信時に数値。** 経度と緯度の入力欄には、入力途中の「-」や「12.」のような、数値にならない文字列も入る。入力中は文字列のまま `fields` に持ち、`submit` で `Number(...)` で数値に変換して `onSave` に渡す。`Number('')` は `0`、`Number('abc')` は `NaN`（数値でないことを表す値）になるので、そのまま送ると誤ったデータになる。ステップ20で、変換の前に検証する。

**`Editor` の型。** `Editor = { mode: 'create'; coordinates?: Coordinates }` は、開いているフォームの種類と、初期値の座標を表す。`coordinates?` の `?` は、省略できるプロパティである。「座標を入力」から開いたときは座標がない。`mode` は、今は `'create'`（登録）しかないが、ステップ22で `'edit'`（編集）を加える。`App` は `editor` が `undefined` ならフォームを閉じ、値があれば開く。

**フォームは `App` が開閉し、入力値は `PlaceEditor` が持つ。** `App` は、フォームを開くか（`editor`）と、保存したときの処理（`save`）だけを持つ。入力中の値は `PlaceEditor` の state にある。フォームを閉じると `PlaceEditor` が画面から消えるので、その state も捨てられる。次に開くと、`useState` の初期値から作り直される。

**その他の書き方。**

- `noValidate`：ブラウザーが `required` などの属性で行う入力チェックを止める。ステップ20で、自分で検証してメッセージを出す。
- `onKeyDown` で Escape キーを受け取り、`onClose()` でフォームを閉じる。
- `autoFocus`：フォームを開いたときに、名前の入力欄にカーソルを置く。
- `inputMode: 'decimal'`：スマートフォンで、数字と小数点のキーボードを出す。
- `hidden={Boolean(editor)}`：HTML の `hidden` 属性で、フォームを開いている間だけ「場所を探す」と「場所の詳細」を隠す。`Boolean(editor)` は、`editor` があれば `true` になる。消さずに隠すので、検索フォームの入力中の値は残る。
- `e.target.value as PlaceInput['category']`：選択式の入力欄の値は文字列なので、`as` でカテゴリの型として扱う。`PlaceInput['category']` は、`PlaceInput` の `category` プロパティの型（`Category`）である。

### よくあるつまずき

- 名前を入力しても、入力欄に文字が出ない → `change` の中で `fields` を直接書き換えている。`setFields((current) => ({ ...current, [name]: value }))` と、新しいオブジェクトを渡す。
- 地図をクリックしても、フォームの経度と緯度が空になる → 「場所を追加」を押してから地図をクリックしたかを確認する。`App.tsx` の `onPick` で `setEditor({ mode: 'create', coordinates })` と座標を渡しているかも確認する。
- Console の出力で、経度と緯度が `'120.7387'` のように引用符付き（文字列）になる → `submit` で `Number(...)` に変換していない。
