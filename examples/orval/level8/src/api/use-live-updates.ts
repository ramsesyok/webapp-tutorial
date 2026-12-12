import { useQueryClient, type QueryClient, type QueryFilters } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import {
  getGetPlaceQueryKey, getGetRoutePlanQueryKey, getListAssignmentHistoryQueryKey,
  getListPlacesQueryKey, getListRoutePlansQueryKey, getGetPlaceImportQueryKey, getListPlaceImportsQueryKey,
} from './generated/places';
import { Notification as notificationSchema } from './generated/validation';
import { placeCatalogPaths } from './use-places';
import { sessionQueryKey } from './use-session';

const eventURL = '/api/events';
type Change = { type: 'places-refresh' } | {
  type: 'place-assignment-changed' | 'route-plan-approved' | 'route-plan-returned' | 'place-import-updated';
  resourceId: number;
};
type Connection = 'connecting' | 'connected' | 'reconnecting';

function parseNotification(data: string): Change | undefined {
  try {
    const result = notificationSchema.safeParse(JSON.parse(data));
    if (!result.success) return;
    const { type, resourceId } = result.data;
    if (type === 'places-refresh' && resourceId === undefined) return { type };
    if (type !== 'places-refresh' && resourceId !== undefined) return { type, resourceId };
  } catch {
    // JSONに変換できない通知は画面に反映しない。
  }
}

async function refreshQueries(client: QueryClient, filters: QueryFilters) {
  // 接続より前に開始したGETの応答を破棄し、保存後の状態を取得する。
  await client.cancelQueries(filters);
  await client.invalidateQueries(filters);
}

function refreshNotification(client: QueryClient, change: Change) {
  const [placeList] = getListPlacesQueryKey();
  if (change.type === 'places-refresh') {
    // 担当を外れたときは対象IDが届かないため、拠点の一覧・詳細・履歴を再確認する。
    return refreshQueries(client, {
      predicate: ({ queryKey: [path] }) => path === placeList ||
        (typeof path === 'string' && path.startsWith(placeList + '/')),
    });
  }
  if (change.type === 'place-import-updated') {
    const paths: readonly string[] = [
      ...placeCatalogPaths, getGetPlaceImportQueryKey(change.resourceId)[0], getListPlaceImportsQueryKey()[0],
    ];
    return refreshQueries(client, {
      predicate: ({ queryKey: [path] }) => typeof path === 'string' && paths.includes(path),
    });
  }
  const paths: string[] = change.type === 'place-assignment-changed'
    ? [...placeCatalogPaths, getGetPlaceQueryKey(change.resourceId)[0], getListAssignmentHistoryQueryKey(change.resourceId)[0]]
    : [getListRoutePlansQueryKey()[0], getGetRoutePlanQueryKey(change.resourceId)[0]];
  return refreshQueries(client, {
    predicate: ({ queryKey: [path] }) => typeof path === 'string' && paths.includes(path),
  });
}

export function useLiveUpdates() {
  const client = useQueryClient();
  const [connection, setConnection] = useState<Connection>('connecting');
  const [notifications, setNotifications] = useState<(Change & { key: number })[]>([]);

  useEffect(() => {
    let nextKey = 0;
    let source: EventSource;
    let retryTimer: number | undefined;

    function connect() {
      // Viteの開発プロキシと本番配信の両方で同一オリジンになり、ブラウザーがCookieを送る。
      source = new EventSource(eventURL);
      source.onopen = () => {
        setConnection('connected');
        // 初回と再接続で同じ処理を使う。非表示のキャッシュは次に開くときに再取得される。
        void refreshQueries(client, {
          predicate: ({ queryKey: [path] }) => path !== sessionQueryKey[0],
        });
      };
      source.onerror = () => {
        setConnection('reconnecting');
        // EventSourceのエラーからはHTTPステータスが読めないので、既存のセッションAPIで確認する。
        void client.invalidateQueries({ queryKey: sessionQueryKey, exact: true });
        // プロキシのエラー応答などでブラウザーが再接続を打ち切った場合だけ、接続を作り直す。
        if (source.readyState === EventSource.CLOSED) retryTimer = window.setTimeout(connect, 2000);
      };
      source.addEventListener('notification', (event: MessageEvent<string>) => {
        const change = parseNotification(event.data);
        if (!change) return;
        void refreshNotification(client, change);
        const entry = { ...change, key: nextKey++ };
        setNotifications((current) => {
          const previous = change.type === 'place-import-updated'
            ? current.filter((notice) => notice.type !== 'place-import-updated' || notice.resourceId !== change.resourceId)
            : current;
          return [entry, ...previous].slice(0, 3);
        });
      });
    }
    connect();
    // ログアウトやアンマウントで、自動再接続も終了する。
    return () => {
      window.clearTimeout(retryTimer);
      source.close();
    };
  }, [client]);

  return { connection, notifications };
}
