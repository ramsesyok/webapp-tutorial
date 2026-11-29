[目次](README.md) ・ [前へ](19-editor-form.md) ・ [次へ](21-create.md)

## ステップ20: Zodで入力を検証する

### このステップで学ぶこと

TypeScript の型は実行時に消える（ステップ6）ので、ユーザーの入力やURLの値が型どおりかは、実行時に検査する必要がある。Zod でスキーマ（schema、値の形と規則）を書き、`safeParse` で検証する。型はスキーマから作り、型と検証の規則を1か所にまとめる。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| Zod のスキーマ | Bean Validation（`@NotBlank`、`@Size`、`@DecimalMin`） | アノテーションではなく、メソッドチェーンで規則を書いたオブジェクト。実行時に値を検査する |
| `z.infer<typeof schema>` | なし | スキーマから TypeScript の型を作る。型と検証の規則が食い違わない |
| `safeParse` | `Validator.validate()` | 例外を投げず、成功なら `{ success: true, data }`、失敗なら `{ success: false, error }` を返す |

### 手順

1. 開発サーバーを止め、Zod を入れる。

   ```powershell
   npm install -E zod@4.6.7
   ```

2. `src/places.ts` を次の内容に置き換える。手書きの型を、Zod のスキーマから作る形に書き換える。

   ```ts
   import { z } from 'zod';
   import type { Error as ApiError } from './api/generated/places';

   const categorySchema = z.enum(['sightseeing', 'nature', 'food']);
   export type Category = z.infer<typeof categorySchema>;
   export const categories = categorySchema.options;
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

   const latitudeLimit = 85.051129;
   export const placeInputSchema = z.object({
     name: z.string().trim().min(1, '名前を入力してください').max(80, '80文字以内で入力してください'),
     category: categorySchema,
     longitude: z.number({ error: '経度を数値で入力してください' }).min(-180, '経度は −180〜180 の範囲です').max(180, '経度は −180〜180 の範囲です'),
     latitude: z.number({ error: '緯度を数値で入力してください' }).min(-latitudeLimit, '緯度は −85.051129〜85.051129 の範囲です').max(latitudeLimit, '緯度は −85.051129〜85.051129 の範囲です'),
     memo: z.string().max(500, '500文字以内で入力してください'),
   });

   export type PlaceInput = z.infer<typeof placeInputSchema>;
   export type Place = PlaceInput & { id: number };
   export type PlaceSummary = Omit<Place, 'memo'>;
   export type SearchFilters = { q?: string; category?: Category };
   export type Coordinates = Pick<PlaceInput, 'longitude' | 'latitude'>;

   export function getSearchFilters(params: URLSearchParams): SearchFilters {
     const category = categorySchema.safeParse(params.get('category'));
     return {
       q: params.get('q')?.trim() || undefined,
       category: category.success ? category.data : undefined,
     };
   }

   export function getSelectedId(params: URLSearchParams) {
     const rawValue = params.get('place');
     if (!rawValue || !/^[1-9]\d*$/.test(rawValue)) return undefined;
     const id = Number(rawValue);
     return id <= 2147483647 ? id : undefined;
   }

   // Orvalの生成関数は非2xxの応答でErrorを投げ、本文をinfo、HTTPステータスをstatusに入れる。
   // 本文のない応答ではinfoが空のオブジェクトになるため、messageは省略可能として扱う。
   type OrvalHttpError = Error & { info?: Partial<ApiError>; status?: number };

   export function errorMessage(error: unknown) {
     if (!(error instanceof Error)) return 'サーバーに接続できませんでした。';
     const { info, status } = error as OrvalHttpError;
     // レベル0のAPIは、400と404の本文のmessageに理由を入れて返す。
     if (typeof info?.message === 'string') return info.message;
     // 本文のない応答（バックエンド停止中にViteのプロキシが返す502など）は、ステータスを示す。
     if (status !== undefined) return `サーバーとの通信に失敗しました（HTTP ${status}）。`;
     // fetch自体が失敗した場合は、ブラウザーが設定したmessageを示す。
     return error.message || 'サーバーに接続できませんでした。';
   }
   ```

   > **Hey API版の場合**
   >
   > **エラーの扱い。** Orval 用の先頭の `import type { Error as ApiError } ...` と `OrvalHttpError` の型は書かず、`errorMessage` はステップ11で書いた Hey API版のままにする。手順2の `src/places.ts` は次のとおりで、Hey API版の完成形と同じ内容になる。
   >
   > ```ts
   > import { z } from 'zod';
   >
   > const categorySchema = z.enum(['sightseeing', 'nature', 'food']);
   > export type Category = z.infer<typeof categorySchema>;
   > export const categories = categorySchema.options;
   > export const categoryLabels: Record<Category, string> = {
   >   sightseeing: '観光',
   >   nature: '自然',
   >   food: '食事',
   > };
   > export const categoryColors: Record<Category, string> = {
   >   sightseeing: '#176857',
   >   nature: '#576d2e',
   >   food: '#a34a32',
   > };
   >
   > const latitudeLimit = 85.051129;
   > export const placeInputSchema = z.object({
   >   name: z.string().trim().min(1, '名前を入力してください').max(80, '80文字以内で入力してください'),
   >   category: categorySchema,
   >   longitude: z.number({ error: '経度を数値で入力してください' }).min(-180, '経度は −180〜180 の範囲です').max(180, '経度は −180〜180 の範囲です'),
   >   latitude: z.number({ error: '緯度を数値で入力してください' }).min(-latitudeLimit, '緯度は −85.051129〜85.051129 の範囲です').max(latitudeLimit, '緯度は −85.051129〜85.051129 の範囲です'),
   >   memo: z.string().max(500, '500文字以内で入力してください'),
   > });
   >
   > export type PlaceInput = z.infer<typeof placeInputSchema>;
   > export type Place = PlaceInput & { id: number };
   > export type PlaceSummary = Omit<Place, 'memo'>;
   > export type SearchFilters = { q?: string; category?: Category };
   > export type Coordinates = Pick<PlaceInput, 'longitude' | 'latitude'>;
   >
   > export function getSearchFilters(params: URLSearchParams): SearchFilters {
   >   const category = categorySchema.safeParse(params.get('category'));
   >   return {
   >     q: params.get('q')?.trim() || undefined,
   >     category: category.success ? category.data : undefined,
   >   };
   > }
   >
   > export function getSelectedId(params: URLSearchParams) {
   >   const rawValue = params.get('place');
   >   if (!rawValue || !/^[1-9]\d*$/.test(rawValue)) return undefined;
   >   const id = Number(rawValue);
   >   return id <= 2147483647 ? id : undefined;
   > }
   >
   > export function errorMessage(error: unknown) {
   >   if (error && typeof error === 'object') {
   >     // OrvalはHTTPエラーの本文をinfoに格納し、Hey APIの生成オプションは本文をthrowする。
   >     const body = 'info' in error ? error.info : error;
   >     if (body && typeof body === 'object' && 'message' in body && typeof body.message === 'string') {
   >       return body.message;
   >     }
   >     if (error instanceof Error) return error.message;
   >   }
   >   return 'サーバーに接続できませんでした。';
   > }
   > ```

