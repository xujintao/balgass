'use client';

import Link from 'next/link';
import { useSyncExternalStore } from 'react';
import { isStandaloneDisplayMode } from '@/lib/game-web';

export function ClusterPlayButton({
  clusterDomain,
  clusterName,
  playLabel,
  disabledReason,
}: {
  clusterDomain: string;
  clusterName: string;
  playLabel: string;
  disabledReason?: string;
}) {
  const standalone = useSyncExternalStore(
    subscribeStandalone,
    isStandaloneDisplayMode,
    getServerStandalone,
  );

  if (disabledReason) {
    const tooltipId = `cluster-play-tip-${clusterDomain.replace(/[^a-zA-Z0-9_-]/g, '_')}`;
    return (
      <span className="cluster-play-disabled">
        <button
          type="button"
          className="cluster-play-trigger"
          disabled
          aria-describedby={tooltipId}
          aria-label={`${playLabel} ${clusterName}`}
        >
          {playLabel}
        </button>
        <span id={tooltipId} role="tooltip" className="cluster-play-tooltip">
          {disabledReason}
        </span>
      </span>
    );
  }

  const playQuery = new URLSearchParams({ cluster: clusterDomain });
  return (
    <Link
      className="button-link cluster-play-trigger"
      href={`/play?${playQuery.toString()}`}
      target={standalone ? undefined : '_blank'}
      rel={standalone ? undefined : 'noopener noreferrer'}
      aria-label={`${playLabel} ${clusterName}`}
    >
      {playLabel}
    </Link>
  );
}

function getServerStandalone(): boolean {
  return false;
}

function subscribeStandalone(onStoreChange: () => void): () => void {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return () => {};
  }
  const media = window.matchMedia('(display-mode: standalone)');
  media.addEventListener?.('change', onStoreChange);
  return () => {
    media.removeEventListener?.('change', onStoreChange);
  };
}
