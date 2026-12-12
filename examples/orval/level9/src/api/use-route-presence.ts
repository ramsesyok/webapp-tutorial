import { useEffect, useRef, useState } from 'react';
import type { RoutePresenceMember } from './generated/places';
import { RoutePresenceSnapshot as snapshotSchema } from './generated/validation';

type Presence = {
  planId: number;
  status: 'connecting' | 'connected' | 'reconnecting';
  others: RoutePresenceMember[];
};

function shareFocus(socket: WebSocket | undefined, placeId: number | undefined) {
  if (socket?.readyState === WebSocket.OPEN) {
    socket.send(JSON.stringify({ type: 'focus', placeId: placeId ?? null }));
  }
}

export function useRoutePresence(planId: number | undefined, focus: number | undefined) {
  const connection = useRef<WebSocket>(undefined);
  const currentFocus = useRef<number>(undefined);
  const [presence, setPresence] = useState<Presence>();

  useEffect(() => {
    currentFocus.current = focus;
    shareFocus(connection.current, focus);
  }, [focus, planId]);

  useEffect(() => {
    if (planId === undefined) return;
    const id = planId;
    const url = new URL(`/api/route-plans/${id}/presence`, window.location.href);
    url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:';
    let disposed = false;
    let retry: number | undefined;

    function connect() {
      // 同一オリジンのWebSocketにも、レベル2で設定したCookieが送られる。
      const socket = new WebSocket(url);
      connection.current = socket;
      socket.onopen = () => {
        if (disposed) return;
        // 通信が戻ったら、まだ同じ訪問先を編集中であれば選択を送り直す。
        shareFocus(socket, currentFocus.current);
      };
      socket.onmessage = (event) => {
        if (disposed || typeof event.data !== 'string') return;
        try {
          const result = snapshotSchema.safeParse(JSON.parse(event.data));
          if (!result.success) return;
          const { selfId, members } = result.data;
          setPresence({ planId: id, status: 'connected', others: members.filter((peer) => peer.connectionId !== selfId) });
        } catch {
          // 形式が不正なメッセージでは画面の状態を更新しない。
        }
      };
      socket.onclose = () => {
        if (disposed) return;
        connection.current = undefined;
        setPresence({ planId: id, status: 'reconnecting', others: [] });
        retry = window.setTimeout(connect, 2000);
      };
    }

    setPresence({ planId: id, status: 'connecting', others: [] });
    connect();
    return () => {
      disposed = true;
      window.clearTimeout(retry);
      connection.current?.close();
      connection.current = undefined;
    };
  }, [planId]);

  return presence?.planId === planId ? presence : undefined;
}
