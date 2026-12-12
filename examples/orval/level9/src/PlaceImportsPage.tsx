import { Alert, Button, LinearProgress, List, ListItemButton, ListItemText, Paper, Stack, Typography } from '@mui/material';
import { useQueryClient } from '@tanstack/react-query';
import { useRef, useState } from 'react';
import { useSearchParams } from 'react-router';
import { getApiError } from './api/errors';
import {
  getListPlaceImportsQueryKey, useGetPlaceImport, useListPlaceImports, useStartPlaceImport, useValidatePlaceImport,
  type PlaceImportPreview, type PlaceImportRow, type PlaceImportStatus,
} from './api/generated/places';
import { useNotificationDraft } from './LiveNotifications';
import { PlaceCSVMap } from './PlaceCSVMap';

const emptyRows: PlaceImportRow[] = [];
const statusLabels: Record<PlaceImportStatus, string> = {
  queued: '受付済み', running: '登録中', completed: '完了', failed: '失敗',
};

async function keyForCSV(csv: string, userId: number) {
  const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(csv));
  const hash = Array.from(new Uint8Array(digest), (byte) => byte.toString(16).padStart(2, '0')).join('');
  const slot = `place-import:${userId}:${hash}`;
  const key = sessionStorage.getItem(slot) ?? crypto.randomUUID();
  sessionStorage.setItem(slot, key);
  return key;
}

export function PlaceImportsPage({ userId }: { userId: number }) {
  const [params, setParams] = useSearchParams();
  const rawId = params.get('job') ?? '';
  const jobId = /^[1-9]\d*$/.test(rawId) && Number(rawId) <= 2147483647 ? Number(rawId) : undefined;
  const client = useQueryClient();
  const validation = useValidatePlaceImport();
  const start = useStartPlaceImport();
  const jobs = useListPlaceImports({ query: { select: (reply) => reply.data } });
  const job = useGetPlaceImport(jobId ?? 0, {
    query: {
      enabled: jobId !== undefined,
      select: (reply) => reply.data,
      // SSEで即時更新し、受付直後や通知接続が切れている間も追いつけるようにする。
      refetchInterval: ({ state }) => {
        const status = state.data?.data.status;
        return status === 'queued' || status === 'running' ? 1500 : false;
      },
    },
  });
  const [upload, setUpload] = useState<{ csv: string; key: string }>();
  const [preview, setPreview] = useState<PlaceImportPreview>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const input = useRef<HTMLInputElement>(null);
  useNotificationDraft(Boolean(upload) || busy);

  async function validate(file: File) {
    setUpload(undefined);
    setPreview(undefined);
    setError('');
    setBusy(true);
    try {
      if (file.size > 512 * 1024) throw new Error('512 KiB以下のCSVを選んでください。');
      const csv = new TextDecoder('utf-8', { fatal: true }).decode(await file.arrayBuffer());
      const { data } = await validation.mutateAsync({ data: { csv } });
      setUpload({ csv, key: await keyForCSV(csv, userId) });
      setPreview(data);
    } catch (failure) {
      setError(getApiError(failure).message);
    } finally {
      setBusy(false);
      if (input.current) input.current.value = '';
    }
  }

  async function submit() {
    if (busy || !upload || !preview || preview.errors.length > 0) return;
    setBusy(true);
    setError('');
    try {
      const { data } = await start.mutateAsync({ data: { csv: upload.csv }, headers: { 'Idempotency-Key': upload.key } });
      setParams({ job: String(data.id) });
      setUpload(undefined);
      setPreview(undefined);
      await client.invalidateQueries({ queryKey: getListPlaceImportsQueryKey() });
    } catch (failure) {
      setError(getApiError(failure).message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="workspace">
      <Paper component="section" variant="outlined" className="map-panel" aria-labelledby="csv-map">
        <div className="panel-heading map-heading">
          <Typography id="csv-map" variant="h6" component="h2">登録予定の位置</Typography>
          <Typography variant="body2">{preview?.rows.length ?? 0}件</Typography>
        </div>
        <PlaceCSVMap rows={preview?.rows ?? emptyRows} />
      </Paper>
      <div className="side-panel">
        <Paper component="section" variant="outlined" className="detail-content">
          <Stack spacing={1.5}>
            <Typography variant="h6" component="h2">拠点台帳CSV</Typography>
            <Stack direction="row" spacing={1} sx={{ flexWrap: 'wrap' }}>
              <Button component="label" variant="outlined" disabled={busy}>
                CSVを選んで検証
                <input ref={input} type="file" accept=".csv,text/csv" hidden
                  onChange={(event) => { const file = event.target.files?.[0]; if (file) void validate(file); }} />
              </Button>
              <Button href="/api/places.csv">CSVを出力</Button>
            </Stack>
            {error && <Alert severity="error">{error}</Alert>}
            {preview && (preview.errors.length > 0 ? (
              <Alert severity="warning">
                <ul>{preview.errors.map(({ line, message }, index) => <li key={index}>{line}行目　{message}</li>)}</ul>
              </Alert>
            ) : (
              <Button variant="contained" onClick={submit} disabled={busy || !upload}>確認した{preview.rows.length}件を登録</Button>
            ))}
          </Stack>
        </Paper>
        <Paper component="section" variant="outlined" className="detail-content">
          <Stack spacing={1}>
            <Typography variant="h6" component="h2">登録ジョブ</Typography>
            {job.isError && <Alert severity="error">{getApiError(job.error).message}</Alert>}
            {job.data && (
              <Stack role="status" spacing={1}>
                <Typography>#{job.data.id} {statusLabels[job.data.status]} · 登録済み {job.data.inserted} / {job.data.total} 件</Typography>
                {(job.data.status === 'queued' || job.data.status === 'running') && <LinearProgress aria-label="登録の進捗" />}
                {job.data.message && <Alert severity="error">{job.data.message}</Alert>}
              </Stack>
            )}
            {jobs.isError && <Alert severity="error" action={<Button onClick={() => jobs.refetch()}>再試行</Button>}>
              登録ジョブを取得できませんでした。
            </Alert>}
            <List dense disablePadding>
              {jobs.data?.map((item) => <ListItemButton key={item.id} selected={jobId === item.id}
                onClick={() => setParams({ job: String(item.id) })}>
                <ListItemText primary={`#${item.id} ${statusLabels[item.status]}`} secondary={`${item.inserted} / ${item.total} 件`} />
              </ListItemButton>)}
            </List>
          </Stack>
        </Paper>
      </div>
    </main>
  );
}
