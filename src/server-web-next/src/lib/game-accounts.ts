import { z } from 'zod';
import { ApiError } from './errors';
import {
  getDefaultGameCluster,
  getGameClusterByDomain,
  listGameClusters,
  type GameClusterConfig,
  type PublicGameCluster,
} from './game-clusters';
import {
  getGameServerEndpoint,
  listGameServers,
  type GameServerEndpoint,
} from './game-servers';
import type { context } from './session';

export const MAX_GAME_ACCOUNTS = 5;

export interface GameAccountCharacter {
  name: string;
  level: number;
}

export interface GameAccount {
  id: number;
  slot: number;
  characters: GameAccountCharacter[];
}

export interface ClusterGameAccounts {
  cluster: PublicGameCluster;
  accounts: GameAccount[] | null;
  errorCode?: string;
}

export interface GameLoginTicket {
  ticket: string;
  expiresIn: number;
  playWsUrl: string;
  server: {
    code: number;
    name: string;
  };
  accountId: number;
}

type UserContext = Awaited<ReturnType<typeof context>>;

const createAccountInput = z
  .strictObject({
    cluster: z.string().trim().min(1).optional(),
  })
  .optional();

const issueTicketInput = z.strictObject({
  cluster: z.string().trim().min(1).optional(),
  serverCode: z.number().int().min(0).max(65535),
  accountId: z.number().int().positive(),
});

const character = z.object({
  name: z.string(),
  level: z.number(),
  master_level: z.number(),
});

const account = z.object({
  id: z.number().int().positive(),
  name: z.string().optional(),
  user_email: z.string(),
  characters: z.array(character).nullable(),
});

const createdAccount = z.object({
  id: z.number().int().positive(),
  name: z.string().optional(),
  user_email: z.string(),
});

const issuedTicket = z.object({
  ticket: z.string().min(1),
  expires_in: z.number().int().positive(),
  account_id: z.number().int().positive(),
});

const upstreamErrorBody = z.object({
  code: z.string().optional(),
  message: z.string().optional(),
});

export async function listClusterGameAccounts(
  ctx: UserContext,
): Promise<ClusterGameAccounts[]> {
  email(ctx);
  const clusters = await listGameClusters();
  return Promise.all(
    clusters.map(async (cluster) => {
      try {
        const accounts = await listGameAccounts(ctx, cluster);
        return {
          cluster: { domain: cluster.domain, name: cluster.name },
          accounts,
        };
      } catch (error) {
        console.error(
          `Unable to load game accounts for cluster ${cluster.domain}:`,
          error,
        );
        return {
          cluster: { domain: cluster.domain, name: cluster.name },
          accounts: null,
          errorCode:
            error instanceof ApiError ? error.code : 'GAME_UNAVAILABLE',
        };
      }
    }),
  );
}

export async function listGameAccounts(
  ctx: UserContext,
  cluster?: GameClusterConfig | string,
): Promise<GameAccount[]> {
  const owner = email(ctx);
  const resolved = await resolveCluster(cluster);
  const server = await resolveDefaultServerEndpoint(resolved);
  const raw = await gameCommand(
    resolved,
    server,
    'GetAccountList',
    { user_email: owner },
  );
  const data = z.array(account).nullable().safeParse(raw);
  if (!data.success || data.data?.some((item) => item.user_email !== owner)) {
    throw new ApiError(502, 'GAME_UNAVAILABLE', '游戏账号服务返回了无效数据。');
  }
  return (data.data ?? []).map((item, index) => ({
    id: item.id,
    slot: index + 1,
    characters: (item.characters ?? []).map((entry) => ({
      name: entry.name,
      level: entry.level + entry.master_level,
    })),
  }));
}

export async function createGameAccount(
  ctx: UserContext,
  input?: unknown,
): Promise<{ id: number }> {
  const owner = email(ctx);
  const parsed = createAccountInput.safeParse(input);
  if (!parsed.success) {
    throw new ApiError(400, 'INVALID_INPUT', '请求参数无效。');
  }
  const cluster = await resolveCluster(parsed.data?.cluster);
  const server = await resolveDefaultServerEndpoint(cluster);
  const result = await gameCommand(
    cluster,
    server,
    'CreateAccount',
    { user_email: owner },
  );
  const created = createdAccount.safeParse(result);
  if (!created.success || created.data.user_email !== owner) {
    throw new ApiError(502, 'GAME_UNAVAILABLE', '游戏账号服务返回了无效数据。');
  }
  return { id: created.data.id };
}

export async function issueGameLoginTicket(
  ctx: UserContext,
  input: unknown,
): Promise<GameLoginTicket> {
  const owner = email(ctx);
  const parsed = issueTicketInput.safeParse(input);
  if (!parsed.success) {
    throw new ApiError(400, 'INVALID_INPUT', '请检查服务器编号与游戏账号参数。');
  }
  const cluster = await resolveCluster(parsed.data.cluster);
  let server: GameServerEndpoint;
  try {
    server = await getGameServerEndpoint(parsed.data.serverCode, cluster);
  } catch (error) {
    if (error instanceof ApiError) {
      if (error.status === 404 || error.status === 400) throw error;
      throw new ApiError(error.status, 'GAME_UNAVAILABLE', '游戏账号服务暂不可用。');
    }
    throw new ApiError(502, 'GAME_UNAVAILABLE', '游戏账号服务暂不可用。');
  }
  const result = await gameCommand(cluster, server, 'IssueLoginTicket', {
    account_id: parsed.data.accountId,
    user_email: owner,
  });
  const ticket = issuedTicket.safeParse(result);
  if (!ticket.success || ticket.data.account_id !== parsed.data.accountId) {
    throw new ApiError(502, 'GAME_UNAVAILABLE', '游戏账号服务返回了无效数据。');
  }
  return {
    ticket: ticket.data.ticket,
    expiresIn: ticket.data.expires_in,
    playWsUrl: server.playWsUrl,
    server: {
      code: server.code,
      name: server.name,
    },
    accountId: ticket.data.account_id,
  };
}