3. `src/PlaceEditor.tsx` を次のように変える。
   - `./places` の import に `placeInputSchema` を加える。

     ```tsx
     import { categories, categoryLabels, placeInputSchema, type Category, type Coordinates, type PlaceInput } from './places';
     ```

   - `fields` の state の後ろに、項目ごとのエラーメッセージの state を追加する。`change` で、変更した項目のエラーを消す。

     ```tsx
       const [errors, setErrors] = useState<Partial<Record<keyof PlaceInput, string>>>({});

       function change<K extends keyof typeof fields>(name: K, value: (typeof fields)[K]) {
         setFields((current) => ({ ...current, [name]: value }));
         setErrors((current) => ({ ...current, [name]: undefined }));
       }
     ```

   - `submit` を、検証してから保存する形に変える。

     ```tsx
       function submit(event: FormEvent) {
         event.preventDefault();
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
         onSave(result.data);
       }
     ```

   - 5つの `TextField` に、エラーの表示を加える。

     ```tsx
             <TextField label="名前" value={fields.name} onChange={(e) => change('name', e.target.value)}
               error={Boolean(errors.name)} helperText={errors.name} required fullWidth autoFocus />
             <TextField label="カテゴリ" name="category" select value={fields.category}
               onChange={(e) => change('category', e.target.value as PlaceInput['category'])}
               error={Boolean(errors.category)} helperText={errors.category} fullWidth>
               {categories.map((category) => <MenuItem key={category} value={category}>{categoryLabels[category]}</MenuItem>)}
             </TextField>
             <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
               <TextField label="経度" value={fields.longitude} onChange={(e) => change('longitude', e.target.value)}
                 error={Boolean(errors.longitude)} helperText={errors.longitude} fullWidth required
                 slotProps={{ htmlInput: { inputMode: 'decimal' } }} />
               <TextField label="緯度" value={fields.latitude} onChange={(e) => change('latitude', e.target.value)}
                 error={Boolean(errors.latitude)} helperText={errors.latitude} fullWidth required
                 slotProps={{ htmlInput: { inputMode: 'decimal' } }} />
             </Stack>
             <TextField label="メモ" value={fields.memo} onChange={(e) => change('memo', e.target.value)}
               error={Boolean(errors.memo)} helperText={errors.memo} fullWidth multiline minRows={3} />
     ```

