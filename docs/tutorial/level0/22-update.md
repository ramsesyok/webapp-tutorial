[目次](README.md) ・ [前へ](21-create.md) ・ [次へ](23-delete.md)

## ステップ22: 場所を編集する

### このステップで学ぶこと

登録フォームを、既存の場所の編集にも使う。フォームが「登録」なのか「編集」なのかを、`mode` というプロパティで区別する共用体の型で表す。この型を判別可能な共用体（discriminated union）と呼ぶ。`mode` を調べると、TypeScript がその場合にだけあるプロパティ（編集のときの `place`）を使えるようにする。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| 判別可能な共用体 | `sealed interface Editor permits Create, Edit` と `record` | クラスを作らず、`mode` の値が違うオブジェクトの型を `\|` で並べる |
| `if (editor.mode === 'edit')` で絞り込む | `if (editor instanceof Edit e)`（パターンマッチング） | 型を調べるのではなく、`mode` の文字列を比べる。比べた後のブロックでは、`editor` が編集の型として扱われる |

### 手順

1. `src/api/use-places.ts` を次の内容に置き換える。更新の関数を追加する。

   ```ts
   import { useQueryClient } from '@tanstack/react-query';
   import type { PlaceInput, SearchFilters } from '../places';
   import {
     getGetPlaceQueryKey,
     getListPlacesQueryKey,
     useCreatePlace,
     useGetPlace,
     useListPlaces,
     useUpdatePlace,
   } from './generated/places';

   // Orvalが生成したフックを呼ぶ。HTTPレスポンスから画面で使う本文を取り出す。
   export function usePlaces(filters: SearchFilters) {
     return useListPlaces(filters, { query: { select: (response) => response.data } });
   }

   export function usePlace(id: number | undefined) {
     return useGetPlace(id ?? 0, {
       query: { enabled: id !== undefined, select: (response) => response.data },
     });
   }

   export function usePlaceMutations() {
     const client = useQueryClient();
     const create = useCreatePlace();
     const update = useUpdatePlace();

     // パラメーターなしのキーで、検索条件ごとの一覧キャッシュをすべて再取得対象にする。
     const invalidateLists = () => client.invalidateQueries({ queryKey: getListPlacesQueryKey() });

     return {
       async create(body: PlaceInput) {
         const response = await create.mutateAsync({ data: body });
         await invalidateLists();
         return response.data;
       },
       async update(id: number, body: PlaceInput) {
         const response = await update.mutateAsync({ placeId: id, data: body });
         await Promise.all([
           invalidateLists(),
           client.invalidateQueries({ queryKey: getGetPlaceQueryKey(id), exact: true }),
         ]);
         return response.data;
       },
     };
   }
   ```

