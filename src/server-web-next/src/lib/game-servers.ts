import { z } from 'zod';
import { ApiError } from './errors';

export interface GameServer {
  code: number;
  name: string;
  percent: number;
  nonPvp: boolean;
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

export async function listGameServers(): Promise<GameServer[]> {
  const url = endpoint();
  let response: Response;
  try {
    response = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ action: 'GetServerList', in: {} }),
      cache: 'no-store',
      signal: AbortSignal.timeout(5000),
    });
  } catch {
    throw new ApiError(502, 'GAME_SERVERS_UNAVAILABLE', '游戏服务器列表暂不可用。');
  }
  if (!response.ok) {
    throw new ApiError(502, 'GAME_SERVERS_UNAVAILABLE', '游戏服务器列表暂不可用。');
  }
  let payload: unknown;
  try {
    payload = await response.json();
  } catch {
    throw new ApiError(502, 'GAME_SERVERS_UNAVAILABLE', '游戏服务器列表返回了无效数据。');
  }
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

function endpoint(): URL {
  const value = process.env.CONNECT_API_URL;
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
