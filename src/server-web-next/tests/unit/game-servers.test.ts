import { afterEach, describe, expect, it, vi } from 'vitest';
import { getDefaultGameServerEndpoint, getGameServer, listGameServers } from '../../src/lib/game-servers';

afterEach(() => {
  vi.unstubAllEnvs();
  vi.unstubAllGlobals();
});

describe('game server list service', () => {
  it('queries connect server and maps server states', async () => {
    vi.stubEnv('CONNECT_API_URL', 'https://game.r2f2.com/api/connect/command');
    const fetcher = vi.fn().mockResolvedValue(
      Response.json({
        action: 'GetServerList',
        out: {
          server_list: [
            { code: 0, name: 'Server 1', percent: 35, type: 0 },
            { code: 1, name: 'Server 2', percent: 10, type: 1 },
          ],
        },
      }),
    );
    vi.stubGlobal('fetch', fetcher);

    await expect(listGameServers()).resolves.toEqual([
      { code: 0, name: 'Server 1', percent: 35, nonPvp: false },
      { code: 1, name: 'Server 2', percent: 10, nonPvp: true },
    ]);
    const [url, init] = fetcher.mock.calls[0] as [URL, RequestInit];
    expect(url.toString()).toBe('https://game.r2f2.com/api/connect/command');
    expect(init.method).toBe('POST');
    expect(JSON.parse(init.body as string)).toEqual({
      action: 'GetServerList',
      in: {},
    });
  });

  it('treats a null server_list as an empty array', async () => {
    vi.stubEnv('CONNECT_API_URL', 'http://localhost:8080/api/connect/command');
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        Response.json({ action: 'GetServerList', out: { server_list: null } }),
      ),
    );

    await expect(listGameServers()).resolves.toEqual([]);
  });

  it('fails closed when CONNECT_API_URL is missing or insecure', async () => {
    vi.stubEnv('CONNECT_API_URL', '');
    await expect(listGameServers()).rejects.toMatchObject({
      status: 503,
      code: 'GAME_SERVERS_UNAVAILABLE',
    });

    vi.stubEnv('CONNECT_API_URL', 'http://game.r2f2.com/api/connect/command');
    await expect(listGameServers()).rejects.toMatchObject({
      status: 503,
      code: 'GAME_SERVERS_UNAVAILABLE',
    });
  });

  it('rejects non-ok responses and malformed payloads', async () => {
    vi.stubEnv('CONNECT_API_URL', 'https://game.r2f2.com/api/connect/command');
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(new Response('bad gateway', { status: 502 })),
    );
    await expect(listGameServers()).rejects.toMatchObject({
      status: 502,
      code: 'GAME_SERVERS_UNAVAILABLE',
    });

    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        Response.json({
          action: 'GetServerList',
          out: { server_list: [{ code: 0, name: 'Broken', percent: 120, type: 0 }] },
        }),
      ),
    );
    await expect(listGameServers()).rejects.toMatchObject({
      status: 502,
      code: 'GAME_SERVERS_UNAVAILABLE',
    });
  });

  it('resolves a single server wsUrl from GetServer', async () => {
    vi.stubEnv('CONNECT_API_URL', 'https://game.r2f2.com/api/connect/command');
    const fetcher = vi.fn().mockResolvedValue(
      Response.json({
        action: 'GetServer',
        out: {
          server: { code: 1, name: 'Server 2', url: 'https://game.r2f2.com/s2' },
        },
      }),
    );
    vi.stubGlobal('fetch', fetcher);

    await expect(getGameServer(1)).resolves.toEqual({
      code: 1,
      name: 'Server 2',
      wsUrl: 'wss://game.r2f2.com/s2/api/game',
    });
    expect(JSON.parse((fetcher.mock.calls[0][1] as RequestInit).body as string)).toEqual({
      action: 'GetServer',
      in: { code: 1 },
    });
  });

  it('maps 404, invalid code, and insecure server url when fetching a single server', async () => {
    vi.stubEnv('CONNECT_API_URL', 'http://localhost:8080/api/connect/command');
    await expect(getGameServer(-1)).rejects.toMatchObject({ status: 400, code: 'INVALID_INPUT' });
    await expect(getGameServer(70000)).rejects.toMatchObject({ status: 400, code: 'INVALID_INPUT' });

    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('not found', { status: 404 })));
    await expect(getGameServer(9)).rejects.toMatchObject({ status: 404, code: 'GAME_SERVER_NOT_FOUND' });

    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        Response.json({
          action: 'GetServer',
          out: { server: { code: 0, name: 'Bad', url: 'http://game.r2f2.com/s1' } },
        }),
      ),
    );
    await expect(getGameServer(0)).rejects.toMatchObject({ status: 502, code: 'GAME_SERVERS_UNAVAILABLE' });
  });

  it('resolves default server endpoint from server list and GetServer', async () => {
    vi.stubEnv('CONNECT_API_URL', 'http://localhost:8080/api/connect/command');
    const fetcher = vi.fn()
      .mockResolvedValueOnce(
        Response.json({
          action: 'GetServerList',
          out: { server_list: [{ code: 0, name: 'Regular', percent: 10, type: 0 }] },
        }),
      )
      .mockResolvedValueOnce(
        Response.json({
          action: 'GetServer',
          out: { server: { code: 0, name: 'Regular', url: 'http://localhost:8081' } },
        }),
      );
    vi.stubGlobal('fetch', fetcher);

    await expect(getDefaultGameServerEndpoint()).resolves.toEqual({
      code: 0,
      name: 'Regular',
      url: 'http://localhost:8081',
      wsUrl: 'ws://localhost:8081/api/game',
    });
  });
});