2. `src/PlaceEditor.tsx` を次の内容に置き換える。ステップ21からの変更は次のとおりである。
   - `Editor` の型に、編集の場合 `{ mode: 'edit'; place: Place }` を加える。
   - 編集のときは、場所の今の値をフォームの初期値にする。
   - 見出しを、編集のときは「場所を編集」にする。

   ```tsx
   import { useState, type FormEvent } from 'react';
   import { Alert, Button, MenuItem, Paper, Stack, TextField, Typography } from '@mui/material';
   import { categories, categoryLabels, errorMessage, placeInputSchema, type Coordinates, type Place, type PlaceInput } from './places';

   export type Editor = { mode: 'create'; coordinates?: Coordinates } | { mode: 'edit'; place: Place };

   type Props = {
     editor: Editor;
     onClose: () => void;
     onSave: (input: PlaceInput) => Promise<void>;
   };

   export function PlaceEditor({ editor, onClose, onSave }: Props) {
     const place = editor.mode === 'edit' ? editor.place : undefined;
     const coordinates = editor.mode === 'create' ? editor.coordinates : place;
     const [fields, setFields] = useState({
       name: place?.name ?? '',
       category: place?.category ?? 'sightseeing',
       longitude: coordinates?.longitude.toString() ?? '',
       latitude: coordinates?.latitude.toString() ?? '',
       memo: place?.memo ?? '',
     });
     const [errors, setErrors] = useState<Partial<Record<keyof PlaceInput, string>>>({});
     const [serverError, setServerError] = useState('');
     const [saving, setSaving] = useState(false);

     function change<K extends keyof typeof fields>(name: K, value: (typeof fields)[K]) {
       setFields((current) => ({ ...current, [name]: value }));
       setErrors((current) => ({ ...current, [name]: undefined }));
     }

     async function submit(event: FormEvent) {
       event.preventDefault();
       if (saving) return;
       setServerError('');
       // 入力中は文字列のまま保持し、送信前にAPIへ渡す数値へ変換する。
       const result = placeInputSchema.safeParse({
         ...fields,
         longitude: fields.longitude.trim() === '' ? NaN : Number(fields.longitude),
         latitude: fields.latitude.trim() === '' ? NaN : Number(fields.latitude),
       });
       if (!result.success) {
         const fieldErrors = result.error.flatten().fieldErrors;
         setErrors({
           name: fieldErrors.name?.[0],
           category: fieldErrors.category?.[0],
           longitude: fieldErrors.longitude?.[0],
           latitude: fieldErrors.latitude?.[0],
           memo: fieldErrors.memo?.[0],
         });
         return;
       }
       setSaving(true);
       try {
         await onSave(result.data);
       } catch (error) {
         // レベル0の400応答はエラー全体のmessageを返す。
         setServerError(errorMessage(error));
         setSaving(false);
       }
     }

     return (
       <Paper component="section" variant="outlined" aria-labelledby="editor-title">
         <Stack component="form" onSubmit={submit} noValidate spacing={2} sx={{ p: 2 }}
           onKeyDown={(event) => {
             if (event.key === 'Escape' && !saving) onClose();
           }}>
           <Typography id="editor-title" variant="h6" component="h2" sx={{ fontWeight: 700 }}>
             {place ? '場所を編集' : '場所を登録'}
           </Typography>
           {serverError && <Alert severity="error">{serverError}</Alert>}
           <TextField label="名前" value={fields.name} onChange={(e) => change('name', e.target.value)}
             error={Boolean(errors.name)} helperText={errors.name} required fullWidth autoFocus disabled={saving} />
           <TextField label="カテゴリ" name="category" select value={fields.category}
             onChange={(e) => change('category', e.target.value as PlaceInput['category'])}
             error={Boolean(errors.category)} helperText={errors.category} fullWidth disabled={saving}>
             {categories.map((category) => <MenuItem key={category} value={category}>{categoryLabels[category]}</MenuItem>)}
           </TextField>
           <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
             <TextField label="経度" value={fields.longitude} onChange={(e) => change('longitude', e.target.value)}
               error={Boolean(errors.longitude)} helperText={errors.longitude} fullWidth required disabled={saving}
               slotProps={{ htmlInput: { inputMode: 'decimal' } }} />
             <TextField label="緯度" value={fields.latitude} onChange={(e) => change('latitude', e.target.value)}
               error={Boolean(errors.latitude)} helperText={errors.latitude} fullWidth required disabled={saving}
               slotProps={{ htmlInput: { inputMode: 'decimal' } }} />
           </Stack>
           <TextField label="メモ" value={fields.memo} onChange={(e) => change('memo', e.target.value)}
             error={Boolean(errors.memo)} helperText={errors.memo} fullWidth multiline minRows={3} disabled={saving} />
           <Stack direction="row" spacing={1} sx={{ justifyContent: 'flex-end' }}>
             <Button type="button" onClick={onClose} disabled={saving}>キャンセル</Button>
             <Button type="submit" variant="contained" disabled={saving}>{saving ? '保存中…' : '保存'}</Button>
           </Stack>
         </Stack>
       </Paper>
     );
   }
   ```

