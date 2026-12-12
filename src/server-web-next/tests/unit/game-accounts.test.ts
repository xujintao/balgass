import { afterEach, describe, expect, it, vi } from 'vitest';

const clusterMock = vi.hoisted(() => ({
  getDefaultGameCluster: vi.fn(),
}));
vi.mock('../../src/lib/game-clusters', () => ({
  getDefaultGameCluster: clusterMock.getDefaultGameCluster,
}));

import { createGameAccount, listGameAccounts } from '../../src/lib/game-accounts';

const owner = 'player@example.com';
const ctx = { user: { email: owner, email_confirmed_at: '2026-10-01' } } as Parameters<typeof listGameAccounts>[0];
const authorization = `Basic ${Buffer.from('nextjs:shared-password').toString('base64')}`;

afterEach(() => {
  clusterMock.getDefaultGameCluster.mockReset();
  vi.unstubAllGlobals();
});

function configured(
  connectApiUrl = 'https://game.r2f2.com/api/connect/command',
  caddyUser: string | null = 'nextjs',
  caddyPassword: string | null = 'shared-password',
) {
  clusterMock.getDefaultGameCluster.mockResolvedValue({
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
  });
}

function mockGameFlow(serverUrl: string, commandResponse: Response) {
  return vi.fn()
    .mockResolvedValueOnce(Response.json({
      action: 'GetServerList',
      out: { server_list: [{ code: 0, name: 'Regular', percent: 10, type: 0 }] },
    }))
    .mockResolvedValueOnce(Response.json({
      action: 'GetServer',
      out: { server: { code: 0, name: 'Regular', url: serverUrl } },
    }))
    .mockResolvedValueOnce(commandResponse);
}

describe('game account command service', () => {
  it('sends an authenticated list command for the verified owner and narrows the result', async () => {
    configured();
    const fetcher = mockGameFlow(
      'https://game.r2f2.com/s1',
      Response.json({
        action: 'GetAccountList',
        out: [{ name: 'hero', user_email: owner, password: 'secret', characters: [{ name: 'Mage', level: 20, master_level: 3 }] }],
      }),
    );
    vi.stubGlobal('fetch', fetcher);

    await expect(listGameAccounts(ctx)).resolves.toEqual([{ name: 'hero', characters: [{ name: 'Mage', level: 23 }] }]);
    const [url, init] = fetcher.mock.calls[2] as [URL, RequestInit];
    expect(url.toString()).toBe('https://game.r2f2.com/s1/api/game/command');
    expect(init.headers).toMatchObject({ Authorization: authorization });
    expect(JSON.parse(init.body as string)).toEqual({ action: 'GetAccountList', in: { user_email: owner } });
  });

  it('sends creation with session ownership and without confirmation password', async () => {
    configured();
    const fetcher = mockGameFlow(
      'https://game.r2f2.com/s1',
      Response.json({ action: 'CreateAccount', out: { name: 'hero', user_email: owner } }),
    );
    vi.stubGlobal('fetch', fetcher);

    await expect(createGameAccount(ctx, { name: 'hero', password: 'secret', passwordConfirmation: 'secret' })).resolves.toEqual({ name: 'hero' });
    expect(JSON.parse(fetcher.mock.calls[2][1].body)).toEqual({
      action: 'CreateAccount', in: { name: 'hero', password: 'secret', user_email: owner },
    });
  });

  it('rejects mismatched actions and another owner in the upstream result', async () => {
    configured();
    vi.stubGlobal('fetch', mockGameFlow('https://game.r2f2.com/s1', Response.json({ action: 'DeleteAccount', out: [] })));
    await expect(listGameAccounts(ctx)).rejects.toMatchObject({ code: 'GAME_UNAVAILABLE' });
    vi.stubGlobal('fetch', mockGameFlow('https://game.r2f2.com/s1', Response.json({
      action: 'GetAccountList', out: [{ name: 'other', user_email: 'other@example.com', characters: null }],
    })));
    await expect(listGameAccounts(ctx)).rejects.toMatchObject({ code: 'GAME_UNAVAILABLE' });
  });

  it('treats a nil upstream account slice as an empty list', async () => {
    configured();
    vi.stubGlobal('fetch', mockGameFlow('https://game.r2f2.com/s1', Response.json({ action: 'GetAccountList', out: null })));
    await expect(listGameAccounts(ctx)).resolves.toEqual([]);
  });

  it('allows local http command endpoint without Basic Auth credentials in non-production', async () => {
    configured('http://localhost:8080/api/connect/command', null, null);
    const fetcher = mockGameFlow('http://localhost:8081', Response.json({ action: 'GetAccountList', out: [] }));
    vi.stubGlobal('fetch', fetcher);

    await expect(listGameAccounts(ctx)).resolves.toEqual([]);
    const [url, init] = fetcher.mock.calls[2] as [URL, RequestInit];
    expect(url.toString()).toBe('http://localhost:8081/api/game/command');
    expect(init.headers).toEqual({ 'Content-Type': 'application/json' });
  });

  it('fails closed without Basic Auth credentials or with an insecure production URL', async () => {
    configured('https://game.r2f2.com/api/connect/command', 'nextjs', null);
    vi.stubGlobal('fetch', mockGameFlow('https://game.r2f2.com/s1', Response.json({ action: 'GetAccountList', out: [] })));
    await expect(listGameAccounts(ctx)).rejects.toMatchObject({ code: 'GAME_UNAVAILABLE' });
    configured();
    vi.stubGlobal('fetch', mockGameFlow('http://game.r2f2.com/s1', Response.json({ action: 'GetAccountList', out: [] })));
    await expect(listGameAccounts(ctx)).rejects.toMatchObject({ code: 'GAME_UNAVAILABLE' });
  });
});