function email(ctx: UserContext) {
  if (!ctx.user.email || !ctx.user.email_confirmed_at) {
    throw new ApiError(403, 'EMAIL_UNVERIFIED', '请先验证邮箱。');
  }
  return ctx.user.email;
}

async function resolveCluster(
  cluster?: GameClusterConfig | string,
): Promise<GameClusterConfig> {
  if (cluster && typeof cluster !== 'string') return cluster;
  const trimmed = cluster?.trim();
  let resolved: GameClusterConfig | null;
  try {
    resolved = trimmed
      ? await getGameClusterByDomain(trimmed)
      : await getDefaultGameCluster();
  } catch (error) {
    if (error instanceof ApiError && error.status < 500) throw error;
    throw new ApiError(503, 'GAME_UNAVAILABLE', '游戏账号服务暂不可用。');
  }
  if (!resolved) {
    if (trimmed) {
      throw new ApiError(404, 'CLUSTER_NOT_FOUND', '集群配置不存在。');
    }
    throw new ApiError(503, 'GAME_UNAVAILABLE', '游戏账号服务未配置。');
  }
  return resolved;
}

async function resolveDefaultServerEndpoint(
  cluster: GameClusterConfig,
): Promise<GameServerEndpoint> {
  try {
    const servers = await listGameServers(cluster);
    if (servers.length === 0) {
      throw new ApiError(503, 'GAME_UNAVAILABLE', '当前没有在线的游戏服务器。');
    }
    return await getGameServerEndpoint(servers[0].code, cluster);
  } catch (error) {
    if (error instanceof ApiError) {
      throw new ApiError(error.status, 'GAME_UNAVAILABLE', '游戏账号服务暂不可用。');
    }
    throw new ApiError(502, 'GAME_UNAVAILABLE', '游戏账号服务暂不可用。');
  }
}

function gameBasicAuthorization(cluster: GameClusterConfig, url: URL) {
  const user = cluster.caddyUser;
  const password = cluster.caddyPassword;
  if (!user || !password) {
    if (url.protocol === 'https:') {
      throw new ApiError(503, 'GAME_UNAVAILABLE', '游戏账号服务未配置。');
    }
    return null;
  }
  return `Basic ${Buffer.from(`${user}:${password}`).toString('base64')}`;
}

async function gameCommand(
  cluster: GameClusterConfig,
  server: GameServerEndpoint,
  action: 'GetAccountList' | 'CreateAccount' | 'IssueLoginTicket',
  input: Record<string, unknown>,
): Promise<unknown> {
  const url = new URL(`${server.url}/api/game/command`);
  const authorization = gameBasicAuthorization(cluster, url);
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  if (authorization) headers.Authorization = authorization;
  let response: Response;
  try {
    response = await fetch(url, {
      method: 'POST',
      headers,
      body: JSON.stringify({ action, in: input }),
      cache: 'no-store',
      signal: AbortSignal.timeout(10000),
    });
  } catch {
    throw new ApiError(502, 'GAME_UNAVAILABLE', '游戏账号服务暂不可用。');
  }
  if (!response.ok) {
    const parsedErr = upstreamErrorBody.safeParse(
      await response.json().catch(() => null),
    );
    const errCode = parsedErr.success ? parsedErr.data.code : undefined;
    if (response.status === 429) {
      throw new ApiError(429, 'RATE_LIMITED', '操作过于频繁，请稍后重试。');
    }
    if (response.status === 409) {
      if (errCode === 'ACCOUNT_LIMIT_REACHED' || action === 'CreateAccount') {
        throw new ApiError(
          409,
          'GAME_ACCOUNT_LIMIT_REACHED',
          `每个社区账号最多创建 ${MAX_GAME_ACCOUNTS} 个游戏账号。`,
        );
      }
      throw new ApiError(409, 'GAME_ACCOUNT_EXISTS', '游戏账号名已被使用。');
    }
    if (
      action === 'IssueLoginTicket' &&
      (response.status === 403 || response.status === 404)
    ) {
      throw new ApiError(404, 'GAME_ACCOUNT_NOT_FOUND', '未找到对应的游戏账号。');
    }
    throw new ApiError(502, 'GAME_UNAVAILABLE', '游戏账号服务暂不可用。');
  }
  try {
    const data = z
      .object({ action: z.literal(action), out: z.unknown() })
      .safeParse(await response.json());
    if (data.success) return data.data.out;
    throw new Error('invalid command response');
  } catch {
    throw new ApiError(502, 'GAME_UNAVAILABLE', '游戏账号服务返回了无效数据。');
  }
}
