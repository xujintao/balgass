import type { Metadata } from 'next';
import { connection } from 'next/server';
import { GameMapViewer } from '@/components/game-map-viewer';
import { isOptionalAdmin } from '@/lib/admin-users';
import { getGameMapNames } from '@/lib/game-config';
import { getDefaultGameServerEndpoint, getGameServerEndpoint } from '@/lib/game-servers';
import { siteDictionary } from '@/lib/i18n-server';
import styles from './watch.module.css';

type WatchSearchParams = Record<string, string | string[] | undefined>;

export async function generateMetadata(): Promise<Metadata> {
  const t = await siteDictionary();
  return { title: t.gameWatch };
}

export default async function WatchPage({
  searchParams,
}: {
  searchParams: Promise<WatchSearchParams>;
}) {
  await connection();
  const [t, params, includeLocal] = await Promise.all([
    siteDictionary(),
    searchParams,
    isOptionalAdmin(),
  ]);
  let maps: string[];
  try {
    maps = await getGameMapNames();
    if (maps.length === 0) throw new Error('No game maps configured');
  } catch (error) {
    console.error('Unable to load game maps:', error);
    return (
      <section className={styles.page}>
        <h1>{t.gameWatch}</h1>
        <p className="error" role="alert">{t.mapUnavailable}</p>
      </section>
    );
  }

  let websocketUrl: string | null = null;
  try {
    websocketUrl = await resolveWatchWebsocketUrl(params, includeLocal);
  } catch (error) {
    console.error('Unable to configure game watch WebSocket:', error);
  }

  return (
    <section className={styles.page}>
      <h1>{t.gameWatch}</h1>
      <GameMapViewer maps={maps} websocketUrl={websocketUrl} />
    </section>
  );
}

async function resolveWatchWebsocketUrl(
  params: WatchSearchParams,
  includeLocal: boolean,
): Promise<string | null> {
  const cluster = firstParam(params.cluster)?.trim();
  const serverParam = firstParam(params.server)?.trim();
  if (!cluster && !serverParam) {
    return (await getDefaultGameServerEndpoint()).watchWsUrl;
  }
  if (!cluster || !serverParam || !/^\d+$/.test(serverParam)) {
    return null;
  }
  const code = Number(serverParam);
  if (!Number.isInteger(code) || code < 0 || code > 65535) {
    return null;
  }
  return (await getGameServerEndpoint(code, cluster, { includeLocal })).watchWsUrl;
}

function firstParam(value: string | string[] | undefined): string | undefined {
  return Array.isArray(value) ? value[0] : value;
}
