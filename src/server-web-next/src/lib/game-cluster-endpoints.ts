export interface DerivedClusterEndpoints {
  isLocal: boolean;
  gameConfigUrl: string;
  connectApiUrl: string;
}

const LOCAL_HOSTS = new Set(['localhost', '127.0.0.1', '[::1]']);
const LOCAL_GAME_CONFIG_DIR = '../../config/server-game-common/IGCData/';

export function normalizeClusterDomain(raw: string): string | null {
  const value = raw.trim().toLowerCase();
  if (!value || value.length > 253 || /[\s/?#@\\]/.test(value)) return null;
  let parsed: URL;
  try {
    parsed = new URL(`https://${value}`);
  } catch {
    return null;
  }
  if (
    parsed.pathname !== '/' ||
    parsed.search ||
    parsed.hash ||
    parsed.username ||
    parsed.password ||
    !parsed.hostname
  ) {
    return null;
  }
  if (LOCAL_HOSTS.has(parsed.hostname)) {
    return parsed.host;
  }
  const host = parsed.hostname;
  if (
    !host.includes('.') ||
    host.startsWith('.') ||
    host.endsWith('.') ||
    host.includes('..') ||
    !/^[a-z0-9.-]+$/.test(host) ||
    host.split('.').some((label) => !label || label.startsWith('-') || label.endsWith('-'))
  ) {
    return null;
  }
  return parsed.host;
}

export function deriveClusterEndpoints(domain: string): DerivedClusterEndpoints {
  const normalized = normalizeClusterDomain(domain);
  if (!normalized) {
    throw new Error('Invalid cluster domain');
  }
  const parsed = new URL(`https://${normalized}`);
  if (LOCAL_HOSTS.has(parsed.hostname)) {
    const connectHost = parsed.port ? parsed.host : `${parsed.hostname}:8080`;
    return {
      isLocal: true,
      gameConfigUrl: LOCAL_GAME_CONFIG_DIR,
      connectApiUrl: `http://${connectHost}/api/connect/command`,
    };
  }
  return {
    isLocal: false,
    gameConfigUrl: `https://${parsed.host}/config/`,
    connectApiUrl: `https://${parsed.host}/api/connect/command`,
  };
}
