import Link from 'next/link';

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
      target="_blank"
      rel="noopener noreferrer"
      aria-label={`${playLabel} ${clusterName}`}
    >
      {playLabel}
    </Link>
  );
}
