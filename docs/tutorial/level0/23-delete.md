[目次](README.md) ・ [前へ](22-update.md) ・ [次へ](24-share-url.md)

## ステップ23: 確認してから場所を削除する

### このステップで学ぶこと

削除は取り消せないので、確認のダイアログを出してから `DELETE /api/places/{placeId}` を呼ぶ。削除中の表示、失敗したときのエラー表示、成功・失敗のどちらでも行う後始末を、`try` / `catch` / `finally` で書く。削除した場所の古い詳細がキャッシュに残らないよう、詳細のクエリには `gcTime: 0` を指定し、選択を外したらすぐにキャッシュから消す。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| `try` / `catch` / `finally` と `await` | `try` / `catch` / `finally` | 構文は同じ。`await` した Promise の失敗も `catch` で受けられる |
| `gcTime` | キャッシュの有効期限（Caffeine の `expireAfterAccess` など） | 画面のどこからも使われなくなったキャッシュを、消すまでに残しておく時間。既定は5分で、`0` なら使われなくなった時点で消す |
| MUI の `Dialog` | `JOptionPane.showConfirmDialog` | 呼び出した場所で結果を待つのではなく、表示するかどうかを state で決める。ボタンの処理は関数で渡す |

### 手順

1. `src/api/use-places.ts` を次の内容に置き換える。削除の関数を追加し、`usePlace` に `gcTime: 0` を加える。

   ```ts
   import { useQueryClient } from '@tanstack/react-query';
   import type { PlaceInput, SearchFilters } from '../places';
   import {
     getGetPlaceQueryKey,
     getListPlacesQueryKey,
     useCreatePlace,
     useDeletePlace,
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
       query: {
         enabled: id !== undefined,
         select: (response) => response.data,
         // 選択を外した場所の詳細は、すぐにキャッシュから消す（gcTimeの既定値は5分）。
         // 削除した場所のURLへブラウザーの「戻る」で移ったとき、古い詳細を表示せずに取得し直し、見つからないことを表示するため。
         gcTime: 0,
       },
     });
   }

   export function usePlaceMutations() {
     const client = useQueryClient();
     const create = useCreatePlace();
     const update = useUpdatePlace();
     const remove = useDeletePlace();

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
       async remove(id: number) {
         await remove.mutateAsync({ placeId: id });
         // 削除した場所の詳細キャッシュは、ここでは消さない。まだ選択中なので、消すとTanStack Queryが詳細を再取得して404になる。
         // 呼び出し側が選択を外すと、usePlaceのgcTime: 0によってキャッシュから消える。
         await invalidateLists();
       },
     };
   }
   ```

2. `src/App.tsx` を次のように変える。
   - `@mui/material` の import に、ダイアログの部品を加える。

     ```tsx
     import {
       Alert, Button, Chip, CircularProgress, Dialog, DialogActions, DialogContent, DialogContentText,
       DialogTitle, IconButton, List, ListItemButton, ListItemText, MenuItem, Paper, Stack, TextField,
       Typography,
     } from '@mui/material';
     ```

   - `editor` の state の後ろに、削除の確認中の場所、削除中かどうか、削除のエラーの state を追加する。ステップ22で import した `Place` を、ここで使う。

     ```tsx
       const [toDelete, setToDelete] = useState<Place>();
       const [deleting, setDeleting] = useState(false);
       const [deleteError, setDeleteError] = useState('');
     ```

   - `save` 関数の後ろに、削除の関数を追加する。

     ```tsx
       async function remove() {
         if (deleting || !toDelete) return;
         setDeleting(true);
         setDeleteError('');
         try {
           await mutations.remove(toDelete.id);
           select(undefined);
           setToDelete(undefined);
           setNotice('場所を削除しました。');
         } catch (error) {
           setDeleteError(errorMessage(error));
         } finally {
           setDeleting(false);
         }
       }
     ```

   - 詳細の「編集」ボタンの後ろに、「削除」ボタンを置く。

     ```tsx
                       <Button size="small" color="error" onClick={() => { setDeleteError(''); setToDelete(detail.data); }}>削除</Button>
     ```

   - `</main>` の後ろ、最後の `</>` の前に、確認のダイアログを置く。

     ```tsx
         </main>

         {toDelete && (
           <Dialog open onClose={deleting ? undefined : () => setToDelete(undefined)} aria-labelledby="delete-title">
             <DialogTitle id="delete-title">場所を削除</DialogTitle>
             <DialogContent>
               <DialogContentText>「{toDelete.name}」を削除しますか？</DialogContentText>
               {deleteError && <Alert sx={{ mt: 2 }} severity="error">{deleteError}</Alert>}
             </DialogContent>
             <DialogActions>
               <Button onClick={() => setToDelete(undefined)} disabled={deleting}>キャンセル</Button>
               <Button onClick={remove} color="error" variant="contained" disabled={deleting}>
                 {deleting ? '削除中…' : '削除する'}
               </Button>
             </DialogActions>
           </Dialog>
         )}
       </>
     ```