3. `src/App.tsx` を次のように変える。
   - `./places` の import に `type Place` を加える。

     ```tsx
       type Category, type Place, type PlaceInput, type PlaceSummary, type SearchFilters,
     ```

   - `save` 関数に、編集の分岐を加える。

     ```tsx
       async function save(input: PlaceInput) {
         if (editor?.mode === 'create') {
           const place = await mutations.create(input);
           select(place.id);
           setNotice('場所を登録しました。');
         } else if (editor?.mode === 'edit') {
           await mutations.update(editor.place.id, input);
           setNotice('場所を更新しました。');
         }
         setEditor(undefined);
       }
     ```

   - 詳細のメモの下に「編集」ボタンを置く。

     ```tsx
                     <Typography className="place-memo" variant="body2">{detail.data.memo || 'メモはありません。'}</Typography>
                     <Stack direction="row" spacing={1} useFlexGap sx={{ flexWrap: 'wrap' }}>
                       <Button size="small" variant="outlined" onClick={() => {
                         setPicking(false);
                         setNotice('');
                         setEditor({ mode: 'edit', place: detail.data });
                       }}>編集</Button>
                     </Stack>
     ```

   この時点では、`App.tsx` の `Place` の import はまだ使っていない。ステップ23で使う。

> **Hey API版の場合**
>
> **生成物の使い方。** 更新のオプションは `updatePlaceMutation()` で、パスのパラメーターを `path`、本文を `body` で渡す。詳細のキーは `getPlaceQueryKey({ path: { placeId: id } })` で作る。手順1の `src/api/use-places.ts` は次のとおり。
>
> ```ts
> import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
> import type { PlaceInput, SearchFilters } from '../places';
> import {
>   createPlaceMutation,
>   getPlaceOptions,
>   getPlaceQueryKey,
>   listPlacesOptions,
>   listPlacesQueryKey,
>   updatePlaceMutation,
> } from './generated/@tanstack/react-query.gen';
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
>
> export function usePlaceMutations() {
>   const client = useQueryClient();
>   const create = useMutation(createPlaceMutation());
>   const update = useMutation(updatePlaceMutation());
>
>   // パラメーターなしのキーで、検索条件ごとの一覧キャッシュをすべて再取得対象にする。
>   const invalidateLists = () => client.invalidateQueries({ queryKey: listPlacesQueryKey() });
>
>   return {
>     async create(body: PlaceInput) {
>       const place = await create.mutateAsync({ body });
>       await invalidateLists();
>       return place;
>     },
>     async update(id: number, body: PlaceInput) {
>       const place = await update.mutateAsync({ path: { placeId: id }, body });
>       await Promise.all([
>         invalidateLists(),
>         client.invalidateQueries({ queryKey: getPlaceQueryKey({ path: { placeId: id } }), exact: true }),
>       ]);
>       return place;
>     },
>   };
> }
> ```

### 実行して確認する

1. `http://127.0.0.1:5173/` で「ベルリン動物園」を選ぶ。詳細のメモの下に「編集」ボタンが出る。
2. 「編集」を押す。右側が「場所を編集」のフォームになり、名前・カテゴリ・経度・緯度・メモに、今の値が入っている。
3. メモを「パンダを見たい」に変えて「保存」を押す。フォームが閉じ、「場所を更新しました。」が出て、詳細のメモが「パンダを見たい」になる。
4. Network タブで、`places/2` への `PUT`（ステータス `200`）の後に、一覧の `places` と詳細の `places/2` の `GET` が送られていることを確認する。
5. 保存する前に場所が消えていた場合の表示を確かめる。「台北の夜市」を選んで「編集」を押し、フォームを開いたままにする。ステップ1の Swagger UI（`http://127.0.0.1:8080/swagger/`）で `DELETE /places/{placeId}` を開き、「Try it out」で `placeId` に `3` を入れて「Execute」を押す。`204` が返って削除される。画面に戻ってフォームの「保存」を押すと、フォームの上に「指定した場所が見つかりません。」が出る。「キャンセル」でフォームを閉じる。
6. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

確かめ終わったら、手順5で消した「台北の夜市」を戻しておく。バックエンドを Ctrl+C で止めて、配布フォルダーの `places.sqlite` を消し、起動し直すと、最初の3件に戻る。ステップ23の確認は、最初の3件がある前提で書いている。

