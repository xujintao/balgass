import Link from 'next/link';
import { connection } from 'next/server';
import { listClusterGameServers, type ClusterGameServers } from '@/lib/game-servers';
import { getGameWebUrl } from '@/lib/game-web';
import { siteDictionary, siteLocale } from '@/lib/i18n-server';
import { itemDictionaries } from '@/lib/item-i18n';

export default async function Home() {
  await connection();
  const [locale, t] = await Promise.all([
    siteLocale(),
    siteDictionary(),
  ]);
  const itemT = itemDictionaries[locale];
  const canPlay = getGameWebUrl() !== null;
  const features = [
    { href: '/items', title: itemT.shopTitle, text: itemT.shopDescription, icon: <SwordIcon /> },
    { href: '/game/accounts', title: t.homeFeatureAccountsTitle, text: t.homeFeatureAccountsText, icon: <ShieldIcon /> },
  ];
  let clusters: ClusterGameServers[] | null = null;
  try {
    clusters = await listClusterGameServers();
  } catch (error) {
    console.error('Unable to load game clusters:', error);
  }
  return (
    <div className="home">
      <section className="hero">
        <span className="eyebrow">{t.homeEyebrow}</span>
        <h1>{t.homeTitle}</h1>
        <p>{t.homeText}</p>
        <div className="hero-actions">
          <Link className="button-link" href="/items">{itemT.browseItems}</Link>
          <Link className="button-link button-secondary" href="/orders">{itemT.orders}</Link>
        </div>
      </section>
      <section className="clusters-section" aria-label={t.homeClustersTitle}>
        {clusters === null ? (
          <div className="cluster-card cluster-empty-card">
            <p>{t.homeClustersUnavailable}</p>
          </div>
        ) : clusters.length === 0 ? (
          <div className="cluster-card cluster-empty-card">
            <p>{t.homeClustersEmpty}</p>
          </div>
        ) : (
          <div className="cluster-grid">
            {clusters.map(({ cluster, servers }) => (
              <article key={cluster.domain} className="cluster-card">
                <h2 className="cluster-name">{cluster.name[locale]}</h2>
                {servers === null ? (
                  <p>{t.homeServersUnavailable}</p>
                ) : servers.length === 0 ? (
                  <p>{t.homeServersEmpty}</p>
                ) : (
                  <ul className="server-list">
                    {servers.map((server) => {
                      const filled = Math.min(10, Math.ceil(server.percent / 10));
                      const lineName = t.serverLine(server.code + 1);
                      const loadLabel = `${t.serverLoad} ${server.percent}%`;
                      const playQuery = new URLSearchParams({
                        cluster: cluster.domain,
                      });
                      const watchQuery = new URLSearchParams({
                        cluster: cluster.domain,
                        server: String(server.code),
                      });
                      return (
                        <li key={server.code} className="server-item">
                          <span className="server-item-name">
                            <span className="server-status-dot" aria-hidden="true" />
                            <strong className="server-name">{lineName}</strong>
                          </span>
                          <span
                            className="server-load-cells"
                            role="img"
                            aria-label={loadLabel}
                            title={loadLabel}
                          >
                            {Array.from({ length: 10 }, (_, index) => (
                              <span
                                key={index}
                                className={
                                  index < filled
                                    ? 'server-load-cell server-load-cell-filled'
                                    : 'server-load-cell'
                                }
                                aria-hidden="true"
                              />
                            ))}
                          </span>
                          <span className={server.nonPvp ? 'server-mode server-mode-safe' : 'server-mode'}>
                            {server.nonPvp ? t.serverModeNonPvp : t.serverModePvp}
                          </span>
                          <div className="server-item-actions">
                            {canPlay ? (
                              <Link
                                className="server-action-link server-action-play"
                                href={`/play?${playQuery.toString()}`}
                                target="_blank"
                                rel="noopener noreferrer"
                                aria-label={`${t.serverPlay} ${lineName}`}
                              >
                                {t.serverPlay}
                              </Link>
                            ) : (
                              <button
                                type="button"
                                className="server-action-link server-action-play"
                                disabled
                                title={t.serverPlaySoon}
                                aria-label={`${t.serverPlay} ${lineName}`}
                              >
                                {t.serverPlay}
                              </button>
                            )}
                            <Link
                              className="server-action-link server-action-watch"
                              href={`/watch?${watchQuery.toString()}`}
                              target="_blank"
                              rel="noopener noreferrer"
                              aria-label={`${t.serverWatch} ${lineName}`}
                            >
                              {t.serverWatch}
                            </Link>
                          </div>
                        </li>
                      );
                    })}
                  </ul>
                )}
              </article>
            ))}
          </div>
        )}
      </section>
      <section className="features">
        {features.map((feature) => (
          <Link key={feature.href} className="feature" href={feature.href}>
            <span className="feature-icon">{feature.icon}</span>
            <h2>{feature.title}</h2>
            <p>{feature.text}</p>
          </Link>
        ))}
      </section>
    </div>
  );
}

function Icon({ children }: { children: React.ReactNode }) {
  return (
    <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      {children}
    </svg>
  );
}
function SwordIcon() {
  return <Icon><path d="M14.5 3H21v6.5L10 20.5 3.5 14z" /><path d="m6 17-3 3M8.5 12.5l3 3" /></Icon>;
}
function ShieldIcon() {
  return <Icon><path d="M12 3 4.5 6v5.5c0 4.5 3.2 8.2 7.5 9.5 4.3-1.3 7.5-5 7.5-9.5V6z" /><path d="m9 12 2 2 4-4" /></Icon>;
}
