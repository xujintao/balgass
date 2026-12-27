import type { Metadata } from 'next';
import Link from 'next/link';
import { connection } from 'next/server';
import { buildGamePlayUrl } from '@/lib/game-web';
import { siteDictionary, siteLocale } from '@/lib/i18n-server';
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
  const cluster = firstParam(params.cluster)?.trim() || undefined;
  const apiOrigin = parseAppOrigin(process.env.APP_ORIGIN);
  const src = buildGamePlayUrl({
    apiOrigin,
    cluster,
    locale,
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
    <div className={styles.viewport}>
      <iframe
        className={styles.frame}
        src={src}
        title={t.playFrameTitle}
        allow="fullscreen; autoplay; gamepad"
        referrerPolicy="strict-origin-when-cross-origin"
      />
    </div>
  );
}

function firstParam(value: string | string[] | undefined): string | undefined {
  return Array.isArray(value) ? value[0] : value;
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
