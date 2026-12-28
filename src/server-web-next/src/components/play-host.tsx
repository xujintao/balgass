'use client';

import { useEffect, useRef } from 'react';
import { api, ClientError } from './client-api';
import { useDictionary } from './locale-provider';
import { errorMessage } from '@/lib/i18n';
import type { GameAccount, GameLoginTicket } from '@/lib/game-accounts';

type HostRequestMessage = AccountsRequestMessage | TicketRequestMessage;

interface AccountsRequestMessage {
  type: 'request_game_accounts';
  requestId: string;
  cluster?: string;
}

interface TicketRequestMessage {
  type: 'request_login_ticket';
  requestId: string;
  cluster?: string;
  serverCode: number;
  accountId: number;
}

export function PlayHost({
  src,
  title,
  gameOrigin,
  cluster,
  viewportClassName,
  frameClassName,
}: {
  src: string;
  title: string;
  gameOrigin: string;
  cluster?: string;
  viewportClassName: string;
  frameClassName: string;
}) {
  const t = useDictionary();
  const iframeRef = useRef<HTMLIFrameElement>(null);

  useEffect(() => {
    window.addEventListener('message', handleMessage);
    return () => {
      window.removeEventListener('message', handleMessage);
    };

    async function handleMessage(event: MessageEvent) {
      if (event.origin !== gameOrigin) return;
      if (event.source !== iframeRef.current?.contentWindow) return;
      const data = event.data as Partial<HostRequestMessage> | null;
      if (!data || typeof data.type !== 'string') return;
      if (typeof data.requestId !== 'string' || !data.requestId) return;
      if (data.type === 'request_game_accounts') {
        await handleAccountsRequest(data.requestId, data.cluster);
      } else if (data.type === 'request_login_ticket') {
        await handleTicketRequest(data.requestId, data);
      }
    }

    async function handleAccountsRequest(
      requestId: string,
      requestedCluster?: string,
    ) {
      const targetCluster = resolveCluster(requestedCluster);
      try {
        const query = targetCluster
          ? `?cluster=${encodeURIComponent(targetCluster)}`
          : '';
        const accounts = await api<GameAccount[]>(`game/accounts${query}`);
        postToFrame({
          type: 'game_accounts_result',
          requestId,
          ok: true,
          data: { accounts },
        });
      } catch (failure) {
        postToFrame({
          type: 'game_accounts_result',
          requestId,
          ok: false,
          error: formatError(failure),
        });
      }
    }

    async function handleTicketRequest(
      requestId: string,
      data: Partial<TicketRequestMessage>,
    ) {
      const serverCode = Number(data.serverCode);
      const accountId = Number(data.accountId);
      if (
        !Number.isInteger(serverCode) ||
        serverCode < 0 ||
        serverCode > 65535 ||
        !Number.isSafeInteger(accountId) ||
        accountId <= 0
      ) {
        postToFrame({
          type: 'login_ticket_result',
          requestId,
          ok: false,
          error: { code: 'INVALID_INPUT', message: t.errors.INVALID_INPUT },
        });
        return;
      }
      const targetCluster = resolveCluster(data.cluster);
      try {
        const issued = await api<GameLoginTicket>('game/tickets', 'POST', {
          ...(targetCluster ? { cluster: targetCluster } : {}),
          serverCode,
          accountId,
        });
        postToFrame({
          type: 'login_ticket_result',
          requestId,
          ok: true,
          data: issued,
        });
      } catch (failure) {
        postToFrame({
          type: 'login_ticket_result',
          requestId,
          ok: false,
          error: formatError(failure),
        });
      }
    }

    function resolveCluster(rawCluster: unknown): string | undefined {
      return typeof rawCluster === 'string' && rawCluster.trim().length > 0
        ? rawCluster.trim()
        : cluster;
    }

    function formatError(failure: unknown): { code: string; message: string } {
      const code =
        failure instanceof ClientError ? failure.code : 'GAME_UNAVAILABLE';
      const message =
        failure instanceof ClientError
          ? errorMessage(t, failure)
          : t.errors.GAME_UNAVAILABLE;
      return { code, message };
    }

    function postToFrame(payload: unknown) {
      iframeRef.current?.contentWindow?.postMessage(payload, gameOrigin);
    }
  }, [cluster, gameOrigin, t]);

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
