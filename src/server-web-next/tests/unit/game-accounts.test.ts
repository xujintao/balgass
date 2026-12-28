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

import {
  createGameAccount,
  issueGameLoginTicket,
  listClusterGameAccounts,
  listGameAccounts,
} from '../../src/lib/game-accounts';

const owner = 'player@example.com';
const ctx = {
  user: { email: owner, email_confirmed_at: '2026-10-01' },
} as Parameters<typeof listGameAccounts>[0];
const authorization = `Basic ${Buffer.from('nextjs:shared-password').toString('base64')}`;

afterEach(() => {
  clusterMock.getDefaultGameCluster.mockReset();
  clusterMock.getGameClusterByDomain.mockReset();
  clusterMock.listGameClusters.mockReset();
  vi.unstubAllGlobals();
});

function configured(
  connectApiUrl = 'https://game.r2f2.com/api/connect/command',
  caddyUser: string | null = 'nextjs',
  caddyPassword: string | null = 'shared-password',
) {
  const cluster = {
    id: 'cluster-1',
    name: { 'zh-CN': '国际服', en: 'Global', es: 'Global' },
    domain: 'game.r2f2.com',
    caddyUser,
    caddyPassword,
    isDefault: true,
    endpoints: {
      isLocal: connectApiUrl.startsWith('http://localhost'),
      gameConfigUrl: 'https://game.r2f2.com/config/',
      connectApiUrl,
    },
  };
  clusterMock.getDefaultGameCluster.mockResolvedValue(cluster);
  clusterMock.getGameClusterByDomain.mockResolvedValue(cluster);
}

function mockGameFlow(serverUrl: string, commandResponse: Response) {
  return vi
    .fn()
    .mockResolvedValueOnce(
      Response.json({
        action: 'GetServerList',
        out: { server_list: [{ code: 0, name: 'Regular', percent: 10, type: 0 }] },
      }),
    )
    .mockResolvedValueOnce(
      Response.json({
        action: 'GetServer',
        out: { server: { code: 0, name: 'Regular', url: serverUrl } },
      }),
    )
    .mockResolvedValueOnce(commandResponse);
}

