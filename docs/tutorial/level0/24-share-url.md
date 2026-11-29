[目次](README.md) ・ [前へ](23-delete.md) ・ [次へ](25-finish.md)

## ステップ24: 表示中の場所のURLを共有する

### このステップで学ぶこと

詳細に「URLをコピー」ボタンを置き、ブラウザーのクリップボード API（Clipboard API）でURLをコピーする。同じPCの別タブで開くと、画面はURLから検索条件と場所のIDを読み、同じバックエンドからデータを取得する。ブラウザーがコピーを拒否したときは、URLを手でコピーできる入力欄を表示する。

### Java/C++との対比

| このステップ | Java / C++ で近いもの | 違い |
|---|---|---|
| `navigator.clipboard.writeText` | `Toolkit.getDefaultToolkit().getSystemClipboard().setContents(...)` | Promise を返す非同期の関数。ページの安全性や利用者の操作などの条件を満たさないと、ブラウザーが拒否して reject する |
| `window.location.href` | なし | 今のページの完全なURL。ステップ15以降、選択と検索条件が含まれている |

### 手順

1. `src/App.tsx` の import に、コピーのアイコンを加える。

   ```tsx
   import ContentCopyRounded from '@mui/icons-material/ContentCopyRounded';
   ```

2. `notice` の state の後ろに、手でコピーするためのURLの state を追加する。

   ```tsx
     const [shareUrl, setShareUrl] = useState('');
   ```

3. `select` と `applySearch` の最後に、表示中のURLの入力欄を消す1行を加える。

   ```tsx
     // 書き込むのは共有URLだけ。再読み込みと履歴移動も同じ画面状態から復元する。
     function select(id: number | undefined) {
       const next = new URLSearchParams(params);
       if (id === undefined) next.delete('place');
       else next.set('place', String(id));
       if (next.toString() !== params.toString()) setParams(next);
       setShareUrl('');
     }

     function applySearch(nextFilters: SearchFilters) {
       const next = new URLSearchParams(params);
       next.delete('q');
       next.delete('category');
       if (nextFilters.q) next.set('q', nextFilters.q);
       if (nextFilters.category) next.set('category', nextFilters.category);
       if (next.toString() !== params.toString()) setParams(next);
       setShareUrl('');
     }
   ```

4. `remove` 関数の後ろに、URLをコピーする関数を追加する。

   ```tsx
     async function copyLink() {
       const url = window.location.href;
       try {
         await navigator.clipboard.writeText(url);
         setNotice('場所のURLをコピーしました。');
       } catch {
         setShareUrl(url);
       }
     }
   ```

5. 詳細の「削除」ボタンの後ろに「URLをコピー」ボタンを置き、ボタンの並びの `Stack` の後ろに、手でコピーするための入力欄を置く。

   ```tsx
                       <Button size="small" color="error" onClick={() => { setDeleteError(''); setToDelete(detail.data); }}>削除</Button>
                       <Button size="small" startIcon={<ContentCopyRounded />} onClick={copyLink}>URLをコピー</Button>
                     </Stack>
                     {shareUrl === window.location.href && <TextField label="共有URL" size="small" value={shareUrl} onFocus={(e) => e.target.select()}
                       slotProps={{ input: { readOnly: true } }} />}
   ```

### 実行して確認する

1. `http://127.0.0.1:5173/` でキーワード「ベルリン」を検索し、「ベルリン動物園」を選ぶ。URLは `?q=ベルリン&place=2` に相当する形になる。
2. 詳細の「URLをコピー」を押す。結果は、ブラウザーがクリップボードへの書き込みを許可するかどうかで分かれる。
   - 許可された場合は、右上に「場所のURLをコピーしました。」と表示される。メモ帳などに貼り付けると、`http://127.0.0.1:5173/?q=%E3%83%99%E3%83%AB%E3%83%AA%E3%83%B3&place=2` が入る。
   - 拒否された場合は、ボタンの下に「共有URL」の入力欄が出て、同じURLが表示される。入力欄をクリックすると全体が選択されるので、Ctrl+C でコピーする。
3. コピーしたURLを、新しいタブのアドレスバーに貼り付けて開く。検索条件「ベルリン」と「ベルリン動物園」の選択が復元される。
   `127.0.0.1` はURLを開いた人のPCを指す。別のPCで初期データのURLを試すには、そのPCでも同じ配布版とSPAを同じポートで起動しておく。自分で登録した場所は、同じPCの別タブで確かめる。

4. コピーを拒否された場合は元のタブに戻り、一覧で「ブランデンブルク門」を選ぶ。「共有URL」欄が消える。もう一度「URLをコピー」を押して欄に `place=1` が含まれることを確認し、ブラウザーの「戻る」を押す。「ベルリン動物園」の詳細に戻り、門のURLを示す欄が消える。
5. `npx tsc --noEmit` と `npm run build` が通ることを確認する。

### コードの解説

**URLが画面の状態を表している。** ステップ15で選択を、ステップ16で検索条件を、URLのクエリに持たせた。そのため、共有のために特別なURLを組み立てる必要はなく、`window.location.href`（今のページの完全なURL）をそのまま渡せばよい。`select` の先頭のコメント「書き込むのは共有URLだけ」は、画面の状態をURLにだけ書き、他の場所に二重に持たないという方針を表している。

**クリップボード API。** `navigator.clipboard.writeText(文字列)` は、文字列をクリップボードに書き込む。ページのJavaScriptが勝手にクリップボードを書き換えると利用者が困るので、ブラウザーは次のような条件で書き込みを許可する。

- ページが安全なオリジン（`https`、または `http://127.0.0.1` や `http://localhost`）で表示されている。
- 利用者がボタンを押した直後など、利用者の操作に応じた呼び出しである。
- ブラウザーの設定や権限で、クリップボードへの書き込みが禁止されていない。

条件を満たさないと、`writeText` の Promise は reject される。`await` しているので、`catch` に入る。

**失敗したら手でコピーできるようにする。** `catch` では、URLを `shareUrl` の state に入れ、読み取り専用の入力欄に表示する。`onFocus={(e) => e.target.select()}` で、入力欄をクリックしたときに全体を選択し、すぐに Ctrl+C でコピーできるようにしている。`slotProps={{ input: { readOnly: true } }}` は、MUI の `TextField` を書き換えできない入力欄にする指定である。

**表示したURLを古くしない。** 一覧の選択や検索では `select` と `applySearch` が `shareUrl` を空にする。ブラウザーの「戻る」「進む」ではこの2つの関数を通らずにURLが変わる。そこで、画面を描くときに `shareUrl` と現在の `window.location.href` が一致するときだけ入力欄を表示する。

**`catch` の変数を省略する。** ステップ9と同じく、どんな理由で失敗しても同じ処理をするので、`catch { ... }` と書いて例外の値を受け取らない。

### よくあるつまずき

- 「URLをコピー」を押すと、毎回「共有URL」の入力欄が出る → ブラウザーがクリップボードへの書き込みを拒否している。アプリに組み込まれたブラウザーや、権限を制限したブラウザーでは、このようになることがある。入力欄からコピーできれば、動作としては正しい。
- 新しいタブで開いたURLで、選択が復元されない → コピーしたURLに `place=` が含まれているかを確認する。含まれていなければ、ステップ15の `select` で `setParams` を呼んでいない。
- 「戻る」で詳細が変わったのに、以前の場所の「共有URL」欄が残る → 手順5の表示条件を確認する。`shareUrl` に文字列が残っていても、アドレスバーのURLと違えば欄を隠す。
