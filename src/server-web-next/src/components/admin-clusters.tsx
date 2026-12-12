'use client';
import { useEffect, useRef, useState } from 'react';
import { useRouter } from 'next/navigation';
import { api, ClientError } from './client-api';
import { useLocale } from './locale-provider';
import { clusterText } from '@/lib/admin-clusters-i18n';
import {
  deriveClusterEndpoints,
  normalizeClusterDomain,
} from '@/lib/game-cluster-endpoints';
import type { AdminGameCluster } from '@/lib/game-clusters';
import { formatDateTime } from '@/lib/i18n';
import styles from '@/app/admin/clusters/clusters.module.css';

type FormState = {
  id: string | null;
  nameZh: string;
  nameEn: string;
  nameEs: string;
  domain: string;
  caddyUser: string;
  caddyPassword: string;
  clearPassword: boolean;
  hasExistingPassword: boolean;
  isDefault: boolean;
};

function emptyForm(makeDefault: boolean): FormState {
  return {
    id: null,
    nameZh: '',
    nameEn: '',
    nameEs: '',
    domain: '',
    caddyUser: '',
    caddyPassword: '',
    clearPassword: false,
    hasExistingPassword: false,
    isDefault: makeDefault,
  };
}

function formFromCluster(cluster: AdminGameCluster): FormState {
  return {
    id: cluster.id,
    nameZh: cluster.name['zh-CN'],
    nameEn: cluster.name.en,
    nameEs: cluster.name.es,
    domain: cluster.domain,
    caddyUser: cluster.caddyUser ?? '',
    caddyPassword: '',
    clearPassword: false,
    hasExistingPassword: cluster.hasCaddyPassword,
    isDefault: cluster.isDefault,
  };
}

function sortClusters(items: AdminGameCluster[]): AdminGameCluster[] {
  return [...items].sort((a, b) => {
    if (a.isDefault !== b.isDefault) return a.isDefault ? -1 : 1;
    return a.createdAt.localeCompare(b.createdAt) || a.id.localeCompare(b.id);
  });
}