describe('game account command service', () => {
  it('sends an authenticated list command for the verified owner and maps slot numbers', async () => {
    configured();
    const fetcher = mockGameFlow(
      'https://game.r2f2.com/s1',
      Response.json({
        action: 'GetAccountList',
        out: [
          {
            id: 11,
            name: 'u123456789',
            user_email: owner,
            characters: [{ name: 'Mage', level: 20, master_level: 3 }],
          },
          {
            id: 19,
            name: 'u987654321',
            user_email: owner,
            characters: null,
          },
        ],
      }),
    );
    vi.stubGlobal('fetch', fetcher);

    await expect(listGameAccounts(ctx)).resolves.toEqual([
      { id: 11, slot: 1, characters: [{ name: 'Mage', level: 23 }] },
      { id: 19, slot: 2, characters: [] },
    ]);
    const [url, init] = fetcher.mock.calls[2] as [URL, RequestInit];
    expect(url.toString()).toBe('https://game.r2f2.com/s1/api/game/command');
    expect(init.headers).toMatchObject({ Authorization: authorization });
    expect(JSON.parse(init.body as string)).toEqual({
      action: 'GetAccountList',
      in: { user_email: owner },
    });
  });

  it('creates a passwordless account with session ownership only', async () => {
    configured();
    const fetcher = mockGameFlow(
      'https://game.r2f2.com/s1',
      Response.json({
        action: 'CreateAccount',
        out: { id: 42, name: 'uabcdef123', user_email: owner },
      }),
    );
    vi.stubGlobal('fetch', fetcher);

    await expect(createGameAccount(ctx, {})).resolves.toEqual({ id: 42 });
    expect(JSON.parse(fetcher.mock.calls[2][1].body)).toEqual({
      action: 'CreateAccount',
      in: { user_email: owner },
    });
  });

  it('rejects username/password fields and maps upstream 409 limit errors', async () => {
    configured();
    await expect(
      createGameAccount(ctx, { name: 'hero', password: 'secret' }),
    ).rejects.toMatchObject({ status: 400, code: 'INVALID_INPUT' });

    vi.stubGlobal(
      'fetch',
      mockGameFlow(
        'https://game.r2f2.com/s1',
        Response.json(
          { code: 'ACCOUNT_LIMIT_REACHED', message: 'account limit reached' },
          { status: 409 },
        ),
      ),
    );
    await expect(createGameAccount(ctx)).rejects.toMatchObject({
      status: 409,
      code: 'GAME_ACCOUNT_LIMIT_REACHED',
    });
  });

  it('issues a single-use login ticket against the selected server endpoint', async () => {
    configured();
    const fetcher = vi
      .fn()
      .mockResolvedValueOnce(
        Response.json({
          action: 'GetServer',
          out: { server: { code: 2, name: 'PVP-2', url: 'https://game.r2f2.com/s2' } },
        }),
      )
      .mockResolvedValueOnce(
        Response.json({
          action: 'IssueLoginTicket',
          out: { ticket: 'tok-abc', expires_in: 30, account_id: 11 },
        }),
      );
    vi.stubGlobal('fetch', fetcher);

    await expect(
      issueGameLoginTicket(ctx, { cluster: 'game.r2f2.com', serverCode: 2, accountId: 11 }),
    ).resolves.toEqual({
      ticket: 'tok-abc',
      expiresIn: 30,
      playWsUrl: 'wss://game.r2f2.com/s2/api/game/play',
      server: { code: 2, name: 'PVP-2' },
      accountId: 11,
    });
    const [url, init] = fetcher.mock.calls[1] as [URL, RequestInit];
    expect(url.toString()).toBe('https://game.r2f2.com/s2/api/game/command');
    expect(JSON.parse(init.body as string)).toEqual({
      action: 'IssueLoginTicket',
      in: { account_id: 11, user_email: owner },
    });
  });

  it('maps forbidden or missing account on ticket issuance to 404 GAME_ACCOUNT_NOT_FOUND', async () => {
    configured();
    const fetcher = vi
      .fn()
      .mockResolvedValueOnce(
        Response.json({
          action: 'GetServer',
          out: { server: { code: 0, name: 'Regular', url: 'https://game.r2f2.com/s1' } },
        }),
      )
      .mockResolvedValueOnce(
        Response.json({ code: 'ACCOUNT_FORBIDDEN', message: 'forbidden' }, { status: 403 }),
      );
    vi.stubGlobal('fetch', fetcher);

    await expect(
      issueGameLoginTicket(ctx, { serverCode: 0, accountId: 99 }),
    ).rejects.toMatchObject({ status: 404, code: 'GAME_ACCOUNT_NOT_FOUND' });
  });

  it('rejects mismatched actions and another owner in the upstream result', async () => {
    configured();
    vi.stubGlobal(
      'fetch',
      mockGameFlow('https://game.r2f2.com/s1', Response.json({ action: 'DeleteAccount', out: [] })),
    );
    await expect(listGameAccounts(ctx)).rejects.toMatchObject({ code: 'GAME_UNAVAILABLE' });
    vi.stubGlobal(
      'fetch',
      mockGameFlow(
        'https://game.r2f2.com/s1',
        Response.json({
          action: 'GetAccountList',
          out: [{ id: 1, name: 'other', user_email: 'other@example.com', characters: null }],
        }),
      ),
    );
    await expect(listGameAccounts(ctx)).rejects.toMatchObject({ code: 'GAME_UNAVAILABLE' });
  });

  it('treats a nil upstream account slice as an empty list', async () => {
    configured();
    vi.stubGlobal(
      'fetch',
      mockGameFlow('https://game.r2f2.com/s1', Response.json({ action: 'GetAccountList', out: null })),
    );
    await expect(listGameAccounts(ctx)).resolves.toEqual([]);
  });

  it('allows local http command endpoint without Basic Auth credentials in non-production', async () => {
    configured('http://localhost:8080/api/connect/command', null, null);
    const fetcher = mockGameFlow(
      'http://localhost:8081',
      Response.json({ action: 'GetAccountList', out: [] }),
    );
    vi.stubGlobal('fetch', fetcher);

    await expect(listGameAccounts(ctx)).resolves.toEqual([]);
    const [url, init] = fetcher.mock.calls[2] as [URL, RequestInit];
    expect(url.toString()).toBe('http://localhost:8081/api/game/command');
    expect(init.headers).toEqual({ 'Content-Type': 'application/json' });
  });

  it('fails closed without Basic Auth credentials or with an insecure production URL', async () => {
    configured('https://game.r2f2.com/api/connect/command', 'nextjs', null);
    vi.stubGlobal(
      'fetch',
      mockGameFlow('https://game.r2f2.com/s1', Response.json({ action: 'GetAccountList', out: [] })),
    );
    await expect(listGameAccounts(ctx)).rejects.toMatchObject({ code: 'GAME_UNAVAILABLE' });
    configured();
    vi.stubGlobal(
      'fetch',
      mockGameFlow('http://game.r2f2.com/s1', Response.json({ action: 'GetAccountList', out: [] })),
    );
    await expect(listGameAccounts(ctx)).rejects.toMatchObject({ code: 'GAME_UNAVAILABLE' });
  });

  it('lists accounts grouped by every visible cluster and isolates cluster failures', async () => {
    const clusterA = {
      id: 'cluster-a',
      name: { 'zh-CN': '国际服', en: 'Global', es: 'Global' },
      domain: 'global.r2f2.com',
      caddyUser: 'nextjs',
      caddyPassword: 'shared-password',
      isDefault: true,
      endpoints: {
        isLocal: false,
        gameConfigUrl: 'https://global.r2f2.com/config/',
        connectApiUrl: 'https://global.r2f2.com/api/connect/command',
      },
    };
    const clusterB = {
      id: 'cluster-b',
      name: { 'zh-CN': '亚服', en: 'Asia', es: 'Asia' },
      domain: 'asia.r2f2.com',
      caddyUser: 'nextjs',
      caddyPassword: 'shared-password',
      isDefault: false,
      endpoints: {
        isLocal: false,
        gameConfigUrl: 'https://asia.r2f2.com/config/',
        connectApiUrl: 'https://asia.r2f2.com/api/connect/command',
      },
    };
    clusterMock.listGameClusters.mockResolvedValue([clusterA, clusterB]);
    const errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: URL | string, init?: RequestInit) => {
        const url = input.toString();
        const body = JSON.parse(String(init?.body ?? '{}')) as { action?: string };
        if (url === 'https://asia.r2f2.com/api/connect/command') {
          return new Response('unavailable', { status: 503 });
        }
        if (url === 'https://global.r2f2.com/api/connect/command') {
          if (body.action === 'GetServerList') {
            return Response.json({
              action: 'GetServerList',
              out: { server_list: [{ code: 0, name: 'Regular', percent: 10, type: 0 }] },
            });
          }
          if (body.action === 'GetServer') {
            return Response.json({
              action: 'GetServer',
              out: { server: { code: 0, name: 'Regular', url: 'https://global.r2f2.com/s1' } },
            });
          }
        }
        if (url === 'https://global.r2f2.com/s1/api/game/command') {
          return Response.json({
            action: 'GetAccountList',
            out: [
              {
                id: 7,
                name: 'u7',
                user_email: owner,
                characters: [{ name: 'Knight', level: 10, master_level: 2 }],
              },
            ],
          });
        }
        throw new Error(`Unexpected fetch: ${url}`);
      }),
    );

    try {
      await expect(listClusterGameAccounts(ctx)).resolves.toEqual([
        {
          cluster: { domain: 'global.r2f2.com', name: clusterA.name },
          accounts: [
            { id: 7, slot: 1, characters: [{ name: 'Knight', level: 12 }] },
          ],
        },
        {
          cluster: { domain: 'asia.r2f2.com', name: clusterB.name },
          accounts: null,
          errorCode: 'GAME_UNAVAILABLE',
        },
      ]);
    } finally {
      errorSpy.mockRestore();
    }
  });

  it('rejects unverified emails before listing clusters and returns empty when no clusters exist', async () => {
    const unverifiedCtx = {
      user: { email: owner, email_confirmed_at: undefined },
    } as Parameters<typeof listClusterGameAccounts>[0];
    await expect(listClusterGameAccounts(unverifiedCtx)).rejects.toMatchObject({
      status: 403,
      code: 'EMAIL_UNVERIFIED',
    });
    expect(clusterMock.listGameClusters).not.toHaveBeenCalled();

    clusterMock.listGameClusters.mockResolvedValue([]);
    await expect(listClusterGameAccounts(ctx)).resolves.toEqual([]);
  });
});
