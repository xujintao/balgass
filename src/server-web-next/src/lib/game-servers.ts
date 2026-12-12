import { z } from 'zod';
import { ApiError } from './errors';
import { getDefaultGameCluster } from './game-clusters';

export interface GameServer {
  code: number;
  name: string;
  percent: number;
  nonPvp: boolean;
}

export interface GameServerConnection {
  code: number;
  name: string;
  wsUrl: string;
}

export interface GameServerEndpoint extends GameServerConnection {
  url: string;
}

const serverState = z.object({
  code: z.number().int().min(0),
  name: z.string().min(1),
  percent: z.number().int().min(0).max(100),
  type: z.number().int(),
});
const serverListReply = z.object({
  action: z.literal('GetServerList'),
  out: z.object({
    server_list: z.array(serverState).nullable(),
  }),
});
const serverConfig = z.object({
  code: z.number().int().min(0).max(65535),
  name: z.string().min(1),
  url: z.string().min(1),
});
const serverReply = z.object({
  action: z.literal('GetServer'),
  out: z.object({
    server: serverConfig,
  }),
});

export async function listGameServers(): Promise<GameServer[]> {
  const payload = await connectRequest('GetServerList', {});
  const parsed = serverListReply.safeParse(payload);
  if (!parsed.success) {
    throw new ApiError(502, 'GAME_SERVERS_UNAVAILABLE', '游戏服务器列表返回了无效数据。');
  }
  return (parsed.data.out.server_list ?? []).map((item) => ({
    code: item.code,
    name: item.name,
    percent: item.percent,
    nonPvp: item.type === 1,
  }));
}

export async function getGameServerEndpoint(code: number): Promise<GameServerEndpoint> {
  if (!Number.isInteger(code) || code < 0 || code > 65535) {
    throw new ApiError(400, 'INVALID_INPUT', '服务器编号无效。');
  }
  const payload = await connectRequest('GetServer', { code });
  const parsed = serverReply.safeParse(payload);
  if (!parsed.success) {
    throw new ApiError(502, 'GAME_SERVERS_UNAVAILABLE', '游戏服务器信息返回了无效数据。');
  }
  const server = parsed.data.out.server;
  const base = parseServerBaseUrl(server.url);
  return {
    code: server.code,
    name: server.name,
    url: base.baseUrl,
    wsUrl: base.wsUrl,
  };
}

export async function getGameServer(code: number): Promise<GameServerConnection> {
  const server = await getGameServerEndpoint(code);
  return {
    code: server.code,
    name: server.name,
    wsUrl: server.wsUrl,
  };
}

export async function getDefaultGameServerEndpoint(): Promise<GameServerEndpoint> {
  const servers = await listGameServers();
  if (servers.length === 0) {
    throw new ApiError(503, 'GAME_UNAVAILABLE', '当前没有在线的游戏服务器。');
  }
  return getGameServerEndpoint(servers[0].code);
}

async function connectRequest(action: 'GetServerList' | 'GetServer', input: Record<string, unknown>): Promise<unknown> {
  const url = await endpoint();
  let response: Response;
  try {
    response = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ action, in: input }),
      cache: 'no-store',
      signal: AbortSignal.timeout(5000),
    });
  } catch {
    throw new ApiError(502, 'GAME_SERVERS_UNAVAILABLE', '游戏服务器列表暂不可用。');
  }
  if (!response.ok) {
    if (action === 'GetServer' && response.status === 404) {
      throw new ApiError(404, 'GAME_SERVER_NOT_FOUND', '目标游戏服务器不存在或已离线。');
    }
    throw new ApiError(502, 'GAME_SERVERS_UNAVAILABLE', '游戏服务器列表暂不可用。');
  }
  try {
    return await response.json();
  } catch {
    throw new ApiError(502, 'GAME_SERVERS_UNAVAILABLE', '游戏服务器列表返回了无效数据。');
  }
}

function parseServerBaseUrl(raw: string): { baseUrl: string; wsUrl: string } {
  if (raw.endsWith('/')) {
    throw new ApiError(502, 'GAME_SERVERS_UNAVAILABLE', '游戏服务器地址配置无效。');
  }
  let url: URL;
  try {
    url = new URL(raw);
  } catch {
    throw new ApiError(502, 'GAME_SERVERS_UNAVAILABLE', '游戏服务器地址配置无效。');
  }
  const local = ['localhost', '127.0.0.1', '[::1]'].includes(url.hostname);
  const protocolValid =
    url.protocol === 'https:' ||
    (process.env.NODE_ENV !== 'production' && url.protocol === 'http:' && local);
  if (!protocolValid || url.username || url.password || url.search || url.hash) {
    throw new ApiError(502, 'GAME_SERVERS_UNAVAILABLE', '游戏服务器地址配置无效。');
  }
  const basePath = url.pathname === '/' ? '' : url.pathname;
  const baseUrl = `${url.origin}${basePath}`;
  const wsProtocol = url.protocol === 'https:' ? 'wss:' : 'ws:';
  const wsUrl = `${wsProtocol}//${url.host}${basePath}/api/game`;
  return { baseUrl, wsUrl };
}

async function endpoint(): Promise<URL> {
  let cluster;
  try {
    cluster = await getDefaultGameCluster();
  } catch {
    throw new ApiError(503, 'GAME_SERVERS_UNAVAILABLE', '游戏服务器列表服务暂不可用。');
  }
  const value = cluster?.endpoints.connectApiUrl;
  if (!value) throw new ApiError(503, 'GAME_SERVERS_UNAVAILABLE', '游戏服务器列表服务未配置。');
  let url: URL;
  try {
    url = new URL(value);
  } catch {
    throw new ApiError(503, 'GAME_SERVERS_UNAVAILABLE', '游戏服务器列表服务配置无效。');
  }
  const local = ['localhost', '127.0.0.1', '[::1]'].includes(url.hostname);
  if (url.protocol !== 'https:' && !(process.env.NODE_ENV !== 'production' && url.protocol === 'http:' && local)) {
    throw new ApiError(503, 'GAME_SERVERS_UNAVAILABLE', '游戏服务器列表服务配置无效。');
  }
  return url;
}
