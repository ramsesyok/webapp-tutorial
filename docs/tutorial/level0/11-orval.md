[目次](README.md) ・ [前へ](10-tanstack-query.md) ・ [次へ](12-map.md)

## ステップ11: OpenAPI定義からAPIクライアントを生成する

### このステップで学ぶこと

ステップ10の `fetchPlaces` は、URL・ステータスの確認・戻り値の型を手で書いていた。APIが増えるたびに同じことを書くと、OpenAPI定義との食い違いが起きやすい。Orval を使い、OpenAPI定義から、型・API呼び出し関数・TanStack Query のフックを生成する。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| Orval | `openapi-generator`、WSDL や gRPC のスタブ生成 | 生成するのはTypeScriptの型と、`fetch` を呼ぶ関数と、TanStack Query のフック |
| 生成物 | `target/generated-sources` | 手で編集しない。OpenAPI定義が変わったら生成し直す。Git には入れない |
| `predev` / `prebuild` | Maven のフェーズに生成を結び付ける設定 | npm は `pre` + スクリプト名のスクリプトを、そのスクリプトの直前に自動で実行する |

### 手順

1. 開発サーバーを止め、Orval を `devDependencies` に入れる。Orval は生成のときだけ使い、画面のコードには含まれないので `-D` を付ける。

   ```powershell
   npm install -D -E orval@8.49.0
   ```

2. プロジェクトのフォルダー（`package.json` と同じ場所）に `orval.config.ts` を作る。

   ```ts
   import { defineConfig } from 'orval';

   export default defineConfig({
     places: {
       input: '../schema/openapi.yaml',
       output: {
         target: 'src/api/generated/places.ts',
         client: 'react-query',
         httpClient: 'fetch',
         baseUrl: { getBaseUrlFromSpecification: true },
         override: {
           // 非2xxをrejectし、生成フックのisErrorでHTTPエラーを扱う。
           fetch: { forceSuccessResponse: true },
         },
       },
     },
   });
   ```

3. `package.json` の `scripts` を次のようにする。

   ```json
     "scripts": {
       "generate:api": "orval",
       "predev": "npm run generate:api",
       "dev": "vite",
       "prebuild": "npm run generate:api",
       "build": "tsc --noEmit && vite build"
     },
   ```

4. `.gitignore` に、生成物のフォルダーを追加する。

   ```text
   /node_modules/
   /dist/
   /src/api/generated/
   ```

5. 生成する。

   ```powershell
   npm run generate:api
   ```

   次のように表示され、`src/api/generated/places.ts` ができる。

   ```text
   > level0-orval@0.1.0 generate:api
   > orval

   🍻 orval v8.49.0 - A swagger client generator for typescript
   places - 🎉 世界の行きたい場所 API - Your OpenAPI spec has been converted into ready to use orval!
   ```

6. `src/api/use-places.ts` を作る。生成したフックを呼び、画面で使う本文だけを取り出す。

   ```ts
   import { useListPlaces } from './generated/places';

   // Orvalが生成したフックを呼ぶ。HTTPレスポンスから画面で使う本文を取り出す。
   export function usePlaces() {
     // 検索条件はステップ16で渡す。ここでは条件なし（全件）で呼ぶ。
     return useListPlaces(undefined, { query: { select: (response) => response.data } });
   }
   ```

