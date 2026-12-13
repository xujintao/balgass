import 'server-only';
import { revalidateTag, unstable_cache } from 'next/cache';
import { z } from 'zod';
import { assertAdmin } from './admin-users';
import { ApiError } from './errors';
import {
  deriveClusterEndpoints,
  normalizeClusterDomain,
  type DerivedClusterEndpoints,
} from './game-cluster-endpoints';
import type { context } from './session';
import { supabaseAdmin } from './supabase-admin';

export const GAME_CLUSTERS_CACHE_TAG = 'game-clusters';
export const GAME_MAP_NAMES_CACHE_TAG = 'game-map-names';
export const ITEM_CATALOG_CACHE_TAG = 'item-catalog';

export type ClusterName = {
  'zh-CN': string;
  en: string;
  es: string;
};

export type AdminGameCluster = {
  id: string;
  name: ClusterName;
  domain: string;
  caddyUser: string | null;
  hasCaddyPassword: boolean;
  isDefault: boolean;
  endpoints: {
    gameConfigUrl: string;
    connectApiUrl: string;
  };
  createdAt: string;
  updatedAt: string;
};

export type PublicGameCluster = {
  domain: string;
  name: ClusterName;
};

export type GameClusterConfig = {
  id: string;
  name: ClusterName;
  domain: string;
  caddyUser: string | null;
  caddyPassword: string | null;
  isDefault: boolean;
  endpoints: DerivedClusterEndpoints;
};

