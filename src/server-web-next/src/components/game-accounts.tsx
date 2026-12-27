'use client';

import { useState } from 'react';
import { api, ClientError } from './client-api';
import { useDictionary, useLocale } from './locale-provider';
import { errorMessage } from '@/lib/i18n';
import type { GameAccount } from '@/lib/game-accounts';
import type { PublicGameCluster } from '@/lib/game-clusters';

const MAX_GAME_ACCOUNTS = 5;
const MAX_CHARACTERS_PER_ACCOUNT = 5;

export function GameAccounts({
  initial,
  clusters,
  initialCluster,
}: {
  initial: GameAccount[];
  clusters: PublicGameCluster[];
  initialCluster: string;
}) {
  const t = useDictionary();
  const locale = useLocale();
  const [selectedCluster, setSelectedCluster] = useState(initialCluster);
  const [accounts, setAccounts] = useState<GameAccount[]>(initial);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [switching, setSwitching] = useState(false);

  const reachedLimit = accounts.length >= MAX_GAME_ACCOUNTS;

  async function loadClusterAccounts(domain: string) {
    setError('');
    setSwitching(true);
    try {
      const query = domain ? `?cluster=${encodeURIComponent(domain)}` : '';
      const next = await api<GameAccount[]>(`game/accounts${query}`);
      setSelectedCluster(domain);
      setAccounts(next);
    } catch (failure) {
      setError(
        failure instanceof ClientError
          ? errorMessage(t, failure)
          : t.actionFailed,
      );
    } finally {
      setSwitching(false);
    }
  }

  async function create() {
    if (busy || switching || reachedLimit) return;
    setError('');
    setBusy(true);
    try {
      const payload = selectedCluster ? { cluster: selectedCluster } : {};
      await api('game/accounts', 'POST', payload);
      const query = selectedCluster
        ? `?cluster=${encodeURIComponent(selectedCluster)}`
        : '';
      setAccounts(await api<GameAccount[]>(`game/accounts${query}`));
    } catch (failure) {
      setError(
        failure instanceof ClientError
          ? errorMessage(t, failure)
          : t.actionFailed,
      );
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="game-accounts">
      <div className="game-accounts-header">
        <div>
          <h1>{t.gameAccounts}</h1>
          <p className="game-accounts-quota">
            {t.myGameAccounts} ·{' '}
            <strong>{t.gameAccountsQuota(accounts.length, MAX_GAME_ACCOUNTS)}</strong>
          </p>
        </div>
        <div className="game-accounts-toolbar">
          {clusters.length > 1 && (
            <label className="game-cluster-select">
              <span className="sr-only">{t.selectCluster}</span>
              <select
                value={selectedCluster}
                disabled={busy || switching}
                onChange={(event) => void loadClusterAccounts(event.target.value)}
              >
                {clusters.map((cluster) => (
                  <option key={cluster.domain} value={cluster.domain}>
                    {cluster.name[locale]}
                  </option>
                ))}
              </select>
            </label>
          )}
          <button
            type="button"
            onClick={() => void create()}
            disabled={busy || switching || reachedLimit}
            title={
              reachedLimit
                ? t.gameAccountLimitReached(MAX_GAME_ACCOUNTS)
                : undefined
            }
          >
            {busy ? t.creatingGameAccount : t.createGameAccount}
          </button>
        </div>
      </div>

      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
      {reachedLimit && (
        <p className="hint">{t.gameAccountLimitReached(MAX_GAME_ACCOUNTS)}</p>
      )}

      {accounts.length === 0 ? (
        <div className="game-account-empty">
          <p>{t.noGameAccounts}</p>
        </div>
      ) : (
        <ul className="game-account-grid">
          {accounts.map((account) => (
            <li key={account.id} className="game-account-card">
              <div className="game-account-card-head">
                <span className="game-account-badge" aria-hidden="true">
                  {account.slot}
                </span>
                <div>
                  <strong>{t.gameAccountLabel(account.slot)}</strong>
                  <span className="game-account-char-count">
                    {t.gameAccountCharactersQuota(
                      account.characters.length,
                      MAX_CHARACTERS_PER_ACCOUNT,
                    )}
                  </span>
                </div>
              </div>
              {account.characters.length === 0 ? (
                <p className="game-account-empty-chars">{t.noGameCharacters}</p>
              ) : (
                <ul className="game-account-chars">
                  {account.characters.map((character) => (
                    <li key={character.name}>
                      {character.name} · {t.gameCharacterLevel(character.level)}
                    </li>
                  ))}
                </ul>
              )}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
