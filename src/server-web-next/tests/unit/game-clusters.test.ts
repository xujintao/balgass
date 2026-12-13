import { beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('server-only', () => ({}));

const cacheMock = vi.hoisted(() => ({
  revalidateTag: vi.fn(),
}));
vi.mock('next/cache', () => ({
  unstable_cache: (fn: unknown) => fn,
  revalidateTag: cacheMock.revalidateTag,
}));

const adminMock = vi.hoisted(() => ({
  assertAdmin: vi.fn(),
}));
vi.mock('../../src/lib/admin-users', () => ({
  assertAdmin: adminMock.assertAdmin,
}));

type Row = {
  id: string;
  name_zh: string;
  name_en: string;
  name_es: string;
  domain: string;
  caddy_user: string | null;
  caddy_password: string | null;
  is_default: boolean;
  created_at: string;
  updated_at: string;
};

const dbState = vi.hoisted(() => ({
  rows: [] as Row[],
  nextId: 1,
}));

function makeQuery() {
  let op: 'select' | 'insert' | 'update' | 'delete' = 'select';
  let payload: Record<string, unknown> = {};
  const filters: Array<(row: Row) => boolean> = [];
  const orders: Array<{ col: keyof Row; asc: boolean }> = [];

  const apply = (): { data: Row[]; error: { code?: string; message?: string } | null } => {
    if (op === 'insert') {
      const domain = String(payload.domain);
      if (dbState.rows.some((row) => row.domain === domain)) {
        return {
          data: [],
          error: { code: '23505', message: 'duplicate key value violates unique constraint "game_clusters_domain_key"' },
        };
      }
      if (payload.is_default && dbState.rows.some((row) => row.is_default)) {
        return {
          data: [],
          error: { code: '23505', message: 'duplicate key value violates unique constraint "game_clusters_single_default_idx"' },
        };
      }
      const now = `2026-12-12T00:00:0${dbState.nextId}.000Z`;
      const row: Row = {
        id: `00000000-0000-4000-8000-00000000000${dbState.nextId++}`,
        name_zh: String(payload.name_zh),
        name_en: String(payload.name_en),
        name_es: String(payload.name_es),
        domain,
        caddy_user: (payload.caddy_user as string | null) ?? null,
        caddy_password: (payload.caddy_password as string | null) ?? null,
        is_default: Boolean(payload.is_default),
        created_at: now,
        updated_at: now,
      };
      dbState.rows.push(row);
      return { data: [row], error: null };
    }
    if (op === 'update') {
      const matched = dbState.rows.filter((row) => filters.every((fn) => fn(row)));
      for (const row of matched) {
        const nextDomain = payload.domain !== undefined ? String(payload.domain) : row.domain;
        if (dbState.rows.some((other) => other.id !== row.id && other.domain === nextDomain)) {
          return {
            data: [],
            error: { code: '23505', message: 'duplicate key value violates unique constraint "game_clusters_domain_key"' },
          };
        }
        const nextDefault = payload.is_default !== undefined ? Boolean(payload.is_default) : row.is_default;
        if (nextDefault && dbState.rows.some((other) => other.id !== row.id && other.is_default)) {
          return {
            data: [],
            error: { code: '23505', message: 'duplicate key value violates unique constraint "game_clusters_single_default_idx"' },
          };
        }
        Object.assign(row, payload);
      }
      return { data: matched, error: null };
    }
    if (op === 'delete') {
      const matched = dbState.rows.filter((row) => filters.every((fn) => fn(row)));
      dbState.rows = dbState.rows.filter((row) => !matched.includes(row));
      return { data: matched, error: null };
    }
    const matched = dbState.rows.filter((row) => filters.every((fn) => fn(row)));
    matched.sort((a, b) => {
      for (const order of orders) {
        const av = a[order.col];
        const bv = b[order.col];
        if (av === bv) continue;
        const cmp = String(av).localeCompare(String(bv));
        return order.asc ? cmp : -cmp;
      }
      return 0;
    });
    return { data: matched, error: null };
  };

  const builder = {
    select() { return builder; },
    insert(value: Record<string, unknown>) { op = 'insert'; payload = value; return builder; },
    update(value: Record<string, unknown>) { op = 'update'; payload = value; return builder; },
    delete() { op = 'delete'; return builder; },
    eq(col: keyof Row, value: unknown) { filters.push((row) => row[col] === value); return builder; },
    neq(col: keyof Row, value: unknown) { filters.push((row) => row[col] !== value); return builder; },
    order(col: keyof Row, opts?: { ascending?: boolean }) {
      orders.push({ col, asc: opts?.ascending !== false });
      return builder;
    },
    single() {
      const result = apply();
      return Promise.resolve({ data: result.data[0] ?? null, error: result.error });
    },
    maybeSingle() {
      const result = apply();
      return Promise.resolve({ data: result.data[0] ?? null, error: result.error });
    },
    then(resolve: (value: { data: Row[]; error: unknown }) => void) {
      return Promise.resolve(apply()).then(resolve);
    },
  };
  return builder;
}

vi.mock('../../src/lib/supabase-admin', () => ({
  supabaseAdmin: () => ({
    from: () => makeQuery(),
  }),
}));

import {
  deriveClusterEndpoints,
  normalizeClusterDomain,
} from '../../src/lib/game-cluster-endpoints';
import {
  createAdminGameCluster,
  deleteAdminGameCluster,
  GAME_CLUSTERS_CACHE_TAG,
  GAME_MAP_NAMES_CACHE_TAG,
  getDefaultGameCluster,
  getGameClusterByDomain,
  getPublicGameCluster,
  ITEM_CATALOG_CACHE_TAG,
  listAdminGameClusters,
  listGameClusters,
  listPublicGameClusters,
  updateAdminGameCluster,
} from '../../src/lib/game-clusters';

const adminCtx = { user: { id: 'admin-1' } } as Parameters<typeof listAdminGameClusters>[0];

beforeEach(() => {
  dbState.rows = [];
  dbState.nextId = 1;
  cacheMock.revalidateTag.mockReset();
  adminMock.assertAdmin.mockReset().mockResolvedValue(undefined);
});

describe('cluster endpoint derivation', () => {
  it('derives local and remote endpoints from domain', () => {
    expect(normalizeClusterDomain('  Game.R2F2.com ')).toBe('game.r2f2.com');
    expect(deriveClusterEndpoints('localhost')).toEqual({
      isLocal: true,
      gameConfigUrl: '../../config/server-game-common/IGCData/',
      connectApiUrl: 'http://localhost:8080/api/connect/command',
    });
    expect(deriveClusterEndpoints('localhost:9080')).toEqual({
      isLocal: true,
      gameConfigUrl: '../../config/server-game-common/IGCData/',
      connectApiUrl: 'http://localhost:9080/api/connect/command',
    });
    expect(deriveClusterEndpoints('game.r2f2.com')).toEqual({
      isLocal: false,
      gameConfigUrl: 'https://game.r2f2.com/config/',
      connectApiUrl: 'https://game.r2f2.com/api/connect/command',
    });
    expect(deriveClusterEndpoints('us.r2f2.com')).toEqual({
      isLocal: false,
      gameConfigUrl: 'https://us.r2f2.com/config/',
      connectApiUrl: 'https://us.r2f2.com/api/connect/command',
    });
  });

  it('rejects malformed domains', () => {
    for (const bad of [
      '',
      'https://game.r2f2.com',
      'game.r2f2.com/config',
      'user@game.r2f2.com',
      'game.r2f2.com?x=1',
      'singlelabel',
      '-bad.r2f2.com',
      'bad..r2f2.com',
    ]) {
      expect(normalizeClusterDomain(bad)).toBeNull();
    }
  });
});

describe('game clusters service', () => {
  it('returns null when no default cluster is configured', async () => {
    await expect(getDefaultGameCluster()).resolves.toBeNull();
  });

  it('creates, lists, updates, switches default, preserves/clears password, and invalidates caches', async () => {
    const local = await createAdminGameCluster(adminCtx, {
      name: { 'zh-CN': '测试服', en: 'Test', es: 'Pruebas' },
      domain: 'localhost',
      isDefault: true,
    });
    expect(local).toMatchObject({
      name: { 'zh-CN': '测试服', en: 'Test', es: 'Pruebas' },
      domain: 'localhost',
      caddyUser: null,
      hasCaddyPassword: false,
      isDefault: true,
      endpoints: {
        gameConfigUrl: '../../config/server-game-common/IGCData/',
        connectApiUrl: 'http://localhost:8080/api/connect/command',
      },
    });
    expect(local).not.toHaveProperty('caddyPassword');
    expect(cacheMock.revalidateTag).toHaveBeenCalledWith(GAME_CLUSTERS_CACHE_TAG, { expire: 0 });
    expect(cacheMock.revalidateTag).toHaveBeenCalledWith(GAME_MAP_NAMES_CACHE_TAG, { expire: 0 });
    expect(cacheMock.revalidateTag).toHaveBeenCalledWith(ITEM_CATALOG_CACHE_TAG, { expire: 0 });

    const global = await createAdminGameCluster(adminCtx, {
      name: { 'zh-CN': '国际服', en: 'Global', es: 'Global' },
      domain: 'Game.R2F2.com',
      caddyUser: 'nextjs',
      caddyPassword: 'secret-password',
      isDefault: true,
    });
    expect(global.domain).toBe('game.r2f2.com');
    expect(global.hasCaddyPassword).toBe(true);
    expect(global.isDefault).toBe(true);

    const active = await getDefaultGameCluster();
    expect(active?.domain).toBe('game.r2f2.com');
    expect(active?.caddyUser).toBe('nextjs');
    expect(active?.caddyPassword).toBe('secret-password');

    // Duplicate domain rejected with 409
    await expect(
      createAdminGameCluster(adminCtx, {
        name: { 'zh-CN': '重复', en: 'Dup', es: 'Dup' },
        domain: 'game.r2f2.com',
      }),
    ).rejects.toMatchObject({ status: 409, code: 'CLUSTER_DOMAIN_TAKEN' });

    // Omitting caddyPassword keeps existing password
    const renamed = await updateAdminGameCluster(adminCtx, global.id, {
      name: { 'zh-CN': '国际一服', en: 'Global 1', es: 'Global 1' },
    });
    expect(renamed.hasCaddyPassword).toBe(true);
    expect((await getDefaultGameCluster())?.caddyPassword).toBe('secret-password');

    // Passing null clears password
    const cleared = await updateAdminGameCluster(adminCtx, global.id, {
      caddyPassword: null,
    });
    expect(cleared.hasCaddyPassword).toBe(false);
    expect((await getDefaultGameCluster())?.caddyPassword).toBeNull();

    // Switch default to later-created cluster and verify public order stays created_at ASC
    await updateAdminGameCluster(adminCtx, global.id, { isDefault: true });
    expect((await getDefaultGameCluster())?.domain).toBe('game.r2f2.com');
    expect((await listAdminGameClusters(adminCtx)).map((item) => item.domain)).toEqual([
      'game.r2f2.com',
      'localhost',
    ]);
    await expect(listPublicGameClusters()).resolves.toEqual([
      {
        domain: 'localhost',
        name: { 'zh-CN': '测试服', en: 'Test', es: 'Pruebas' },
      },
      {
        domain: 'game.r2f2.com',
        name: { 'zh-CN': '国际一服', en: 'Global 1', es: 'Global 1' },
      },
    ]);

    // Switch default back to local
    await updateAdminGameCluster(adminCtx, local.id, { isDefault: true });
    expect((await getDefaultGameCluster())?.domain).toBe('localhost');

    const listed = await listAdminGameClusters(adminCtx);
    expect(listed.map((item) => item.domain)).toEqual(['localhost', 'game.r2f2.com']);

    // Non-production environments expose local clusters; production hides them
    expect((await listGameClusters()).map((item) => item.domain)).toEqual([
      'localhost',
      'game.r2f2.com',
    ]);
    await expect(getGameClusterByDomain('Game.R2F2.com')).resolves.toMatchObject({
      domain: 'game.r2f2.com',
    });
    await expect(getGameClusterByDomain('LOCALHOST')).resolves.toMatchObject({
      domain: 'localhost',
    });
    await expect(getPublicGameCluster('LOCALHOST')).resolves.toEqual({
      domain: 'localhost',
      name: { 'zh-CN': '测试服', en: 'Test', es: 'Pruebas' },
    });
    await expect(getPublicGameCluster('Game.R2F2.com')).resolves.toEqual({
      domain: 'game.r2f2.com',
      name: { 'zh-CN': '国际一服', en: 'Global 1', es: 'Global 1' },
    });
    await expect(getPublicGameCluster('missing.r2f2.com')).rejects.toMatchObject({
      status: 404,
      code: 'CLUSTER_NOT_FOUND',
    });
    await expect(getPublicGameCluster('https://game.r2f2.com')).rejects.toMatchObject({
      status: 400,
      code: 'INVALID_INPUT',
    });

    vi.stubEnv('NODE_ENV', 'production');
    try {
      await expect(listPublicGameClusters()).resolves.toEqual([
        {
          domain: 'game.r2f2.com',
          name: { 'zh-CN': '国际一服', en: 'Global 1', es: 'Global 1' },
        },
      ]);
      expect((await listGameClusters()).map((item) => item.domain)).toEqual(['game.r2f2.com']);
      await expect(getGameClusterByDomain('localhost')).resolves.toBeNull();
      await expect(getPublicGameCluster('localhost')).rejects.toMatchObject({
        status: 404,
        code: 'CLUSTER_NOT_FOUND',
      });
    } finally {
      vi.unstubAllEnvs();
    }

    await expect(deleteAdminGameCluster(adminCtx, global.id)).resolves.toEqual({
      id: global.id,
      deleted: true,
    });
    await expect(deleteAdminGameCluster(adminCtx, global.id)).rejects.toMatchObject({
      status: 404,
      code: 'CLUSTER_NOT_FOUND',
    });
  });
});
