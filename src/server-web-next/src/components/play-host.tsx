'use client';

import { useEffect, useRef, useState, useSyncExternalStore } from 'react';
import styles from '@/app/play/play.module.css';
import type { GameAccount, GameLoginTicket } from '@/lib/game-accounts';
import {
  detectPlayCornerAction,
  isStandaloneDisplayMode,
  type PlayCornerAction,
} from '@/lib/game-web';
import { errorMessage } from '@/lib/i18n';
import { api, ClientError } from './client-api';
import { useDictionary } from './locale-provider';

type HostRequestMessage =
  | AccountsRequestMessage
  | TicketRequestMessage
  | ExitRequestMessage
  | HomeRequestMessage;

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

interface ExitRequestMessage {
  type: 'request_exit';
}

interface HomeRequestMessage {
  type: 'request_home';
}

interface FullscreenDocument extends Document {
  webkitFullscreenEnabled?: boolean;
  webkitFullscreenElement?: Element | null;
  webkitExitFullscreen?: () => Promise<void> | void;
}

interface FullscreenElement extends HTMLElement {
  webkitRequestFullscreen?: () => Promise<void> | void;
}

interface AudioSessionNavigator extends Navigator {
  audioSession?: { type: string };
}

export function PlayHost({
  src,
  title,
  gameOrigin,
  cluster,
}: {
  src: string;
  title: string;
  gameOrigin: string;
  cluster?: string;
}) {
  const t = useDictionary();
  const viewportRef = useRef<HTMLDivElement>(null);
  const iframeRef = useRef<HTMLIFrameElement>(null);
  const [guideOpen, setGuideOpen] = useState(false);
  const [exited, setExited] = useState(false);
  const cornerAction = useSyncExternalStore(
    subscribePlayCorner,
    getPlayCornerSnapshot,
    getServerCornerSnapshot,
  );
  const showGuide = !exited && guideOpen && cornerAction === 'ios-pwa-guide';

  useEffect(() => {
    const session = (navigator as AudioSessionNavigator).audioSession;
    if (!session) return;
    const prev = session.type;
    session.type = 'playback';
    return () => {
      if (session.type === 'playback') session.type = prev;
    };
  }, []);

  // Force WebKit in iOS standalone PWA to rebuild cross-origin iframe hit-testing after rotation.
  useEffect(() => {
    if (!isStandaloneDisplayMode()) return;
    let timer = 0;
    let raf = 0;
    const media =
      typeof window.matchMedia === 'function'
        ? window.matchMedia('(orientation: portrait)')
        : null;
    const scheduleReflow = () => {
      window.clearTimeout(timer);
      window.cancelAnimationFrame(raf);
      timer = window.setTimeout(() => {
        window.scrollTo(0, 0);
        const frame = iframeRef.current;
        if (!frame) return;
        frame.style.height = 'calc(100% - 1px)';
        void frame.offsetHeight;
        raf = window.requestAnimationFrame(() => {
          if (iframeRef.current === frame) {
            frame.style.height = '';
          }
          frame.focus({ preventScroll: true });
        });
      }, 250);
    };
    window.addEventListener('orientationchange', scheduleReflow);
    media?.addEventListener?.('change', scheduleReflow);
    return () => {
      window.clearTimeout(timer);
      window.cancelAnimationFrame(raf);
      window.removeEventListener('orientationchange', scheduleReflow);
      media?.removeEventListener?.('change', scheduleReflow);
    };
  }, []);

  useEffect(() => {
    window.addEventListener('message', handleMessage);
    return () => {
      window.removeEventListener('message', handleMessage);
    };

    async function handleMessage(event: MessageEvent) {
      if (event.origin !== gameOrigin) return;
      if (event.source !== iframeRef.current?.contentWindow) return;
      const data = event.data as HostRequestMessage | null;
      if (!data || typeof data.type !== 'string') return;
      if (data.type === 'request_exit') {
        handleExitRequest();
        return;
      }
      if (data.type === 'request_home') {
        window.location.replace('/');
        return;
      }
      if (data.type === 'request_game_accounts') {
        if (typeof data.requestId !== 'string' || !data.requestId) return;
        await handleAccountsRequest(data.requestId, data.cluster);
      } else if (data.type === 'request_login_ticket') {
        if (typeof data.requestId !== 'string' || !data.requestId) return;
        await handleTicketRequest(data.requestId, data);
      }
    }

    function handleExitRequest() {
      setExited(true);
      setGuideOpen(false);
      const doc = document as FullscreenDocument;
      if (doc.fullscreenElement && typeof doc.exitFullscreen === 'function') {
        void doc.exitFullscreen().catch(() => {});
      } else if (
        doc.webkitFullscreenElement &&
        typeof doc.webkitExitFullscreen === 'function'
      ) {
        void Promise.resolve(doc.webkitExitFullscreen()).catch(() => {});
      }
      window.close();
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

  useEffect(() => {
    if (!showGuide) return;
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setGuideOpen(false);
        iframeRef.current?.focus();
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => {
      window.removeEventListener('keydown', handleKeyDown);
    };
  }, [showGuide]);

  function handleEnterFullscreen() {
    const viewport = viewportRef.current as FullscreenElement | null;
    if (!viewport) return;
    const request = viewport.requestFullscreen
      ? viewport.requestFullscreen()
      : viewport.webkitRequestFullscreen?.();
    void Promise.resolve(request)
      .then(() => {
        iframeRef.current?.focus();
      })
      .catch(() => {});
  }

  function handleCloseGuide() {
    setGuideOpen(false);
    iframeRef.current?.focus();
  }

  return (
    <div ref={viewportRef} className={styles.viewport}>
      <iframe
        ref={iframeRef}
        className={styles.frame}
        src={src}
        title={title}
        allow="fullscreen; autoplay; gamepad"
        referrerPolicy="strict-origin-when-cross-origin"
      />
      {!exited && cornerAction === 'fullscreen' ? (
        <button
          type="button"
          className={styles.cornerAction}
          onClick={handleEnterFullscreen}
          aria-label={t.playEnterFullscreen}
          title={t.playEnterFullscreen}
        >
          <FullscreenIcon />
        </button>
      ) : !exited && cornerAction === 'ios-pwa-guide' ? (
        <button
          type="button"
          className={styles.cornerAction}
          onClick={() => setGuideOpen(true)}
          aria-label={t.playEnterFullscreen}
          title={t.playEnterFullscreen}
          aria-haspopup="dialog"
          aria-expanded={showGuide}
        >
          <FullscreenIcon />
        </button>
      ) : null}
      {showGuide ? (
        <div
          className={styles.guideBackdrop}
          onClick={(event) => {
            if (event.target === event.currentTarget) handleCloseGuide();
          }}
        >
          <div
            className={styles.guideDialog}
            role="dialog"
            aria-modal="true"
            aria-labelledby="play-ios-guide-title"
          >
            <h2 id="play-ios-guide-title">{t.playIosFullscreenTitle}</h2>
            <ol className={styles.guideSteps}>
              <li>
                {t.playIosFullscreenStepShare[0]}
                <ShareIcon className={styles.guideInlineIcon} />
                {t.playIosFullscreenStepShare[1]}
              </li>
              <li>{t.playIosFullscreenStepLaunch}</li>
            </ol>
            <button
              type="button"
              className={styles.guideClose}
              onClick={handleCloseGuide}
            >
              {t.playClose}
            </button>
          </div>
        </div>
      ) : null}
    </div>
  );
}

function getServerCornerSnapshot(): PlayCornerAction {
  return 'hidden';
}

function getPlayCornerSnapshot(): PlayCornerAction {
  if (typeof document === 'undefined') return 'hidden';
  const doc = document as FullscreenDocument;
  if (doc.fullscreenElement || doc.webkitFullscreenElement) {
    return 'hidden';
  }
  const root = document.documentElement as FullscreenElement;
  const fullscreenEnabled =
    Boolean(doc.fullscreenEnabled || doc.webkitFullscreenEnabled) &&
    (typeof root.requestFullscreen === 'function' ||
      typeof root.webkitRequestFullscreen === 'function');
  return detectPlayCornerAction({
    fullscreenEnabled,
    standalone: isStandaloneDisplayMode(),
    userAgent: typeof navigator === 'undefined' ? '' : navigator.userAgent,
  });
}

function subscribePlayCorner(onStoreChange: () => void): () => void {
  document.addEventListener('fullscreenchange', onStoreChange);
  document.addEventListener('webkitfullscreenchange', onStoreChange);
  const media =
    typeof window.matchMedia === 'function'
      ? window.matchMedia('(display-mode: standalone)')
      : null;
  media?.addEventListener?.('change', onStoreChange);
  return () => {
    document.removeEventListener('fullscreenchange', onStoreChange);
    document.removeEventListener('webkitfullscreenchange', onStoreChange);
    media?.removeEventListener?.('change', onStoreChange);
  };
}

function FullscreenIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      width="17"
      height="17"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M8 3H5a2 2 0 0 0-2 2v3" />
      <path d="M16 3h3a2 2 0 0 1 2 2v3" />
      <path d="M8 21H5a2 2 0 0 1-2-2v-3" />
      <path d="M16 21h3a2 2 0 0 0 2-2v-3" />
    </svg>
  );
}

function ShareIcon({ className }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="4 1 16 22"
      width="11"
      height="15"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M12 3v12" />
      <path d="m8 7 4-4 4 4" />
      <path d="M5 12v7a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-7" />
    </svg>
  );
}