7. `src/places.ts` の先頭に、生成したエラーの型を読み込む1行を追加する。

   ```ts
   import type { Error as ApiError } from './api/generated/places';
   ```

   同じファイルの末尾に、エラーから画面に出すメッセージを作る関数を追加する。

   ```ts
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

8. `src/App.tsx` を次のように変える。
   - `import { useQuery } from '@tanstack/react-query';` を消す。
   - `./places` の import に `errorMessage` を加え、`usePlaces` の import を追加する。

     ```tsx
     import { usePlaces } from './api/use-places';
     import { categories, categoryColors, categoryLabels, errorMessage, type PlaceSummary } from './places';
     ```

   - `fetchPlaces` 関数（コメントを含めて7行）を消す。
   - `useQuery(...)` の行を `usePlaces()` に変える。

     ```tsx
       const list = usePlaces();
     ```

   - エラー表示の「サーバーに接続できませんでした。」を `{errorMessage(list.error)}` に変える。

     ```tsx
                 <Alert severity="error" action={<Button color="inherit" onClick={() => list.refetch()}>再試行</Button>}>
                   {errorMessage(list.error)}
                 </Alert>
     ```

> **Hey API版の場合**
>
> **生成設定。** 手順1で Orval の代わりに Hey API を入れる。
>
> ```powershell
> npm install -D -E @hey-api/openapi-ts@0.99.0
> ```
>
> 手順2では、`orval.config.ts` の代わりに `openapi-ts.config.ts` を作る。`plugins` に `@tanstack/react-query` を入れると、TanStack Query に渡すオプションも生成される。
>
> ```ts
> import { defineConfig } from '@hey-api/openapi-ts';
>
> export default defineConfig({
>   input: '../schema/openapi.yaml',
>   output: 'src/api/generated',
>   plugins: [
>     '@hey-api/typescript',
>     '@hey-api/client-fetch',
>     '@hey-api/sdk',
>     // SDKに加えてuseQuery・useMutationへ渡すオプションを生成する。
>     '@tanstack/react-query',
>   ],
> });
> ```
>
> 手順3の `generate:api` は `"openapi-ts"` にする。`npm run generate:api` は次のように表示し、`src/api/generated` フォルダーに複数のファイルを作る。
>
> ```text
> @hey-api/openapi-ts v0.99.0
>
> [Job 1] ~ Generating...
> [Job 1]   [1] ../schema/openapi.yaml
> [Job 1] ✓ ./src\api\generated · 5 files · 125ms
> ```
>
> **生成物の使い方。** Hey API はフックそのものではなく、`useQuery` に渡すオプションを生成する。生成したオプションは本文を返すので、`select` で取り出す必要はない。手順6の `src/api/use-places.ts` は次のとおり。
>
> ```ts
> import { useQuery } from '@tanstack/react-query';
> import { listPlacesOptions } from './generated/@tanstack/react-query.gen';
>
> // Hey APIが生成したオプションをTanStack Queryのフックに渡す。
> // 生成オプションがAPIを呼び、成功時は本文を返し、非2xxはrejectする。
> export function usePlaces() {
>   // 検索条件はステップ16で渡す。ここでは条件なし（全件）で呼ぶ。
>   return useQuery(listPlacesOptions());
> }
> ```
>
> **エラーの扱い。** Hey API の生成オプションは、エラー応答の本文（`{ code, message }`）をそのまま `throw` する。手順7では、先頭の import を追加せず、末尾に次の関数を追加する。バックエンドを止めたときの表示は「サーバーに接続できませんでした。」になる。
>
> ```ts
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

### 実行して確認する

1. `npm run dev` で起動する。`predev` が先に実行され、Orval の生成のログが出てから開発サーバーが起動する。

   ```text
   > level0-orval@0.1.0 predev
   > npm run generate:api


   > level0-orval@0.1.0 generate:api
   > orval

   🍻 orval v8.49.0 - A swagger client generator for typescript
   places - 🎉 世界の行きたい場所 API - Your OpenAPI spec has been converted into ready to use orval!

   > level0-orval@0.1.0 dev
   > vite
   ```

2. `http://127.0.0.1:5173/` を開き、開発者ツールの **Network** タブで記録を消してから再読み込みする。`GET /api/places` のうちステータスが `200` の行を選ぶ。**Response** の初期データ3件の名前と、画面の一覧に並ぶ名前が一致すれば成功である。

   開発時は、同じパスに中断（canceled）と表示された行が並ぶことがある。ステップ10の手書きの `fetchPlaces` と違い、生成した取得処理は通信の中断を伝える信号（AbortSignal）を `fetch` に渡す。StrictMode の確認で画面が取得結果の購読をいったん解除すると、最初の取得が中断され、次の取得が完了することがある。

3. バックエンドを止めて再読み込みする。「サーバーとの通信に失敗しました（HTTP 502）。」と「再試行」ボタンが表示される。バックエンドを起動し直して「再試行」を押すと、一覧に戻る。
4. `src/api/generated/places.ts` を開き、`export type PlaceSummary`、`export const listPlaces`、`export function useListPlaces` を探す。OpenAPI定義の `PlaceSummary` スキーマと `listPlaces` 操作から作られている。

   > **Hey API版の場合**
   >
   > **生成物の使い方。** Hey API は、`src/api/generated/` の下に複数のファイルを生成する。型は `types.gen.ts` の `export type PlaceSummary`、API呼び出しの関数は `sdk.gen.ts` の `export const listPlaces`、`useQuery` に渡すオプションは `@tanstack/react-query.gen.ts` の `export const listPlacesOptions` を探す。
5. `npx tsc --noEmit` と `npm run build` が通ることを確認する。`npm run build` も、`prebuild` で生成してからビルドする。

### コードの解説

**同じ3件を、今はどのコードが届けているか。** バックエンドを止めて再読み込みしても3件を表示できるのは、どの段階だろう。また、ステップ10から11に進んだとき、取得中や失敗の状態を管理する担当は変わっただろうか。一覧の名前を描く `places.map(...)` が受け取る配列を、表でたどってみよう。