### 実行して確認する

1. `npm run dev` で起動し、「場所を追加」→「座標を入力」で空のフォームを開く。何も入力せずに「保存」を押す。フォームは閉じず、名前の下に「名前を入力してください」、経度の下に「経度を数値で入力してください」、緯度の下に「緯度を数値で入力してください」が赤字で出る。
2. 経度に「200」、緯度に「90」を入力する。入力した項目のエラーは、入力した時点で消える。もう一度「保存」を押すと、「経度は −180〜180 の範囲です」「緯度は −85.051129〜85.051129 の範囲です」が出る。
3. 名前に空白だけを入力して「保存」を押す。「名前を入力してください」になる。
4. 名前を「テスト」、経度を「139.7」、緯度を「35.68」にして「保存」を押す。フォームが閉じ、Console に入力値が出る。
5. 検索のカテゴリも、Zod で検証するようになった。`http://127.0.0.1:5173/?category=food` を開くと「台北の夜市」の1件、`?category=shopping` を開くと、条件なしの3件になる。
6. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

### コードの解説

**スキーマから型を作る。** ステップ6では、型を手で書いた。ここでは、まずスキーマ（実行時に使う検証の規則）を書き、そこから型を作る。

- `z.enum(['sightseeing', 'nature', 'food'])` は、3つの文字列のどれかであるという規則である。
- `z.infer<typeof categorySchema>` は、スキーマに合う値の型、つまり `'sightseeing' | 'nature' | 'food'` になる。
- `categorySchema.options` は、スキーマに書いた3つの値の配列である。

型と規則を別々に書くと、片方だけを直して食い違うことがある。スキーマを1か所に書き、型をそこから作れば、食い違わない。

**入力値のスキーマ。** `placeInputSchema` は、OpenAPI定義の `PlaceInput`（ステップ1）と同じ規則を、画面用のメッセージ付きで書いている。

- `z.string().trim().min(1, ...)`：前後の空白を除いた後で、1文字以上。空白だけの名前を受け付けない。`trim()` は検証の前に値を変換するので、`result.data.name` も空白を除いた値になる。
- `.max(80, ...)`：80文字以内。
- `z.number({ error: ... })`：数値であること。数値でないとき（`NaN` を含む）は `error` のメッセージになる。
- `.min(-180, ...).max(180, ...)`：経度の範囲。
- 緯度の範囲 `85.051129` は、Web メルカトル（ステップ12）で描ける緯度の限界である。これより北や南は、地図の上下の端より外になる。

