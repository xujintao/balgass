import type { Metadata } from 'next';
import Link from 'next/link';
import { connection } from 'next/server';
import { PlayHost } from '@/components/play-host';
import { SessionRecovery } from '@/components/session-recovery';
import { ApiError } from '@/lib/errors';
import { listGameAccounts, type GameAccount } from '@/lib/game-accounts';
import { getDefaultGameCluster } from '@/lib/game-clusters';
import { buildGamePlayUrl, getGameWebOrigin } from '@/lib/game-web';
import { errorMessage } from '@/lib/i18n';
import { siteDictionary, siteLocale } from '@/lib/i18n-server';
import { context } from '@/lib/session';
import styles from './play.module.css';

type PlaySearchParams = Record<string, string | string[] | undefined>;

export async function generateMetadata(): Promise<Metadata> {
  const t = await siteDictionary();
  return { title: t.gamePlay };
}

export default async function PlayPage({
  searchParams,
}: {
  searchParams: Promise<PlaySearchParams>;
}) {
  await connection();
  const [locale, t, params] = await Promise.all([
    siteLocale(),
    siteDictionary(),
    searchParams,
  ]);
  const gameOrigin = getGameWebOrigin();
  if (!gameOrigin) {
    return (
      <div className={styles.unavailableWrap}>
        <section className={styles.unavailable}>
          <h1>{t.gamePlay}</h1>
          <p>{t.playUnavailable}</p>
          <Link className="button-link" href="/">
            {t.playBackHome}
          </Link>
        </section>
      </div>
    );
  }

  let ctx: Awaited<ReturnType<typeof context>>;
  try {
    ctx = await context();
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      return (
        <div className={styles.unavailableWrap}>
          <SessionRecovery />
        </div>
      );
    }
    return (
      <div className={styles.unavailableWrap}>
        <section className={styles.unavailable}>
          <h1>{t.gamePlay}</h1>
          <p role="alert" className="error">
            {error instanceof ApiError
              ? errorMessage(t, error)
              : t.serviceUnavailable}
          </p>
          <Link className="button-link" href="/">
            {t.playBackHome}
          </Link>
        </section>
      </div>
    );
  }

  const requestedCluster = firstParam(params.cluster)?.trim() || undefined;
  const requestedAccountId = parseAccountId(firstParam(params.accountId));
  let resolvedCluster = requestedCluster;
  if (!resolvedCluster) {
    try {
      resolvedCluster = (await getDefaultGameCluster())?.domain ?? undefined;
    } catch {
      resolvedCluster = undefined;
    }
  }

  let accounts: GameAccount[];
  try {
    accounts = await listGameAccounts(ctx, resolvedCluster);
  } catch (error) {
    return (
      <div className={styles.unavailableWrap}>
        <section className={styles.unavailable}>
          <h1>{t.gamePlay}</h1>
          <p role="alert" className="error">
            {error instanceof ApiError
              ? errorMessage(t, error)
              : t.serviceUnavailable}
          </p>
          <Link className="button-link" href="/">
            {t.playBackHome}
          </Link>
        </section>
      </div>
    );
  }

  const selectedAccount =
    requestedAccountId !== undefined
      ? accounts.find((item) => item.id === requestedAccountId)
      : accounts[0];

  if (!selectedAccount) {
    return (
      <div className={styles.unavailableWrap}>
        <section className={styles.unavailable}>
          <h1>{t.gamePlay}</h1>
          <p>{t.playAccountRequired}</p>
          <div className="hero-actions">
            <Link className="button-link" href="/game/accounts">
              {t.goToGameAccounts}
            </Link>
            <Link className="button-link button-secondary" href="/">
              {t.playBackHome}
            </Link>
          </div>
        </section>
      </div>
    );
  }

  const apiOrigin = parseAppOrigin(process.env.APP_ORIGIN);
  const src = buildGamePlayUrl({
    apiOrigin,
    cluster: resolvedCluster,
    locale,
    accountSlot: selectedAccount.slot,
    hostOrigin: apiOrigin,
  });

  if (!src) {
    return (
      <div className={styles.unavailableWrap}>
        <section className={styles.unavailable}>
          <h1>{t.gamePlay}</h1>
          <p>{t.playUnavailable}</p>
          <Link className="button-link" href="/">
            {t.playBackHome}
          </Link>
        </section>
      </div>
    );
  }

  return (
    <PlayHost
      src={src}
      title={t.playFrameTitle}
      gameOrigin={gameOrigin}
      cluster={resolvedCluster}
      accountId={selectedAccount.id}
      accountSlot={selectedAccount.slot}
      viewportClassName={styles.viewport}
      frameClassName={styles.frame}
    />
  );
}

function firstParam(value: string | string[] | undefined): string | undefined {
  return Array.isArray(value) ? value[0] : value;
}

function parseAccountId(raw: string | undefined): number | undefined {
  const value = raw?.trim();
  if (!value || !/^[1-9][0-9]*$/.test(value)) return undefined;
  const num = Number(value);
  return Number.isSafeInteger(num) && num > 0 ? num : undefined;
}

function parseAppOrigin(raw: string | undefined): string | undefined {
  const value = raw?.trim();
  if (!value) return undefined;
  try {
    const parsed = new URL(value);
    if (parsed.origin !== value) return undefined;
    return parsed.origin;
  } catch {
    return undefined;
  }
}
