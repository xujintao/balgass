import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import { AdminClusters } from '@/components/admin-clusters';
import { clusterText } from '@/lib/admin-clusters-i18n';
import { ApiError } from '@/lib/errors';
import { listAdminGameClusters } from '@/lib/game-clusters';
import { siteLocale } from '@/lib/i18n-server';
import { context } from '@/lib/session';
import styles from './clusters.module.css';

export const dynamic = 'force-dynamic';

export async function generateMetadata(): Promise<Metadata> {
  return { title: clusterText[await siteLocale()].title };
}

export default async function AdminClustersPage() {
  const t = clusterText[await siteLocale()];
  let clusters: Awaited<ReturnType<typeof listAdminGameClusters>>;
  try {
    clusters = await listAdminGameClusters(await context());
  } catch (error) {
    if (error instanceof ApiError && [401, 403].includes(error.status)) notFound();
    return (
      <section className={styles.page}>
        <h1>{t.title}</h1>
        <p role="alert" className={styles.error}>{t.unavailable}</p>
      </section>
    );
  }
  return <AdminClusters initial={clusters} />;
}
