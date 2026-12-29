export interface GamePlayUrlOptions {
  apiOrigin?: string;
  cluster?: string;
  locale?: string;
  hostOrigin?: string;
}

export function parseGameWebUrl(raw: string | undefined): string | null {
  const value = raw?.trim();
  if (!value) return null;
  let url: URL;
  try {
    url = new URL(value);
  } catch {
    return null;
  }
  const local = ['localhost', '127.0.0.1', '[::1]'].includes(url.hostname);
  const protocolValid =
    url.protocol === 'https:' ||
    (process.env.NODE_ENV !== 'production' && url.protocol === 'http:' && local);
  if (!protocolValid || !url.hostname || url.username || url.password || url.search || url.hash) {
    return null;
  }
  const pathname = url.pathname === '/' ? '' : url.pathname.replace(/\/+$/, '');
  return `${url.origin}${pathname}`;
}

export function getGameWebUrl(): string | null {
  return parseGameWebUrl(process.env.NEXT_PUBLIC_GAME_WEB_URL);
}

export function getGameWebOrigin(): string | null {
  const base = getGameWebUrl();
  if (!base) return null;
  return new URL(base).origin;
}

export function buildGamePlayUrl(
  options: GamePlayUrlOptions = {},
  baseOverride?: string | null,
): string | null {
  const base =
    baseOverride !== undefined
      ? parseGameWebUrl(baseOverride ?? undefined)
      : getGameWebUrl();
  if (!base) return null;
  const target = new URL(`${base}/`);
  const apiOrigin = options.apiOrigin?.trim();
  if (apiOrigin) {
    target.searchParams.set('api', apiOrigin.replace(/\/+$/, ''));
  }
  const cluster = options.cluster?.trim();
  if (cluster) {
    target.searchParams.set('cluster', cluster);
  }
  const locale = options.locale?.trim();
  if (locale) {
    target.searchParams.set('locale', locale);
  }
  const hostOrigin = options.hostOrigin?.trim();
  if (hostOrigin) {
    target.searchParams.set('host_origin', hostOrigin.replace(/\/+$/, ''));
  }
  return target.toString();
}

export type PlayCornerAction = 'fullscreen' | 'ios-pwa-guide' | 'hidden';

export interface PlayCornerEnvironment {
  fullscreenEnabled: boolean;
  standalone: boolean;
  userAgent: string;
}

export function detectPlayCornerAction(
  env: PlayCornerEnvironment,
): PlayCornerAction {
  if (env.fullscreenEnabled) {
    return 'fullscreen';
  }
  if (!env.standalone && /iPhone|iPod/i.test(env.userAgent)) {
    return 'ios-pwa-guide';
  }
  return 'hidden';
}

export function isStandaloneDisplayMode(): boolean {
  if (typeof window === 'undefined') return false;
  const mediaStandalone =
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(display-mode: standalone)').matches;
  const iosStandalone =
    (navigator as Navigator & { standalone?: boolean }).standalone === true;
  return mediaStandalone || iosStandalone;
}