> **Hey API版の場合**
>
> **生成物の使い方。** 削除のオプションは `deletePlaceMutation()` で、パスのパラメーターを `path` で渡す。手順1の `src/api/use-places.ts` は次のとおりで、Hey API版の完成形と同じ内容になる。
>
> ```ts
> import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
> import type { PlaceInput, SearchFilters } from '../places';
> import {
>   createPlaceMutation,
>   deletePlaceMutation,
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
>     // 選択を外した場所の詳細は、すぐにキャッシュから消す（gcTimeの既定値は5分）。
>     // 削除した場所のURLへブラウザーの「戻る」で移ったとき、古い詳細を表示せずに取得し直し、見つからないことを表示するため。
>     gcTime: 0,
>   });
> }
>
> export function usePlaceMutations() {
>   const client = useQueryClient();
>   const create = useMutation(createPlaceMutation());
>   const update = useMutation(updatePlaceMutation());
>   const remove = useMutation(deletePlaceMutation());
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
>     async remove(id: number) {
>       await remove.mutateAsync({ path: { placeId: id } });
>       // 削除した場所の詳細キャッシュは、ここでは消さない。まだ選択中なので、消すとTanStack Queryが詳細を再取得して404になる。
>       // 呼び出し側が選択を外すと、usePlaceのgcTime: 0によってキャッシュから消える。
>       await invalidateLists();
>     },
>   };
> }
> ```

### 実行して確認する

1. `http://127.0.0.1:5173/` で「ベルリン動物園」を選び、詳細の「削除」を押す。「場所を削除」のダイアログが開き、「「ベルリン動物園」を削除しますか？」と表示される。
2. 「キャンセル」を押すと、何もせずに閉じる。ダイアログの外側をクリックしても閉じる。
3. もう一度「削除」を押し、「削除する」を押す。ダイアログが閉じ、「場所を削除しました。」が出て、選択が外れ、一覧とピンから「ベルリン動物園」が消える。
4. Network タブで、`places/2` への `DELETE`（ステータス `204 No Content`）の後に、一覧の `places` の `GET` だけが送られていることを確認する。削除した場所の詳細（`places/2`）は取得し直さない。
5. ブラウザーの「戻る」を押す。URLが `?place=2` に戻り、詳細に「指定した場所が見つかりません。」と表示される。Network タブでは、`places/2` の `GET` が `404 Not Found` になっている。
6. 削除に失敗したときの表示を確かめる。「台北の夜市」を選んで「削除」を押し、ダイアログを開いたままバックエンドを止める。「削除する」を押すと、ダイアログの中に「サーバーとの通信に失敗しました（HTTP 502）。」が出て、ダイアログは閉じない。「キャンセル」で閉じ、バックエンドを起動し直す。

   > **Hey API版の場合**
   >
   > **エラーの扱い。** ダイアログの中の表示は「サーバーに接続できませんでした。」になる（ステップ11の Hey API版の `errorMessage`）。

7. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

確かめ終わったら、バックエンドを止めて `places.sqlite` を消し、起動し直して、最初の3件に戻しておく。ステップ24以降の確認は、最初の3件がある前提で書いている。

### コードの解説

