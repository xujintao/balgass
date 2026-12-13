import { afterEach, describe, expect, it, vi } from 'vitest';

const clusterMock = vi.hoisted(() => ({
  getDefaultGameCluster: vi.fn(),
  getGameClusterByDomain: vi.fn(),
  listGameClusters: vi.fn(),
}));
vi.mock('../../src/lib/game-clusters', () => ({
  getDefaultGameCluster: clusterMock.getDefaultGameCluster,
  getGameClusterByDomain: clusterMock.getGameClusterByDomain,
  listGameClusters: clusterMock.listGameClusters,
}));

import { ApiError } from '../../src/lib/errors';
import {
  getDefaultGameServerEndpoint,
  getGameServer,
  listClusterGameServers,
  listGameServers,
} from '../../src/lib/game-servers';

function setConnectUrl(connectApiUrl: string | null) {
  if (!connectApiUrl) {
    clusterMock.getDefaultGameCluster.mockResolvedValue(null);
    return;
  }
  clusterMock.getDefaultGameCluster.mockResolvedValue({
    id: 'cluster-1',
    name: { 'zh-CN': '国际服', en: 'Global', es: 'Global' },
    domain: 'game.r2f2.com',
    caddyUser: null,
    caddyPassword: null,
    isDefault: true,
    endpoints: {
      isLocal: connectApiUrl.startsWith('http://localhost'),
      gameConfigUrl: 'https://game.r2f2.com/config/',
      connectApiUrl,
    },
  });
}

afterEach(() => {
  clusterMock.getDefaultGameCluster.mockReset();
  clusterMock.getGameClusterByDomain.mockReset();
  clusterMock.listGameClusters.mockReset();
  vi.unstubAllGlobals();
});

describe('game server list service', () => {
  it('queries connect server and maps server states', async () => {
    setConnectUrl('https://game.r2f2.com/api/connect/command');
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
    setConnectUrl('http://localhost:8080/api/connect/command');
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        Response.json({ action: 'GetServerList', out: { server_list: null } }),
      ),
    );

    await expect(listGameServers()).resolves.toEqual([]);
  });

  it('fails closed when default cluster is missing or insecure', async () => {
    setConnectUrl(null);
    await expect(listGameServers()).rejects.toMatchObject({
      status: 503,
      code: 'GAME_SERVERS_UNAVAILABLE',
    });

    setConnectUrl('http://game.r2f2.com/api/connect/command');
    await expect(listGameServers()).rejects.toMatchObject({
      status: 503,
      code: 'GAME_SERVERS_UNAVAILABLE',
    });
  });

  it('rejects non-ok responses and malformed payloads', async () => {
    setConnectUrl('https://game.r2f2.com/api/connect/command');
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

  it('resolves a single server playWsUrl from GetServer', async () => {
    setConnectUrl('https://game.r2f2.com/api/connect/command');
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
      playWsUrl: 'wss://game.r2f2.com/s2/api/game/play',
    });
    expect(JSON.parse((fetcher.mock.calls[0][1] as RequestInit).body as string)).toEqual({
      action: 'GetServer',
      in: { code: 1 },
    });
  });

  it('maps 404, invalid code, and insecure server url when fetching a single server', async () => {
    setConnectUrl('http://localhost:8080/api/connect/command');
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
    setConnectUrl('http://localhost:8080/api/connect/command');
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
      playWsUrl: 'ws://localhost:8081/api/game/play',
      watchWsUrl: 'ws://localhost:8081/api/game/watch',
    });
  });

  it('queries servers by cluster domain and forwards 400/404 cluster errors', async () => {
    clusterMock.getGameClusterByDomain.mockResolvedValueOnce({
      id: 'cluster-2',
      name: { 'zh-CN': '美服', en: 'US', es: 'US' },
      domain: 'us.r2f2.com',
      caddyUser: null,
      caddyPassword: null,
      isDefault: false,
      endpoints: {
        isLocal: false,
        gameConfigUrl: 'https://us.r2f2.com/config/',
        connectApiUrl: 'https://us.r2f2.com/api/connect/command',
      },
    });
    const fetcher = vi.fn().mockResolvedValue(
      Response.json({
        action: 'GetServerList',
        out: { server_list: [{ code: 2, name: 'US-1', percent: 50, type: 0 }] },
      }),
    );
    vi.stubGlobal('fetch', fetcher);

    await expect(listGameServers('us.r2f2.com', { includeLocal: false })).resolves.toEqual([
      { code: 2, name: 'US-1', percent: 50, nonPvp: false },
    ]);
    expect(clusterMock.getGameClusterByDomain).toHaveBeenCalledWith('us.r2f2.com', {
      includeLocal: false,
    });
    expect((fetcher.mock.calls[0][0] as URL).toString()).toBe(
      'https://us.r2f2.com/api/connect/command',
    );

    clusterMock.getGameClusterByDomain.mockResolvedValueOnce(null);
    await expect(listGameServers('localhost', { includeLocal: false })).rejects.toMatchObject({
      status: 404,
      code: 'CLUSTER_NOT_FOUND',
    });

    clusterMock.getGameClusterByDomain.mockRejectedValueOnce(
      new ApiError(400, 'INVALID_INPUT', '集群域名无效。'),
    );
    await expect(listGameServers('bad/domain')).rejects.toMatchObject({
      status: 400,
      code: 'INVALID_INPUT',
    });
  });

  it('aggregates cluster server lists while isolating single-cluster failures', async () => {
    clusterMock.listGameClusters.mockResolvedValue([
      {
        id: 'cluster-1',
        name: { 'zh-CN': '国际服', en: 'Global', es: 'Global' },
        domain: 'game.r2f2.com',
        caddyUser: null,
        caddyPassword: null,
        isDefault: true,
        endpoints: {
          isLocal: false,
          gameConfigUrl: 'https://game.r2f2.com/config/',
          connectApiUrl: 'https://game.r2f2.com/api/connect/command',
        },
      },
      {
        id: 'cluster-2',
        name: { 'zh-CN': '美服', en: 'US', es: 'US' },
        domain: 'us.r2f2.com',
        caddyUser: null,
        caddyPassword: null,
        isDefault: false,
        endpoints: {
          isLocal: false,
          gameConfigUrl: 'https://us.r2f2.com/config/',
          connectApiUrl: 'https://us.r2f2.com/api/connect/command',
        },
      },
    ]);
    const errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});
    const fetcher = vi.fn().mockImplementation((url: URL) => {
      if (url.hostname === 'game.r2f2.com') {
        return Promise.resolve(
          Response.json({
            action: 'GetServerList',
            out: { server_list: [{ code: 0, name: 'Global-1', percent: 25, type: 1 }] },
          }),
        );
      }
      return Promise.reject(new Error('connect timeout'));
    });
    vi.stubGlobal('fetch', fetcher);

    try {
      await expect(listClusterGameServers({ includeLocal: false })).resolves.toEqual([
        {
          cluster: {
            domain: 'game.r2f2.com',
            name: { 'zh-CN': '国际服', en: 'Global', es: 'Global' },
          },
          servers: [{ code: 0, name: 'Global-1', percent: 25, nonPvp: true }],
        },
        {
          cluster: {
            domain: 'us.r2f2.com',
            name: { 'zh-CN': '美服', en: 'US', es: 'US' },
          },
          servers: null,
        },
      ]);
      expect(clusterMock.listGameClusters).toHaveBeenCalledWith({ includeLocal: false });
    } finally {
      errorSpy.mockRestore();
    }
  });
});
