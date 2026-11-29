[目次](README.md) ・ [前へ](20-zod.md) ・ [次へ](22-update.md)

## ステップ21: 場所を登録する

### このステップで学ぶこと

フォームの入力値を `POST /api/places` で保存する。データを変更するリクエストは、TanStack Query のミューテーション（mutation）で送る。保存した後は、キャッシュに残っている一覧が古くなるので、`invalidateQueries` で無効にして取り直す。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| `useMutation` / `mutateAsync` | サービスの更新メソッドの呼び出し | 取得（query）と違い、自動では実行されない。呼んだときに1回だけリクエストを送る |
| `invalidateQueries` | キャッシュの破棄（`@CacheEvict`） | 破棄したキーのうち、画面で使っているものはすぐに取り直す |
| `try` / `catch` と `await` | `try` / `catch` と `future.get()` | `await` した Promise が reject されると、その位置で例外が投げられる |

### 手順

1. `src/api/use-places.ts` を次の内容に置き換える。登録の関数をまとめた `usePlaceMutations` を追加する。

   ```ts
   import { useQueryClient } from '@tanstack/react-query';
   import type { PlaceInput, SearchFilters } from '../places';
   import {
     getListPlacesQueryKey,
     useCreatePlace,
     useGetPlace,
     useListPlaces,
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

     // パラメーターなしのキーで、検索条件ごとの一覧キャッシュをすべて再取得対象にする。
     const invalidateLists = () => client.invalidateQueries({ queryKey: getListPlacesQueryKey() });

     return {
       async create(body: PlaceInput) {
         const response = await create.mutateAsync({ data: body });
         await invalidateLists();
         return response.data;
       },
     };
   }
   ```

2. `src/PlaceEditor.tsx` を次の内容に置き換える。ステップ20からの変更は次のとおりである。
   - `onSave` の型を、Promise を返す関数にする。
   - 保存中かどうか（`saving`）と、サーバーのエラー（`serverError`）の state を追加する。
   - `submit` を `async` にし、`onSave` を `await` して、失敗したらエラーを表示する。
   - 保存中は、入力欄とボタンを押せなくする。

   ```tsx
   import { useState, type FormEvent } from 'react';
   import { Alert, Button, MenuItem, Paper, Stack, TextField, Typography } from '@mui/material';
   import { categories, categoryLabels, errorMessage, placeInputSchema, type Category, type Coordinates, type PlaceInput } from './places';

   export type Editor = { mode: 'create'; coordinates?: Coordinates };

   type Props = {
     editor: Editor;
     onClose: () => void;
     onSave: (input: PlaceInput) => Promise<void>;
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
             場所を登録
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
   - import に `usePlaceMutations` を加える。

     ```tsx
     import { usePlace, usePlaceMutations, usePlaces } from './api/use-places';
     ```

   - `detail` の行の後ろで、ミューテーションを用意する。

     ```tsx
       const mutations = usePlaceMutations();
     ```

   - `save` 関数を、APIに保存する形に変える。

     ```tsx
       async function save(input: PlaceInput) {
         if (editor?.mode === 'create') {
           const place = await mutations.create(input);
           select(place.id);
           setNotice('場所を登録しました。');
         }
         setEditor(undefined);
       }
     ```

> **Hey API版の場合**
>
> **生成物の使い方。** Hey API は、`useMutation` に渡すオプション（`createPlaceMutation()`）と、一覧のキーを作る関数（`listPlacesQueryKey()`）を生成する。リクエストの本文は `body` で渡し、`mutateAsync` は作成された場所（本文）をそのまま返す。手順1の `src/api/use-places.ts` は次のとおり。
>
> ```ts
> import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
> import type { PlaceInput, SearchFilters } from '../places';
> import {
>   createPlaceMutation,
>   getPlaceOptions,
>   listPlacesOptions,
>   listPlacesQueryKey,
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
>   };
> }
> ```
>
> **キャッシュの扱い。** 一覧のキャッシュを無効にする考え方は Orval版と同じである。`listPlacesQueryKey()` を引数なしで呼んで、検索条件ごとの一覧をまとめて無効にする。

### 実行して確認する

1. `http://127.0.0.1:5173/` でキーワード「台北」を検索する。一覧は「台北の夜市」の1件になる。
2. 「場所を追加」を押し、地図の台湾のあたりをクリックする。名前に「台北101」と入力して「保存」を押す。
3. フォームが閉じ、右上に「場所を登録しました。」が出る。一覧は「台北の夜市」「台北101」の2件になり、「台北101」が選ばれて詳細に表示される。URLには `place=4` が加わる（IDはバックエンドが決めるので、登録した回数によって変わる）。
4. Network タブで、`places` への `POST` のリクエスト（ステータス `201 Created`）の後に、一覧の `places?q=台北`（アドレスでは `%E5%8F%B0...`）と、詳細の `places/4` の `GET` が送られていることを確認する。
5. 保存に失敗したときの表示を確かめる。もう一度「場所を追加」からフォームを開き、名前を入力する。保存の前にバックエンドを Ctrl+C で止めてから「保存」を押す。フォームの上に「サーバーとの通信に失敗しました（HTTP 502）。」が出て、フォームは閉じず、入力した値も残る。バックエンドを起動し直して、もう一度「保存」を押すと登録できる。

   > **Hey API版の場合**
   >
   > **エラーの扱い。** ステップ11の Hey API版の `errorMessage` を使うので、表示は「サーバーに接続できませんでした。」になる。

6. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

登録したデータは、バックエンドのフォルダーの `places.sqlite` に保存される。バックエンドを止めて `places.sqlite` を消してから起動し直すと、最初の3件に戻る。

### コードの解説

**クエリとミューテーション。** TanStack Query は、データを読む操作（クエリ、query）と、変更する操作（ミューテーション、mutation）を分けて扱う。`useQuery` は、画面に表示されると自動で取得し、キャッシュする。`useMutation` は、呼んだときにだけリクエストを送り、結果をキャッシュしない。Orval は、`POST /api/places` から `useCreatePlace` というミューテーションのフックを生成している。

**メソッドの省略記法。** `return { async create(body: PlaceInput) { ... } }` は、`create` という名前の関数をプロパティに持つオブジェクトを返す。`{ create: async (body: PlaceInput) => { ... } }` とほぼ同じ書き方である。関数の中の `create.mutateAsync` の `create` は、このメソッド自身ではなく、外側で `const create = useCreatePlace();` と宣言したミューテーションを指す。名前は同じだが、再帰呼び出しではない。

**`mutateAsync`。** `create.mutateAsync({ data: body })` はリクエストを送り、Promise を返す。成功すると、Orval の生成関数の戻り値 `{ data, status, headers }`（ステップ11）になるので、`response.data` で作成された場所を取り出す。失敗すると reject され、`await` の位置で例外が投げられる。

**保存の後に一覧を取り直す。** 一覧はキャッシュに残っているので、そのままでは、登録した場所が一覧にもピンにも出ない。`client.invalidateQueries({ queryKey })` は、指定したキーのキャッシュを「古い」とし、そのキーを使っている画面があれば取り直す。`useQueryClient()` は、`main.tsx` で `QueryClientProvider` に渡した `queryClient` を返すフックである。

ここでは、`getListPlacesQueryKey()` を引数なしで呼んでいる。生成した関数は、条件があれば `['/api/places', { q: '台北' }]`、なければ `['/api/places']` というキーを作る。`invalidateQueries` は、指定したキーで始まるキーをすべて対象にする（前方一致）。`['/api/places']` を指定すると、どの検索条件の一覧もまとめて無効になる。「台北」で検索中に登録しても、条件なしの一覧のキャッシュも古いことに変わりはないからである。

`await invalidateLists()` で、取り直しが終わるまで待ってから `create` を終える。`App` の `save` が `select(place.id)` を呼ぶときには、新しい一覧に登録した場所が入っている。

**`save` は Promise を返す。** `App` の `save` を `async` にしたので、戻り値は `Promise<void>` になる。`PlaceEditor` の `onSave` の型も `(input: PlaceInput) => Promise<void>` に変えた。`PlaceEditor` は `await onSave(...)` で保存が終わるのを待ち、失敗したら `catch` でエラーを表示する。成功したときは `App` が `setEditor(undefined)` でフォームを閉じるので、`PlaceEditor` の中では何もしない。

**エラーの表示。** `catch (error)` の `error` は、Orval の生成関数が投げた `Error` である。ステップ11の `errorMessage` で、本文の `message` かステータスからメッセージを作る。バックエンドが入力を不正と判断した場合は、400の本文の `message` が表示される。画面の検証（ステップ20）とサーバーの検証は同じ規則なので、普段の操作では400にはならない。

**二重送信を防ぐ。** 保存のリクエストが終わるまでの間に「保存」をもう一度押すと、同じ場所が2回登録されてしまう。`saving` が `true` の間は、`submit` の先頭で `return` し、ボタンと入力欄を `disabled` にして押せなくしている。ボタンの文字も「保存中…」に変える。失敗したときは `setSaving(false)` で戻し、入力を直して再送できるようにする。Escape キーでの閉じる操作も、保存中は受け付けない。

**`editor?.mode === 'create'`。** `editor` が `undefined` のときは `undefined === 'create'` で `false` になる。ステップ22で、編集（`'edit'`）の分岐を加える。

### よくあるつまずき

- 「場所を登録しました。」と出るのに、一覧に登録した場所が出ず、選択もすぐに外れる → `create` の中で `await invalidateLists()` を呼んでいない。一覧のキャッシュが古いままなので、登録した場所が一覧にない。ステップ17の effect が「検索結果から外れた」と判断して、選択を外している。
- 保存に失敗しても、エラーが表示されずにフォームが閉じる → `App` の `save` で `mutations.create(input)` を `await` していない。`await` しないと、失敗を待たずに `setEditor(undefined)` に進む。
- 登録した場所を消したい → 削除はステップ23で作る。それまでは、バックエンドを止めて `places.sqlite` を消し、起動し直すと最初の3件に戻る。