| ステップ | 一覧データの入手先 | 読み込み中・失敗を表示するための値 |
|---|---|---|
| [6 仮データ](06-types-and-list.md) | `App.tsx` の固定配列 `samplePlaces` | 配列は最初からあるので、通信を待つ表示は不要 |
| [9 手書きのfetch](09-fetch.md) | `loadPlaces` が `GET /api/places` のJSONを読み、`setPlaces` に渡す | 同じ関数で `loading` と `loadError` を更新する |
| [10 TanStack Query](10-tanstack-query.md) | 手書きの `fetchPlaces` が同じGETを送り、配列を返す | `useQuery` が取得を管理し、画面は `list.isPending` や `list.isError` を読む |
| 11 Orval | 手書きの `usePlaces` が生成フック `useListPlaces` を呼ぶ。生成された `listPlaces` が同じGETを送る | 引き続きTanStack Queryが状態を管理する。画面は同じ値で表示を切り替える |

> **Hey API版の場合**
>
> 表の最後の段階では、手書きの `usePlaces` が生成関数 `listPlacesOptions()` を呼び、戻り値の設定を `useQuery` に渡す。取得状態を管理するのは、こちらもTanStack Queryである。

「一覧での名前の見せ方を変える」と「配布されたAPI定義で一覧の取得先が変わる」では、最初に見るファイルはどれだろう。

<details>
<summary>コードと照合する</summary>

見せ方は `App.tsx` の `places.map(...)` 内にある。取得先は配布された `schema/openapi.yaml` で確認する。定義が更新されたらクライアントを再生成し、手書きの `src/api/use-places.ts` が画面に渡す値を確認する。

</details>

**`orval.config.ts` の設定。**

- `input: '../schema/openapi.yaml'`：配布フォルダーの `schema/openapi.yaml`（ステップ1）を読む。プロジェクトのフォルダーから見て1つ上なので `../` を付ける。
- `target`：生成するファイルの場所。
- `client: 'react-query'`：TanStack Query のフック（`useListPlaces` など）も生成する。
- `httpClient: 'fetch'`：HTTPの呼び出しにブラウザーの `fetch` を使う。
- `baseUrl: { getBaseUrlFromSpecification: true }`：OpenAPI定義の `servers` の `url`（`/api`）を、URLの先頭に付ける。生成したURLは `/api/places` になり、ステップ8のプロキシを通る。
- `override.fetch.forceSuccessResponse: true`：200番台以外の応答のとき、生成した関数が `throw` するようにする。

**生成された `listPlaces` 関数。** `src/api/generated/places.ts` の `listPlaces` は、ステップ10の `fetchPlaces` と同じことをしている。`forceSuccessResponse` を指定したので、`res.ok` でなければ `Error` を作って `throw` する。

```ts
  if (!res.ok) {

    const err: globalThis.Error & {info?: listPlacesResponseError['data'], status?: number} = new globalThis.Error();
    const data : listPlacesResponseError['data'] = body ? JSON.parse(body) : {}
    err.info = data;
    err.status = res.status;
    throw err;
  }
  const data: listPlacesResponseSuccess['data'] = body ? JSON.parse(body) : {}
  return { data, status: res.status, headers: res.headers } as listPlacesResponseSuccess
```

エラーのときは、`info` に応答の本文、`status` にHTTPステータスを入れて投げる。成功のときは、本文だけでなく `{ data, status, headers }` を返す。

**`select` で本文を取り出す。** `useListPlaces` の `data` は `{ data, status, headers }` になる。`use-places.ts` では、`query: { select: (response) => response.data }` で本文（場所の配列）だけを取り出している。`select` は、TanStack Query が取得した結果を、画面に渡す前に変換する関数である。

**`useListPlaces(undefined, ...)`。** 第1引数は検索条件（キーワードやカテゴリ）で、ステップ16で渡す。ここでは条件なしなので `undefined` を渡す。キャッシュのキーも、生成したフックが条件から作る。

**`use-places.ts` を挟む理由。** `App.tsx` から生成したフックを直接呼んでもよい。間に1つファイルを置き、「生成物の使い方」をここにまとめておくと、`App.tsx` は `usePlaces()` を呼ぶだけになる。ステップ16以降で検索条件や保存の処理を加えるときも、変更をこのファイルに集められる。

