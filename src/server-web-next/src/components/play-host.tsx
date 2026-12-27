'use client';

import { useEffect, useRef } from 'react';
import { api, ClientError } from './client-api';
import { useDictionary } from './locale-provider';
import { errorMessage } from '@/lib/i18n';
import type { GameLoginTicket } from '@/lib/game-accounts';

interface TicketRequestMessage {
  type: 'request_login_ticket';
  requestId: string;
  cluster?: string;
  serverCode: number;
}

export function PlayHost({
  src,
  title,
  gameOrigin,
  cluster,
  accountId,
  accountSlot,
  viewportClassName,
  frameClassName,
}: {
  src: string;
  title: string;
  gameOrigin: string;
  cluster?: string;
  accountId: number;
  accountSlot: number;
  viewportClassName: string;
  frameClassName: string;
}) {
  const t = useDictionary();
  const iframeRef = useRef<HTMLIFrameElement>(null);

  useEffect(() => {
    function postToFrame(payload: unknown) {
      iframeRef.current?.contentWindow?.postMessage(payload, gameOrigin);
    }

    async function handleMessage(event: MessageEvent) {
      if (event.origin !== gameOrigin) return;
      if (event.source !== iframeRef.current?.contentWindow) return;
      const data = event.data as Partial<TicketRequestMessage> | null;
      if (!data || data.type !== 'request_login_ticket') return;
      if (typeof data.requestId !== 'string' || !data.requestId) return;
      const serverCode = Number(data.serverCode);
      if (!Number.isInteger(serverCode) || serverCode < 0 || serverCode > 65535) {
        postToFrame({
          type: 'login_ticket_result',
          requestId: data.requestId,
          ok: false,
          error: { code: 'INVALID_INPUT', message: t.errors.INVALID_INPUT },
        });
        return;
      }
      const targetCluster =
        typeof data.cluster === 'string' && data.cluster.trim().length > 0
          ? data.cluster.trim()
          : cluster;
      try {
        const issued = await api<GameLoginTicket>('game/tickets', 'POST', {
          ...(targetCluster ? { cluster: targetCluster } : {}),
          serverCode,
          accountId,
        });
        postToFrame({
          type: 'login_ticket_result',
          requestId: data.requestId,
          ok: true,
          data: {
            ...issued,
            accountSlot,
          },
        });
      } catch (failure) {
        const code =
          failure instanceof ClientError ? failure.code : 'GAME_UNAVAILABLE';
        const message =
          failure instanceof ClientError
            ? errorMessage(t, failure)
            : t.errors.GAME_UNAVAILABLE;
        postToFrame({
          type: 'login_ticket_result',
          requestId: data.requestId,
          ok: false,
          error: { code, message },
        });
      }
    }

    window.addEventListener('message', handleMessage);
    return () => {
      window.removeEventListener('message', handleMessage);
    };
  }, [accountId, accountSlot, cluster, gameOrigin, t]);

  return (
    <div className={viewportClassName}>
      <iframe
        ref={iframeRef}
        className={frameClassName}
        src={src}
        title={title}
        allow="fullscreen; autoplay; gamepad"
        referrerPolicy="strict-origin-when-cross-origin"
      />
    </div>
  );
}
