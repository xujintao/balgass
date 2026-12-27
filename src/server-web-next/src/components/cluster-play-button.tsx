'use client';

import Link from 'next/link';
import { useEffect, useRef, useState } from 'react';
import { api, ClientError } from './client-api';
import { useDictionary } from './locale-provider';
import { errorMessage } from '@/lib/i18n';
import type { GameAccount } from '@/lib/game-accounts';

const MAX_GAME_ACCOUNTS = 5;

type PopoverState =
  | { kind: 'idle' }
  | { kind: 'loading' }
  | { kind: 'unauthenticated' }
  | { kind: 'ready'; accounts: GameAccount[] }
  | { kind: 'error'; message: string };

export function ClusterPlayButton({
  clusterDomain,
  clusterName,
  canPlay,
}: {
  clusterDomain: string;
  clusterName: string;
  canPlay: boolean;
}) {
  const t = useDictionary();
  const rootRef = useRef<HTMLDivElement>(null);
  const [open, setOpen] = useState(false);
  const [state, setState] = useState<PopoverState>({ kind: 'idle' });
  const [creating, setCreating] = useState(false);
  const [createError, setCreateError] = useState('');

  useEffect(() => {
    if (!open) return;
    function onPointerDown(event: PointerEvent) {
      if (
        rootRef.current &&
        event.target instanceof Node &&
        !rootRef.current.contains(event.target)
      ) {
        setOpen(false);
      }
    }
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        setOpen(false);
      }
    }
    document.addEventListener('pointerdown', onPointerDown);
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('pointerdown', onPointerDown);
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [open]);

  async function fetchAccounts() {
    setCreateError('');
    setState({ kind: 'loading' });
    try {
      const accounts = await api<GameAccount[]>(
        `game/accounts?cluster=${encodeURIComponent(clusterDomain)}`,
      );
      setState({ kind: 'ready', accounts });
    } catch (failure) {
      if (failure instanceof ClientError && failure.code === 'UNAUTHENTICATED') {
        setState({ kind: 'unauthenticated' });
        return;
      }
      setState({
        kind: 'error',
        message:
          failure instanceof ClientError
            ? errorMessage(t, failure)
            : t.actionFailed,
      });
    }
  }

  function handleToggle() {
    if (!canPlay) return;
    const next = !open;
    setOpen(next);
    if (next) {
      void fetchAccounts();
    }
  }

  async function handleQuickCreate() {
    if (creating) return;
    setCreateError('');
    setCreating(true);
    try {
      await api('game/accounts', 'POST', { cluster: clusterDomain });
      const accounts = await api<GameAccount[]>(
        `game/accounts?cluster=${encodeURIComponent(clusterDomain)}`,
      );
      setState({ kind: 'ready', accounts });
    } catch (failure) {
      setCreateError(
        failure instanceof ClientError
          ? errorMessage(t, failure)
          : t.actionFailed,
      );
    } finally {
      setCreating(false);
    }
  }

  if (!canPlay) {
    return (
      <button
        type="button"
        className="cluster-play-trigger"
        disabled
        title={t.serverPlaySoon}
        aria-label={`${t.serverPlay} ${clusterName}`}
      >
        {t.serverPlay}
      </button>
    );
  }

  return (
    <div ref={rootRef} className="cluster-play-root">
      <button
        type="button"
        className="cluster-play-trigger"
        aria-expanded={open}
        aria-haspopup="dialog"
        aria-label={`${t.serverPlay} ${clusterName}`}
        onClick={handleToggle}
      >
        {t.serverPlay}
      </button>
      {open && (
        <div
          className="cluster-account-popover"
          role="dialog"
          aria-label={t.chooseGameAccount}
        >
          <p className="cluster-account-popover-title">{t.chooseGameAccount}</p>
          {state.kind === 'loading' && (
            <p className="cluster-account-popover-note">{t.loadingGameAccounts}</p>
          )}
          {state.kind === 'unauthenticated' && (
            <div className="cluster-account-popover-empty">
              <p className="cluster-account-popover-note">{t.loginToPlay}</p>
              <Link
                className="cluster-account-popover-link"
                href="/login"
                onClick={() => setOpen(false)}
              >
                {t.goToLogin}
              </Link>
            </div>
          )}
          {state.kind === 'error' && (
            <p role="alert" className="error">
              {state.message}
            </p>
          )}
          {state.kind === 'ready' && (
            <>
              <div className="cluster-account-icons">
                {state.accounts.map((account) => {
                  const query = new URLSearchParams({
                    cluster: clusterDomain,
                    accountId: String(account.id),
                  });
                  const charSummary =
                    account.characters.length > 0
                      ? account.characters
                          .map((ch) => `${ch.name} Lv.${ch.level}`)
                          .join(', ')
                      : t.noGameCharacters;
                  return (
                    <a
                      key={account.id}
                      className="cluster-account-icon-item"
                      href={`/play?${query.toString()}`}
                      target="_blank"
                      rel="noopener noreferrer"
                      title={`${t.gameAccountLabel(account.slot)} · ${charSummary}`}
                      aria-label={`${t.gameAccountLabel(account.slot)} (${charSummary})`}
                      onClick={() => setOpen(false)}
                    >
                      <span className="cluster-account-icon-glyph" aria-hidden="true">
                        <UserGlyph />
                        <span className="cluster-account-icon-slot">
                          {account.slot}
                        </span>
                      </span>
                      <span className="cluster-account-icon-meta">
                        {account.characters.length > 0
                          ? account.characters[0].name
                          : t.gameAccountLabel(account.slot)}
                      </span>
                    </a>
                  );
                })}
                {state.accounts.length < MAX_GAME_ACCOUNTS && (
                  <button
                    type="button"
                    className="cluster-account-icon-item cluster-account-icon-add"
                    disabled={creating}
                    title={t.quickCreateGameAccount}
                    aria-label={t.quickCreateGameAccount}
                    onClick={() => void handleQuickCreate()}
                  >
                    <span className="cluster-account-icon-glyph" aria-hidden="true">
                      +
                    </span>
                    <span className="cluster-account-icon-meta">
                      {creating ? t.creatingGameAccount : t.quickCreateGameAccount}
                    </span>
                  </button>
                )}
              </div>
              {createError && (
                <p role="alert" className="error">
                  {createError}
                </p>
              )}
            </>
          )}
        </div>
      )}
    </div>
  );
}

function UserGlyph() {
  return (
    <svg
      viewBox="0 0 24 24"
      width="18"
      height="18"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.9"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <circle cx="12" cy="8" r="3.6" />
      <path d="M5.5 19.5a6.5 6.5 0 0 1 13 0" />
    </svg>
  );
}
