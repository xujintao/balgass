'use client';

import { useState } from 'react';
import { api, ClientError } from './client-api';
import { useDictionary, useLocale } from './locale-provider';
import { errorMessage } from '@/lib/i18n';
import type { ClusterGameAccounts, GameAccount } from '@/lib/game-accounts';

const MAX_GAME_ACCOUNTS = 5;
const MAX_CHARACTERS_PER_ACCOUNT = 5;

export function GameAccounts({ initial }: { initial: ClusterGameAccounts[] }) {
  const t = useDictionary();
  const locale = useLocale();
  const [groups, setGroups] = useState<ClusterGameAccounts[]>(initial);
  const [busyClusters, setBusyClusters] = useState<Record<string, boolean>>({});

  async function create(domain: string) {
    const target = groups.find((group) => group.cluster.domain === domain);
    if (
      !target ||
      busyClusters[domain] ||
      target.accounts === null ||
      target.accounts.length >= MAX_GAME_ACCOUNTS
    ) {
      return;
    }
    setBusyClusters((current) => ({ ...current, [domain]: true }));
    setGroups((current) =>
      current.map((group) =>
        group.cluster.domain === domain
          ? { ...group, errorCode: undefined }
          : group,
      ),
    );
    try {
      await api('game/accounts', 'POST', { cluster: domain });
      const next = await api<GameAccount[]>(
        `game/accounts?cluster=${encodeURIComponent(domain)}`,
      );
      setGroups((current) =>
        current.map((group) =>
          group.cluster.domain === domain
            ? { ...group, accounts: next, errorCode: undefined }
            : group,
        ),
      );
    } catch (failure) {
      const code = failure instanceof ClientError ? failure.code : '';
      setGroups((current) =>
        current.map((group) =>
          group.cluster.domain === domain
            ? { ...group, errorCode: code }
            : group,
        ),
      );
    } finally {
      setBusyClusters((current) => {
        const next = { ...current };
        delete next[domain];
        return next;
      });
    }
  }

  return (
    <section className="game-accounts">
      <h1>{t.gameAccounts}</h1>

      {groups.length === 0 ? (
        <div className="game-account-empty">
          <p>{t.homeClustersEmpty}</p>
        </div>
      ) : (
        <div className="game-cluster-groups">
          {groups.map(({ cluster, accounts, errorCode }) => {
            const busy = Boolean(busyClusters[cluster.domain]);
            const reachedLimit =
              accounts !== null && accounts.length >= MAX_GAME_ACCOUNTS;
            const headingId = `game-cluster-${cluster.domain.replace(/[^a-zA-Z0-9_-]/g, '_')}`;
            return (
              <section
                key={cluster.domain}
                className="game-cluster-group"
                aria-labelledby={headingId}
              >
                <div className="game-cluster-group-header">
                  <h2 id={headingId}>{cluster.name[locale]}</h2>
                  <button
                    type="button"
                    onClick={() => void create(cluster.domain)}
                    disabled={busy || accounts === null || reachedLimit}
                    title={
                      reachedLimit
                        ? t.gameAccountLimitReached(MAX_GAME_ACCOUNTS)
                        : undefined
                    }
                  >
                    {busy ? t.creatingGameAccount : t.createGameAccount}
                  </button>
                </div>

                {errorCode !== undefined && (
                  <p role="alert" className="error">
                    {errorCode
                      ? errorMessage(t, { code: errorCode })
                      : t.actionFailed}
                  </p>
                )}
                {reachedLimit && (
                  <p className="hint">
                    {t.gameAccountLimitReached(MAX_GAME_ACCOUNTS)}
                  </p>
                )}

                {accounts === null ? null : accounts.length === 0 ? (
                  <div className="game-account-empty">
                    <p>{t.noGameAccounts}</p>
                  </div>
                ) : (
                  <ul className="game-account-grid">
                    {accounts.map((account) => (
                      <li key={account.id} className="game-account-card">
                        <div className="game-account-card-head">
                          <span
                            className="game-account-badge"
                            aria-hidden="true"
                          >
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
                          <p className="game-account-empty-chars">
                            {t.noGameCharacters}
                          </p>
                        ) : (
                          <ul className="game-account-chars">
                            {account.characters.map((character) => (
                              <li key={character.name}>
                                {character.name} ·{' '}
                                {t.gameCharacterLevel(character.level)}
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
          })}
        </div>
      )}
    </section>
  );
}