**型の組み立て。** `PlaceInput` をスキーマから作り、そこから他の型を組み立てている。

- `Place = PlaceInput & { id: number }`：`&` は2つの型を合わせた型（交差型、intersection type）で、入力値にIDを加えた、詳細のAPIの形になる。
- `PlaceSummary = Omit<Place, 'memo'>`：`Omit` は、指定したプロパティを除いた型を作る。一覧のAPIの形（メモがない）になる。
- `Coordinates = Pick<PlaceInput, 'longitude' | 'latitude'>`：`Pick` は、指定したプロパティだけの型を作る。

書き方は変わったが、型の形はステップ19までと同じなので、`App.tsx` や `PlaceMap.tsx` は変えなくてよい。

**`safeParse` で検証する。** `placeInputSchema.safeParse(値)` は、値を検証する。例外は投げない。

- 成功すると `result.success` が `true` になり、`result.data` に検証済みの値が入る。`result.data` の型は `PlaceInput` なので、そのまま `onSave` に渡せる。
- 失敗すると `result.success` が `false` になり、`result.error` に違反の一覧が入る。`result.error.flatten().fieldErrors` は、項目名ごとのメッセージの配列 `{ name: ['名前を入力してください'], ... }` に変換したものである。各項目の最初のメッセージを `errors` の state に入れる。

`if (!result.success) { ... return; }` の後ろでは、TypeScript は `result.success` が `true` だと判断し、`result.data` を使えるようにする（ステップ7の型の絞り込み）。

**空の入力欄を `NaN` にする。** `Number('')` は `0` になるので、経度を空のまま保存すると、経度0として通ってしまう。空（空白だけを含む）のときは `NaN` を渡し、「数値で入力してください」のエラーにしている。

**エラーの表示。** MUI の `TextField` は、`error` が `true` のとき枠とラベルを赤くし、`helperText` の文を入力欄の下に表示する。`errors.name` が `undefined` なら、`Boolean(errors.name)` は `false` で、何も表示しない。入力を変えたら、その項目のエラーを `undefined` にして消す。

**`Partial<Record<keyof PlaceInput, string>>`。** `Record<keyof PlaceInput, string>` は「5つの項目名すべてに文字列を持つオブジェクト」の型である。`Partial` で、すべてのプロパティを省略可能にしている。エラーのない項目は値を持たない。

**URLの値も Zod で検証する。** `getSearchFilters` は、ステップ16の `isCategory` の代わりに `categorySchema.safeParse(params.get('category'))` を使う。URLの値も、外から来る、型の保証のない値である。

**画面で検証しても、サーバーでも検証する。** 画面の検証は、ユーザーにすぐ分かりやすく知らせるためのものである。APIは画面を通さずにも呼べるので、バックエンドも同じ規則で検証し、違反なら400を返す。ステップ21で、サーバーが返したエラーの表示も扱う。

### よくあるつまずき

- エディターで `flatten` に取り消し線が引かれる → Zod 4 の型定義で、`error.flatten()` は非推奨（deprecated）と書かれ、代わりに `z.treeifyError(err)` を使うよう案内されている。動作は変わらず、`npx tsc --noEmit` もエラーにならない。この教材では完成形に合わせて `flatten()` を使う。
- 経度を空にして保存したら、エラーにならずに経度0で保存される → `submit` で、空のときに `NaN` を渡していない。`Number('')` は `0` になる。
- 入力し直しても、赤いエラーが消えない → `change` の中で `setErrors((current) => ({ ...current, [name]: undefined }))` を呼んでいない。
- `import { z } from 'zod';` でエラーになる → 手順1で Zod を入れたか、`package.json` の `dependencies` に `"zod": "4.6.7"` があるかを確認する。
