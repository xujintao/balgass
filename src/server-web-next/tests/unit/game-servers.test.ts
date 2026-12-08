import { afterEach, describe, expect, it, vi } from 'vitest';
import { listGameServers } from '../../src/lib/game-servers';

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
    vi.stubEnv('CONNECT_API_URL', 'http://localhost:8081/api/command');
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
});