### コードの解説

**判別可能な共用体。** `Editor` の型は、2つのオブジェクトの型の共用体である。

```ts
export type Editor = { mode: 'create'; coordinates?: Coordinates } | { mode: 'edit'; place: Place };
```

どちらにも `mode` があり、値がそれぞれ `'create'` と `'edit'` に決まっている。このように、共通のプロパティの値で区別できる共用体を、判別可能な共用体と呼ぶ。`editor.mode === 'edit'` を調べると、TypeScript は、その先で `editor` を `{ mode: 'edit'; place: Place }` として扱い、`editor.place` を使えるようにする（型の絞り込み）。`mode` を調べずに `editor.place` と書くと、登録の場合には `place` がないので、コンパイルエラーになる。

Java の `sealed` インターフェースと `record` で書くと、`Create` と `Edit` のクラスを作り、`instanceof` で分けるところである。TypeScript では、クラスを作らず、オブジェクトの形と `mode` の値だけで同じことを表せる。

**登録と編集で初期値を変える。**

```tsx
const place = editor.mode === 'edit' ? editor.place : undefined;
const coordinates = editor.mode === 'create' ? editor.coordinates : place;
```

- 編集なら `place` に場所が入り、登録なら `undefined` になる。
- 座標は、登録なら地図で選んだ座標（`editor.coordinates`）、編集なら場所の座標を使う。`Place` は `longitude` と `latitude` を持つので、`Coordinates` の代わりに使える（ステップ6の構造的型付け）。
- `place?.name ?? ''` は、`place` があれば名前、なければ空文字になる。`?.` はステップ11、`??` はステップ8で見た書き方である。

**更新したら、一覧と詳細の両方を取り直す。** 名前・カテゴリ・座標を変えると一覧とピンが、メモを変えると詳細が古くなる。`update` は、一覧（ステップ21と同じ前方一致）と、その場所の詳細のキャッシュを無効にする。

- `getGetPlaceQueryKey(id)` は、詳細のキー（`['/api/places/2']` のような配列）を作る。
- `exact: true` は、前方一致ではなく、キーが完全に一致するものだけを対象にする指定である。
- `Promise.all([...])` は、複数の Promise を同時に進め、すべてが終わるのを待つ。Java の `CompletableFuture.allOf` に近い。一覧と詳細の取り直しを、順番ではなく同時に行う。

**`save` の分岐。** `save` は、`editor.mode` で登録と編集を分ける。編集では、選択中の場所はすでにURLに入っているので、`select` は呼ばない。`editor?.mode === 'edit'` の後ろでは、`editor.place.id` を使える。

**「編集」ボタン。** `setEditor({ mode: 'edit', place: detail.data })` で、詳細のAPIで取得した場所（メモを含む）をフォームに渡す。一覧の `PlaceSummary` にはメモがないので、詳細の `detail.data` を使う。`setPicking(false)` で、位置選択モードの途中なら終わらせる。

**保存の前に消された場合。** 手順5では、フォームを開いている間に、別の操作（ここでは Swagger UI）で場所を消した。`PUT /api/places/3` は404を返し、本文の `message` がステップ11の `errorMessage` を通ってフォームに表示される。業務アプリでは、複数の人が同じデータを同時に編集することがある。このような競合を検出する方法（楽観的排他制御）は、レベル4で扱う。

### よくあるつまずき

- `npx tsc --noEmit` が次のエラーを出す → `mode` を調べずに `editor.place` を使っている。`editor.mode === 'edit'` を調べてから使う。

  ```text
  error TS2339: Property 'place' does not exist on type 'Editor'.
    Property 'place' does not exist on type '{ mode: "create"; coordinates?: Coordinates | undefined; }'.
  ```

- 保存すると「場所を更新しました。」と出るのに、詳細のメモが古いままになる → `update` で詳細のキャッシュを無効にしていない。`client.invalidateQueries({ queryKey: getGetPlaceQueryKey(id), exact: true })` を加える。