type Context = Awaited<ReturnType<typeof context>>;
type ClusterRow = {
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

const SELECT_COLUMNS =
  'id,name_zh,name_en,name_es,domain,caddy_user,caddy_password,is_default,created_at,updated_at';

const clusterNamePart = z
  .string()
  .transform((value) => value.trim())
  .refine((value) => value.length >= 1 && value.length <= 64);

const clusterNameSchema = z.strictObject({
  'zh-CN': clusterNamePart,
  en: clusterNamePart,
  es: clusterNamePart,
});

const domainSchema = z
  .string()
  .transform((value) => normalizeClusterDomain(value))
  .refine((value): value is string => value !== null);

const caddyUserSchema = z
  .string()
  .transform((value) => {
    const trimmed = value.trim();
    return trimmed.length === 0 ? null : trimmed;
  })
  .refine(
    (value) => value === null || (value.length <= 128 && !/[:\x00-\x1f\x7f]/.test(value)),
  )
  .nullable();

const caddyPasswordSchema = z
  .string()
  .refine((value) => value.length >= 1 && value.length <= 256 && !/[\x00-\x1f\x7f]/.test(value))
  .nullable();

const createClusterInput = z.strictObject({
  name: clusterNameSchema,
  domain: domainSchema,
  caddyUser: caddyUserSchema.optional(),
  caddyPassword: caddyPasswordSchema.optional(),
  isDefault: z.boolean().optional(),
});

const updateClusterInput = z
  .strictObject({
    name: clusterNameSchema.optional(),
    domain: domainSchema.optional(),
    caddyUser: caddyUserSchema.optional(),
    caddyPassword: caddyPasswordSchema.optional(),
    isDefault: z.boolean().optional(),
  })
  .refine((value) => Object.keys(value).length > 0);

const cachedDefaultGameCluster = unstable_cache(
  loadDefaultGameCluster,
  ['game-cluster-default'],
  { revalidate: 60, tags: [GAME_CLUSTERS_CACHE_TAG] },
);

const cachedGameClusters = unstable_cache(
  loadGameClusters,
  ['game-clusters-all'],
  { revalidate: 60, tags: [GAME_CLUSTERS_CACHE_TAG] },
);

export async function getDefaultGameCluster(): Promise<GameClusterConfig | null> {
  return cachedDefaultGameCluster();
}

export async function listGameClusters(): Promise<GameClusterConfig[]> {
  const clusters = await cachedGameClusters();
  if (process.env.NODE_ENV !== 'production') return clusters;
  return clusters.filter((cluster) => !cluster.endpoints.isLocal);
}

export async function listPublicGameClusters(): Promise<PublicGameCluster[]> {
  const clusters = await listGameClusters();
  return clusters.map((cluster) => ({
    domain: cluster.domain,
    name: cluster.name,
  }));
}

export async function getGameClusterByDomain(
  domain: string,
): Promise<GameClusterConfig | null> {
  const normalized = normalizeClusterDomain(domain);
  if (!normalized) {
    throw new ApiError(400, 'INVALID_INPUT', '集群域名无效。');
  }
  const clusters = await listGameClusters();
  return clusters.find((cluster) => cluster.domain === normalized) ?? null;
}

export async function getPublicGameCluster(
  domain: string,
): Promise<PublicGameCluster> {
  const cluster = await getGameClusterByDomain(domain);
  if (!cluster) {
    throw new ApiError(404, 'CLUSTER_NOT_FOUND', '集群配置不存在。');
  }
  return {
    domain: cluster.domain,
    name: cluster.name,
  };
}

export async function listAdminGameClusters(ctx: Context): Promise<AdminGameCluster[]> {
  await assertAdmin(ctx);
  const { data, error } = await supabaseAdmin()
    .from('game_clusters')
    .select(SELECT_COLUMNS)
    .order('is_default', { ascending: false })
    .order('created_at', { ascending: true })
    .order('id', { ascending: true });
  if (error) {
    throw new ApiError(503, 'CLUSTERS_UNAVAILABLE', '集群配置暂不可用。');
  }
  return (data as ClusterRow[]).map(toAdminCluster);
}

export async function createAdminGameCluster(
  ctx: Context,
  input: unknown,
): Promise<AdminGameCluster> {
  await assertAdmin(ctx);
  const parsed = createClusterInput.safeParse(input);
  if (!parsed.success) {
    throw new ApiError(400, 'INVALID_INPUT', '请检查集群配置输入。');
  }
  const value = parsed.data;
  const client = supabaseAdmin();
  if (value.isDefault) {
    await clearDefaultCluster(client);
  }
  const { data, error } = await client
    .from('game_clusters')
    .insert({
      name_zh: value.name['zh-CN'],
      name_en: value.name.en,
      name_es: value.name.es,
      domain: value.domain,
      caddy_user: value.caddyUser ?? null,
      caddy_password: value.caddyPassword ?? null,
      is_default: value.isDefault ?? false,
    })
    .select(SELECT_COLUMNS)
    .single();
  if (error) {
    handleWriteError(error, '创建集群配置失败，请重试。');
  }
  invalidateClusterCaches();
  return toAdminCluster(data as ClusterRow);
}

export async function updateAdminGameCluster(
  ctx: Context,
  id: string,
  input: unknown,
): Promise<AdminGameCluster> {
  await assertAdmin(ctx);
  const parsedId = z.uuid().safeParse(id);
  const parsed = updateClusterInput.safeParse(input);
  if (!parsedId.success || !parsed.success) {
    throw new ApiError(400, 'INVALID_INPUT', '请检查集群配置输入。');
  }
  const client = supabaseAdmin();
  const { data: existing, error: lookupError } = await client
    .from('game_clusters')
    .select('id,is_default')
    .eq('id', parsedId.data)
    .maybeSingle();
  if (lookupError) {
    throw new ApiError(503, 'CLUSTERS_UNAVAILABLE', '更新集群配置失败，请重试。');
  }
  if (!existing) {
    throw new ApiError(404, 'CLUSTER_NOT_FOUND', '集群配置不存在。');
  }
  const value = parsed.data;
  const patch: Record<string, unknown> = {
    updated_at: new Date().toISOString(),
  };
  if (value.name) {
    patch.name_zh = value.name['zh-CN'];
    patch.name_en = value.name.en;
    patch.name_es = value.name.es;
  }
  if (value.domain !== undefined) patch.domain = value.domain;
  if (value.caddyUser !== undefined) patch.caddy_user = value.caddyUser;
  if (value.caddyPassword !== undefined) patch.caddy_password = value.caddyPassword;
  if (value.isDefault !== undefined) patch.is_default = value.isDefault;

  if (value.isDefault && !existing.is_default) {
    await clearDefaultCluster(client, parsedId.data);
  }
  const { data, error } = await client
    .from('game_clusters')
    .update(patch)
    .eq('id', parsedId.data)
    .select(SELECT_COLUMNS)
    .maybeSingle();
  if (error) {
    handleWriteError(error, '更新集群配置失败，请重试。');
  }
  if (!data) {
    throw new ApiError(404, 'CLUSTER_NOT_FOUND', '集群配置不存在。');
  }
  invalidateClusterCaches();
  return toAdminCluster(data as ClusterRow);
}

export async function deleteAdminGameCluster(
  ctx: Context,
  id: string,
): Promise<{ id: string; deleted: true }> {
  await assertAdmin(ctx);
  const parsedId = z.uuid().safeParse(id);
  if (!parsedId.success) {
    throw new ApiError(400, 'INVALID_INPUT', '集群标识无效。');
  }
  const { data, error } = await supabaseAdmin()
    .from('game_clusters')
    .delete()
    .eq('id', parsedId.data)
    .select('id')
    .maybeSingle();
  if (error) {
    throw new ApiError(503, 'CLUSTERS_UNAVAILABLE', '删除集群配置失败，请重试。');
  }
  if (!data) {
    throw new ApiError(404, 'CLUSTER_NOT_FOUND', '集群配置不存在。');
  }
  invalidateClusterCaches();
  return { id: data.id as string, deleted: true };
}

async function loadDefaultGameCluster(): Promise<GameClusterConfig | null> {
  const { data, error } = await supabaseAdmin()
    .from('game_clusters')
    .select(SELECT_COLUMNS)
    .eq('is_default', true)
    .maybeSingle();
  if (error) {
    throw new ApiError(503, 'CLUSTERS_UNAVAILABLE', '集群配置暂不可用。');
  }
  if (!data) return null;
  return toGameClusterConfig(data as ClusterRow);
}

async function loadGameClusters(): Promise<GameClusterConfig[]> {
  const { data, error } = await supabaseAdmin()
    .from('game_clusters')
    .select(SELECT_COLUMNS)
    .order('created_at', { ascending: true })
    .order('id', { ascending: true });
  if (error) {
    throw new ApiError(503, 'CLUSTERS_UNAVAILABLE', '集群配置暂不可用。');
  }
  return (data as ClusterRow[]).map(toGameClusterConfig);
}

function toGameClusterConfig(row: ClusterRow): GameClusterConfig {
  return {
    id: row.id,
    name: {
      'zh-CN': row.name_zh,
      en: row.name_en,
      es: row.name_es,
    },
    domain: row.domain,
    caddyUser: row.caddy_user,
    caddyPassword: row.caddy_password,
    isDefault: row.is_default,
    endpoints: deriveClusterEndpoints(row.domain),
  };
}

function toAdminCluster(row: ClusterRow): AdminGameCluster {
  const endpoints = deriveClusterEndpoints(row.domain);
  return {
    id: row.id,
    name: {
      'zh-CN': row.name_zh,
      en: row.name_en,
      es: row.name_es,
    },
    domain: row.domain,
    caddyUser: row.caddy_user,
    hasCaddyPassword: Boolean(row.caddy_password),
    isDefault: row.is_default,
    endpoints: {
      gameConfigUrl: endpoints.gameConfigUrl,
      connectApiUrl: endpoints.connectApiUrl,
    },
    createdAt: row.created_at,
    updatedAt: row.updated_at,
  };
}

async function clearDefaultCluster(
  client: ReturnType<typeof supabaseAdmin>,
  excludeId?: string,
) {
  let query = client
    .from('game_clusters')
    .update({ is_default: false, updated_at: new Date().toISOString() })
    .eq('is_default', true);
  if (excludeId) {
    query = query.neq('id', excludeId);
  }
  const { error } = await query;
  if (error) {
    throw new ApiError(503, 'CLUSTERS_UNAVAILABLE', '切换默认集群失败，请重试。');
  }
}

function handleWriteError(error: { code?: string; message?: string }, fallbackMessage: string): never {
  if (error.code === '23505') {
    if (error.message?.includes('game_clusters_domain_key')) {
      throw new ApiError(409, 'CLUSTER_DOMAIN_TAKEN', '该域名已存在对应的集群配置。');
    }
    throw new ApiError(409, 'CLUSTER_CONFLICT', '默认集群状态冲突，请刷新后重试。');
  }
  throw new ApiError(503, 'CLUSTERS_UNAVAILABLE', fallbackMessage);
}

function invalidateClusterCaches() {
  revalidateTag(GAME_CLUSTERS_CACHE_TAG, { expire: 0 });
  revalidateTag(GAME_MAP_NAMES_CACHE_TAG, { expire: 0 });
  revalidateTag(ITEM_CATALOG_CACHE_TAG, { expire: 0 });
}
