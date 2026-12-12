import 'server-only';
import { readFile } from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { unstable_cache } from 'next/cache';
import { XMLParser, XMLValidator } from 'fast-xml-parser';
import {
  GAME_MAP_NAMES_CACHE_TAG,
  getDefaultGameCluster,
  type GameClusterConfig,
} from './game-clusters';

const MAX_CONFIG_BYTES = 2 * 1024 * 1024;
const mapListFile = 'IGC_MapList.xml';
export type GameConfigFile =
  | typeof mapListFile
  | 'Skills/IGC_SkillList.xml'
  | 'Items/IGC_ItemList.xml'
  | 'Items/IGC_ItemSetType.xml'
  | 'Items/IGC_ItemSetOption.xml';

export function parseGameMapNames(xml: string): string[] {
  if (XMLValidator.validate(xml) !== true || /<!DOCTYPE/i.test(xml)) {
    throw new Error('Invalid game map XML');
  }
  const document = new XMLParser({
    ignoreAttributes: false,
    attributeNamePrefix: '@_',
    processEntities: false,
  }).parse(xml);
  const maps = document?.MapList?.DefaultMaps?.Map;
  const entries = Array.isArray(maps) ? maps : maps && typeof maps === 'object' ? [maps] : null;
  if (!entries) throw new Error('Invalid game map list');

  const counts = new Map<string, number>();
  const names: string[] = [];
  for (const map of entries) {
    const file = map?.['@_File'];
    if (typeof file !== 'string' || !file.endsWith('.att')) {
      throw new Error('Invalid game map entry');
    }
    const base = /^\d+_(.+)\.att$/.exec(file)?.[1] ?? file.slice(0, -4);
    if (base === 'Null') continue;
    const count = counts.get(base) ?? 0;
    names.push(count === 0 ? base : `${base}${count + 1}`);
    counts.set(base, count + 1);
  }
  return names;
}

function parseConfigUrl(value: string | null | undefined): URL {
  if (!value) throw new Error('GAME_CONFIG_URL is required');
  if (!/^[a-zA-Z][a-zA-Z\d+\-.]*:/.test(value)) {
    if (!value.endsWith('/') || value.includes('?') || value.includes('#')) {
      throw new Error('GAME_CONFIG_URL must be a file or HTTPS directory URL');
    }
    return pathToFileURL(path.resolve(process.cwd(), value) + path.sep);
  }
  let url: URL;
  try {
    url = new URL(value);
  } catch {
    throw new Error('GAME_CONFIG_URL is invalid');
  }
  if (
    !['file:', 'https:'].includes(url.protocol) ||
    !url.pathname.endsWith('/') ||
    url.username || url.password || url.search || url.hash
  ) {
    throw new Error('GAME_CONFIG_URL must be a file or HTTPS directory URL');
  }
  return url;
}

async function defaultCluster(): Promise<GameClusterConfig> {
  const cluster = await getDefaultGameCluster();
  if (!cluster) throw new Error('GAME_CONFIG_URL is required');
  return cluster;
}

export async function getGameConfigBaseUrl(): Promise<URL> {
  const cluster = await defaultCluster();
  return parseConfigUrl(cluster.endpoints.gameConfigUrl);
}

export async function isLocalGameConfig(): Promise<boolean> {
  return (await getGameConfigBaseUrl()).protocol === 'file:';
}

async function readGameConfig(
  base: URL,
  filename: GameConfigFile,
  credentials?: { user: string | null; password: string | null },
): Promise<string> {
  const url = new URL(filename, base);
  let xml: string;
  if (base.protocol === 'file:') {
    const contents = await readFile(fileURLToPath(url));
    if (contents.byteLength > MAX_CONFIG_BYTES) throw new Error('Game config is too large');
    xml = contents.toString('utf8');
  } else {
    const auth = credentials ?? await (async () => {
      const cluster = await defaultCluster();
      return { user: cluster.caddyUser, password: cluster.caddyPassword };
    })();
    if (!auth.user || !auth.password) throw new Error('Game config credentials are required');
    const authorization = Buffer.from(`${auth.user}:${auth.password}`).toString('base64');
    const response = await fetch(url, {
      headers: { Authorization: `Basic ${authorization}` },
      cache: 'no-store',
      redirect: 'error',
      signal: AbortSignal.timeout(10000),
    });
    if (!response.ok) throw new Error(`Game config request failed: ${response.status}`);
    const length = Number(response.headers.get('content-length'));
    if (length > MAX_CONFIG_BYTES) throw new Error('Game config is too large');
    const contents = await response.arrayBuffer();
    if (contents.byteLength > MAX_CONFIG_BYTES) throw new Error('Game config is too large');
    xml = new TextDecoder().decode(contents);
  }
  return xml;
}

export async function readGameConfigFile(filename: GameConfigFile): Promise<string> {
  const cluster = await defaultCluster();
  const base = parseConfigUrl(cluster.endpoints.gameConfigUrl);
  return readGameConfig(base, filename, {
    user: cluster.caddyUser,
    password: cluster.caddyPassword,
  });
}

async function loadGameMapNames(baseUrl: string): Promise<string[]> {
  return parseGameMapNames(await readGameConfig(new URL(baseUrl), mapListFile));
}

const cachedGameMapNames = unstable_cache(loadGameMapNames, ['game-map-names'], {
  revalidate: 60,
  tags: [GAME_MAP_NAMES_CACHE_TAG],
});

export async function getGameMapNames(): Promise<string[]> {
  const base = await getGameConfigBaseUrl();
  return base.protocol === 'file:'
    ? loadGameMapNames(base.href)
    : cachedGameMapNames(base.href);
}
