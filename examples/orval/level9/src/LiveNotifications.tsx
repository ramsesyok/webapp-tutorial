import { Alert, Button, Stack, Typography } from '@mui/material';
import { createContext, useContext, useEffect, useState, type ReactNode } from 'react';
import { useNavigate } from 'react-router';
import { useLiveUpdates } from './api/use-live-updates';

const SetDraftOpen = createContext<(open: boolean) => void>(() => {});

export function useNotificationDraft(open: boolean) {
  const setDraftOpen = useContext(SetDraftOpen);
  useEffect(() => {
    setDraftOpen(open);
    return () => setDraftOpen(false);
  }, [open, setDraftOpen]);
}

const connectionLabels = {
  connecting: '通知に接続中',
  connected: '通知に接続済み',
  reconnecting: '通知が切断されました。再接続中です。',
};

const notificationLabels = {
  'place-assignment-changed': '拠点の担当が変更されました',
  'places-refresh': '担当拠点が変更されました',
  'route-plan-approved': '巡回計画が承認されました',
  'route-plan-returned': '巡回計画が差し戻されました',
  'place-import-updated': 'CSV登録の進捗が更新されました',
};

export function LiveNotifications({ children }: { children: ReactNode }) {
  const { connection, notifications } = useLiveUpdates();
  const navigate = useNavigate();
  const [draftOpen, setDraftOpen] = useState(false);

  return (
    <SetDraftOpen.Provider value={setDraftOpen}>
      <Stack component="section" aria-label="通知" className="live-notifications" spacing={0.5}>
        <Typography variant="body2" color="text.secondary" role="status">{connectionLabels[connection]}</Typography>
        <Stack aria-live="polite" sx={{ alignItems: 'flex-start' }}>
          {notifications.map((notice) => notice.type === 'places-refresh' ? (
            <Typography key={notice.key} variant="body2">{notificationLabels[notice.type]}</Typography>
          ) : (
            <Button key={notice.key} size="small" disabled={draftOpen} onClick={() => {
              // レベル0・5で使った共有URLへ移動すると、既存の画面が詳細を取得する。
              if (notice.type === 'place-assignment-changed') navigate(`/?place=${notice.resourceId}`);
              else if (notice.type === 'place-import-updated') navigate(`/place-imports?job=${notice.resourceId}`);
              else navigate(`/route-plans?plan=${notice.resourceId}`);
            }}>{notificationLabels[notice.type]}（#{notice.resourceId}）</Button>
          ))}
        </Stack>
        {draftOpen && notifications.length > 0 && (
          <Alert severity="info">変更の通知を受け取りました。下書きを保持しています。
            {notifications.some((notice) => notice.type !== 'places-refresh') &&
              '保存またはキャンセルの後に通知から詳細を開けます。'}
          </Alert>
        )}
      </Stack>
      {children}
    </SetDraftOpen.Provider>
  );
}