**確認のダイアログは state で開く。** Java の `JOptionPane.showConfirmDialog` は、呼んだ場所でユーザーの選択を待つ。React では、「削除」ボタンで `toDelete` の state に場所を入れるだけである。`toDelete` があると再描画でダイアログが描かれ、なければ描かれない。「削除する」は `remove` を、「キャンセル」は `setToDelete(undefined)` を呼ぶ。ダイアログに出す名前も、`toDelete` から読む。

**`try` / `catch` / `finally`。** `remove` は、削除の成功と失敗で後始末を分けている。

- 成功したら、選択を外し（`select(undefined)`）、ダイアログを閉じ、通知を出す。
- 失敗したら、`catch` でエラーのメッセージをダイアログの中に出す。ダイアログは閉じないので、もう一度「削除する」を押して再試行するか、「キャンセル」で閉じるかを選べる。
- どちらの場合も、`finally` で `setDeleting(false)` に戻す。

ステップ21のフォームでは、成功したらフォームごと消えるので、失敗したときだけ `setSaving(false)` に戻していた。ここではダイアログを閉じる処理と、削除中の表示を戻す処理を分け、`finally` に書いている。

**削除中は閉じられないようにする。** `onClose` は、ダイアログの外側のクリックや Escape キーで呼ばれる。削除中は `onClose={undefined}` にして、リクエストの途中で閉じられないようにしている。ボタンも `disabled={deleting}` にし、二重に送らないようにする（ステップ21と同じ考え方）。

**削除の後は一覧だけを取り直す。** `mutations.remove` は、削除が成功したら `await invalidateLists()` で一覧を取り直す（ステップ21と同じ）。削除した場所の詳細のキャッシュには、ここでは手を付けない。この時点では、画面はまだ削除した場所を選んでいる。詳細のキャッシュを消したり無効にしたりすると、TanStack Query は表示中の詳細を取り直そうとして、存在しない場所に `GET` を送り、404になる。

**選択を外したら、詳細のキャッシュを消す（`gcTime: 0`）。** TanStack Query は、画面のどこからも使われなくなったキャッシュを、すぐには消さず、既定で5分間残しておく。同じ場所をもう一度選んだときに、取得を待たずに表示するためである。この残しておく時間が `gcTime`（gc は garbage collection の略）である。`usePlace` では `gcTime: 0` を指定しているので、選択を外して詳細が使われなくなると、すぐにキャッシュから消える。

削除の後、`App` の `remove` が `select(undefined)` で選択を外すと、削除した場所の詳細のキャッシュも消える。そのため、「戻る」で `?place=2` に戻ったときは、詳細を取り直して404になり、手順5のとおり「指定した場所が見つかりません。」と表示される。古い詳細がキャッシュに残っていると、それが「存在する場所」として使われ、ステップ17の「検索結果から外れた選択を外す」effect によって、何の説明もなく選択が外れてしまう。

更新（ステップ22）では、場所が存在し続けるので、詳細のキャッシュを `invalidateQueries` で取り直した。削除では、取り直すデータがもうないので、使われなくなった時点で消えるようにしている。

**`Dialog` を `toDelete &&` で囲む理由。** MUI の `Dialog` は `open` の props で開閉できるが、ここでは `toDelete` があるときだけ描いている。ダイアログの中で `toDelete.name` を使うので、`toDelete` が `undefined` のときに描かないようにすると、型の絞り込みで `toDelete` を `Place` として扱える。

### よくあるつまずき

- 削除しても一覧とピンから消えない → `mutations.remove` で `await invalidateLists()` を呼んでいるか確認する。
- 削除に失敗したのに「削除中…」のままになり、ボタンが押せなくなる → `finally` で `setDeleting(false)` を呼んでいない。
- 削除した後に「戻る」を押すと、「指定した場所が見つかりません。」が出ずに、何も表示されないまま選択が外れる → `usePlace` に `gcTime: 0` を書いていない。削除した場所の古い詳細がキャッシュに残っている。
- 「削除」を押してもダイアログが出ない → `</main>` の後ろにダイアログを置いたか、`toDelete && (...)` の条件と、ボタンの `setToDelete(detail.data)` を確認する。