export function AdminClusters({ initial }: { initial: AdminGameCluster[] }) {
  const locale = useLocale();
  const t = clusterText[locale];
  const router = useRouter();
  const [clusters, setClusters] = useState<AdminGameCluster[]>(initial);
  const [form, setForm] = useState<FormState | null>(null);
  const [busy, setBusy] = useState<string | null>(null);
  const [announcement, setAnnouncement] = useState('');
  const [error, setError] = useState('');
  const announcementTimer = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => () => {
    if (announcementTimer.current) clearTimeout(announcementTimer.current);
  }, []);

  function announce(message: string) {
    if (announcementTimer.current) clearTimeout(announcementTimer.current);
    setAnnouncement(message);
    announcementTimer.current = setTimeout(() => {
      setAnnouncement('');
      announcementTimer.current = null;
    }, 3000);
  }

  function mapError(cause: unknown): string {
    if (cause instanceof ClientError) {
      if (cause.code === 'CLUSTER_DOMAIN_TAKEN') return t.domainTaken;
      if (cause.code === 'INVALID_INPUT') return t.invalidInput;
    }
    return t.unavailable;
  }

  async function submitForm(event: React.FormEvent) {
    event.preventDefault();
    if (!form) return;
    setError('');
    const normalizedDomain = normalizeClusterDomain(form.domain);
    if (!normalizedDomain) {
      setError(t.invalidDomain);
      return;
    }
    const payload: Record<string, unknown> = {
      name: {
        'zh-CN': form.nameZh.trim(),
        en: form.nameEn.trim(),
        es: form.nameEs.trim(),
      },
      domain: normalizedDomain,
      caddyUser: form.caddyUser.trim() ? form.caddyUser.trim() : null,
      isDefault: form.isDefault,
    };
    if (form.id === null) {
      if (form.caddyPassword) payload.caddyPassword = form.caddyPassword;
    } else if (form.clearPassword) {
      payload.caddyPassword = null;
    } else if (form.caddyPassword) {
      payload.caddyPassword = form.caddyPassword;
    }

    setBusy(form.id ?? 'create');
    try {
      const saved = form.id === null
        ? await api<AdminGameCluster>('admin/clusters', 'POST', payload)
        : await api<AdminGameCluster>(`admin/clusters/${form.id}`, 'PATCH', payload);
      setClusters((current) => {
        const cleared = saved.isDefault
          ? current.map((item) => ({ ...item, isDefault: false }))
          : current;
        const next = form.id === null
          ? [...cleared, saved]
          : cleared.map((item) => (item.id === saved.id ? saved : item));
        return sortClusters(next);
      });
      announce(form.id === null ? t.created : t.updated);
      setForm(null);
      router.refresh();
    } catch (cause) {
      setError(mapError(cause));
    } finally {
      setBusy(null);
    }
  }

  async function setDefault(cluster: AdminGameCluster) {
    if (cluster.isDefault) return;
    setBusy(cluster.id);
    setError('');
    try {
      const saved = await api<AdminGameCluster>(`admin/clusters/${cluster.id}`, 'PATCH', {
        isDefault: true,
      });
      setClusters((current) =>
        sortClusters(
          current.map((item) =>
            item.id === saved.id ? saved : { ...item, isDefault: false },
          ),
        ),
      );
      announce(t.defaultChanged);
      router.refresh();
    } catch (cause) {
      setError(mapError(cause));
    } finally {
      setBusy(null);
    }
  }

  async function removeCluster(cluster: AdminGameCluster) {
    if (!window.confirm(t.confirmDelete(cluster.name[locale]))) return;
    setBusy(cluster.id);
    setError('');
    try {
      await api(`admin/clusters/${cluster.id}`, 'DELETE');
      setClusters((current) => current.filter((item) => item.id !== cluster.id));
      if (form?.id === cluster.id) setForm(null);
      announce(t.deleted);
      router.refresh();
    } catch (cause) {
      setError(mapError(cause));
    } finally {
      setBusy(null);
    }
  }

  const previewDomain = form ? normalizeClusterDomain(form.domain) : null;
  const previewEndpoints = previewDomain ? deriveClusterEndpoints(previewDomain) : null;

  return (
    <section className={styles.page}>
      <div className={styles.header}>
        <h1>{t.title}</h1>
        <button
          type="button"
          className={styles.primaryButton}
          disabled={busy !== null}
          onClick={() => {
            setError('');
            setForm(emptyForm(clusters.length === 0));
          }}
        >
          {t.addCluster}
        </button>
      </div>
      <div className={styles.toast} data-visible={Boolean(announcement)} role="status">
        {announcement}
      </div>
      {error && <p role="alert" className={styles.error}>{error}</p>}

      {form && (
        <form className={`${styles.card} ${styles.formCard}`} onSubmit={submitForm}>
          <h2>{form.id === null ? t.createTitle : t.editTitle}</h2>
          <div className={styles.gridThree}>
            <div className={styles.field}>
              <label htmlFor="cluster-name-zh">{t.nameZh}</label>
              <input
                id="cluster-name-zh"
                required
                maxLength={64}
                value={form.nameZh}
                onChange={(event) => setForm({ ...form, nameZh: event.target.value })}
                placeholder="国际服"
              />
            </div>
            <div className={styles.field}>
              <label htmlFor="cluster-name-en">{t.nameEn}</label>
              <input
                id="cluster-name-en"
                required
                maxLength={64}
                value={form.nameEn}
                onChange={(event) => setForm({ ...form, nameEn: event.target.value })}
                placeholder="Global"
              />
            </div>
            <div className={styles.field}>
              <label htmlFor="cluster-name-es">{t.nameEs}</label>
              <input
                id="cluster-name-es"
                required
                maxLength={64}
                value={form.nameEs}
                onChange={(event) => setForm({ ...form, nameEs: event.target.value })}
                placeholder="Global"
              />
            </div>
          </div>

          <div className={styles.gridTwo}>
            <div className={styles.field}>
              <label htmlFor="cluster-domain">{t.domain}</label>
              <input
                id="cluster-domain"
                required
                maxLength={253}
                value={form.domain}
                onChange={(event) => setForm({ ...form, domain: event.target.value })}
                placeholder="game.r2f2.com"
              />
              <p className={styles.hint}>{t.domainHint}</p>
            </div>
            <div className={styles.field}>
              <label htmlFor="cluster-caddy-user">{t.caddyUser}</label>
              <input
                id="cluster-caddy-user"
                maxLength={128}
                autoComplete="off"
                value={form.caddyUser}
                onChange={(event) => setForm({ ...form, caddyUser: event.target.value })}
                placeholder="nextjs"
              />
            </div>
          </div>

          <div className={styles.gridTwo}>
            <div className={styles.field}>
              <label htmlFor="cluster-caddy-password">{t.caddyPassword}</label>
              <input
                id="cluster-caddy-password"
                type="password"
                maxLength={256}
                autoComplete="new-password"
                disabled={form.clearPassword}
                value={form.caddyPassword}
                onChange={(event) => setForm({ ...form, caddyPassword: event.target.value })}
                placeholder={form.id !== null && form.hasExistingPassword ? t.caddyPasswordKeepHint : ''}
              />
              {form.id !== null && form.hasExistingPassword && (
                <label className={styles.checkboxRow}>
                  <input
                    type="checkbox"
                    checked={form.clearPassword}
                    onChange={(event) =>
                      setForm({
                        ...form,
                        clearPassword: event.target.checked,
                        caddyPassword: event.target.checked ? '' : form.caddyPassword,
                      })
                    }
                  />
                  <span>{t.clearPassword}</span>
                </label>
              )}
            </div>
          </div>

          <div className={styles.previewBox}>
            <p className={styles.previewTitle}>{t.derivedUrls}</p>
            {previewEndpoints ? (
              <dl className={styles.urlList}>
                <div className={styles.urlRow}>
                  <dt>{t.gameConfigUrl}</dt>
                  <dd>{previewEndpoints.gameConfigUrl}</dd>
                </div>
                <div className={styles.urlRow}>
                  <dt>{t.connectApiUrl}</dt>
                  <dd>{previewEndpoints.connectApiUrl}</dd>
                </div>
              </dl>
            ) : (
              <p className={styles.hint}>
                {form.domain.trim() ? t.invalidDomain : t.domainHint}
              </p>
            )}
          </div>

          <label className={styles.checkboxRow}>
            <input
              type="checkbox"
              checked={form.isDefault}
              onChange={(event) => setForm({ ...form, isDefault: event.target.checked })}
            />
            <span>{t.makeDefault}</span>
          </label>

          <div className={styles.formActions}>
            <button type="submit" className={styles.primaryButton} disabled={busy !== null}>
              {busy !== null ? t.saving : t.save}
            </button>
            <button
              type="button"
              className={styles.secondaryButton}
              disabled={busy !== null}
              onClick={() => {
                setError('');
                setForm(null);
              }}
            >
              {t.cancel}
            </button>
          </div>
        </form>
      )}

      {clusters.length === 0 ? (
        <div className={`${styles.card} ${styles.empty}`}>{t.empty}</div>
      ) : (
        <div className={styles.list}>
          {clusters.map((cluster) => (
            <article key={cluster.id} className={styles.card}>
              <div className={styles.clusterHeader}>
                <div>
                  <div className={styles.clusterTitleRow}>
                    <h2>{cluster.name[locale]}</h2>
                    {cluster.isDefault && <span className={styles.badge}>{t.defaultBadge}</span>}
                  </div>
                  <p className={styles.subNames}>
                    {cluster.name['zh-CN']} · {cluster.name.en} · {cluster.name.es}
                  </p>
                </div>
                <div className={styles.actions}>
                  {!cluster.isDefault && (
                    <button
                      type="button"
                      className={styles.secondaryButton}
                      disabled={busy !== null}
                      onClick={() => setDefault(cluster)}
                    >
                      {t.setDefault}
                    </button>
                  )}
                  <button
                    type="button"
                    className={styles.secondaryButton}
                    disabled={busy !== null}
                    onClick={() => {
                      setError('');
                      setForm(formFromCluster(cluster));
                    }}
                  >
                    {t.edit}
                  </button>
                  <button
                    type="button"
                    className={styles.dangerButton}
                    disabled={busy !== null}
                    onClick={() => removeCluster(cluster)}
                  >
                    {t.remove}
                  </button>
                </div>
              </div>

              <dl className={styles.metaGrid}>
                <div className={styles.metaItem}>
                  <dt>{t.domain}</dt>
                  <dd>{cluster.domain}</dd>
                </div>
                <div className={styles.metaItem}>
                  <dt>{t.caddyUser}</dt>
                  <dd>{cluster.caddyUser ?? t.notSet}</dd>
                </div>
                <div className={styles.metaItem}>
                  <dt>{t.caddyPassword}</dt>
                  <dd>{cluster.hasCaddyPassword ? t.passwordSet : t.passwordUnset}</dd>
                </div>
                <div className={styles.metaItem}>
                  <dt>{t.updatedAt}</dt>
                  <dd>{formatDateTime(locale, cluster.updatedAt)}</dd>
                </div>
              </dl>

              <div className={styles.previewBox}>
                <p className={styles.previewTitle}>{t.derivedUrls}</p>
                <dl className={styles.urlList}>
                  <div className={styles.urlRow}>
                    <dt>{t.gameConfigUrl}</dt>
                    <dd>{cluster.endpoints.gameConfigUrl}</dd>
                  </div>
                  <div className={styles.urlRow}>
                    <dt>{t.connectApiUrl}</dt>
                    <dd>{cluster.endpoints.connectApiUrl}</dd>
                  </div>
                </dl>
              </div>
            </article>
          ))}
        </div>
      )}
    </section>
  );
}