**生成した型と手書きの型。** `list.data` の型は、生成した `PlaceSummary` の配列である。`App.tsx` の `emptyPlaces` は、ステップ6で `places.ts` に手書きした `PlaceSummary` の配列のままである。名前が同じでも、別々の場所で宣言した別の型だが、プロパティの形が同じなので、`list.data ?? emptyPlaces` のように混ぜて使える（ステップ6の構造的型付け）。

**`errorMessage` の判断の順序。** `list.error` には、生成した関数が投げた `Error` が入る。

1. `info.message` が文字列なら、それを表示する。レベル0のAPIは、400と404の応答で `{ code, message }` の本文を返す（ステップ1）。ステップ17で、存在しないIDを開いたときに使う。
2. 本文のない応答では `info` が空のオブジェクトになり、`message` がない。このときは `status` からメッセージを作る。バックエンドが止まっているとき、Vite のプロキシは本文のない502を返す（ステップ8）。
3. `status` もないのは、`fetch` そのものが失敗したとき（ネットワークが切れているなど）である。ブラウザーが入れた `error.message` を表示する。

`error` の型は `unknown`（何が入っているか分からない）として受け取る。JavaScript では、`throw` に `Error` 以外の値も渡せるからである。`error instanceof Error` で `Error` であることを確かめてから、`as OrvalHttpError` で `info` と `status` を持つ型として扱う。`as` は、Java のキャストと違い、実行時には何も検査しない。TypeScript に「この型として扱う」と伝えるだけである。生成した型では `info` の `message` が必須になっているが、空の本文では `{}` になるので、`Partial<ApiError>`（すべてのプロパティを省略可能にした型）にしている。

`info?.message` の `?.` は、オプショナルチェーン（optional chaining）である。`info` が `undefined` なら、エラーにせず `undefined` を返す。

このほかに、`errorMessage` では次の書き方を初めて使っている。

- `type OrvalHttpError = Error & { ... }`：`&` は、両方の型のプロパティを併せ持つ型（交差型、intersection type）を作る。ここでは「組み込みの `Error` に、`info` と `status` を加えた型」になる。
- `info?: ...`、`status?: number`：プロパティ名の後ろの `?` は、そのプロパティが省略可能（あってもなくてもよい）という意味である。値の型には `undefined` が加わる。
- `const { info, status } = error as OrvalHttpError;`：オブジェクトの分割代入（destructuring）である。右辺のオブジェクトから、同じ名前のプロパティ `info` と `status` を取り出して、同じ名前の変数に入れる。ステップ7の `const [selectedId, setSelectedId] = ...` は配列の分割代入で、こちらは名前で取り出す。
- `typeof info?.message === 'string'`：`typeof` 演算子は、実行時の値の種類を `'string'`、`'number'`、`'object'`、`'undefined'` などの文字列で返す。型は実行時に消える（ステップ6）ので、実行時に値の種類を確かめるときに使う。調べた後のブロックでは、TypeScript も `info.message` を `string` として扱う。

Java なら `catch (HttpException e)` のように例外のクラスで分けるところだが、生成した関数が投げるのは組み込みの `Error` だけなので、クラスでは分けられない。そのため、プロパティの有無と値の種類を調べて分けている。

**`import type { Error as ApiError }`。** 生成したファイルには、APIのエラー本文の型が `Error` という名前で入っている。JavaScript の組み込みの `Error` と名前がぶつかるので、`as ApiError` で別名を付けて読み込んでいる。

**生成物を Git に入れない理由。** 生成物は OpenAPI定義から何度でも作れる。Git に入れると、OpenAPI定義だけを変えて生成し直し忘れた、という食い違いが起きる。`predev` と `prebuild` で、起動とビルドのたびに生成し直す。

### よくあるつまずき

- `npm run generate:api` が `places - 🛑 ENOENT: no such file or directory, open '...\schema\openapi.yaml'` で失敗する → プロジェクトのフォルダーが配布フォルダーの中にない。ステップ2のとおり、`webapp-tutorial.exe` と `schema` があるフォルダーの中で `npm create vite` を実行したか確認する。
- `src/api/generated/places.ts` を直接書き換えた → 次に `npm run dev` を実行したときに生成し直され、変更が消える。生成物は編集せず、使い方は `use-places.ts` に書く。
- `npx tsc --noEmit` が `error TS2307: Cannot find module './generated/places' or its corresponding type declarations.` を出す → 生成していない。型が分からなくなるので、`Parameter 'response' implicitly has an 'any' type.` などのエラーも続けて出る。`npm run generate:api` を実行する。`npm run dev` を使えば `predev` で生成される。
- Network タブで、リクエストのURLが `/places` になっていて404になる → `orval.config.ts` の `baseUrl` の行が抜けている。生成し直して、URLが `/api/places` になることを確認する。
