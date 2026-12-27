import { beforeEach, describe, expect, it, vi } from 'vitest';
vi.mock('server-only', () => ({}));
vi.mock('../../src/lib/item-orders', () => ({
  createOrder: vi.fn().mockResolvedValue({ id: 'order-1', status: 'PENDING' }),
  listOrders: vi.fn().mockResolvedValue([]),
}));
const adminMock = vi.hoisted(() => ({
  list: vi.fn(),
  change: vi.fn(),
}));
vi.mock('../../src/lib/admin-users', () => ({
  listAdminUsers: adminMock.list,
  changeUserRole: adminMock.change,
}));
const clusterMock = vi.hoisted(() => ({
  getDefault: vi.fn(),
  getByDomain: vi.fn(),
  getPublic: vi.fn(),
  listPublic: vi.fn(),
  listAll: vi.fn(),
  list: vi.fn(),
  create: vi.fn(),
  update: vi.fn(),
  remove: vi.fn(),
}));
vi.mock('../../src/lib/game-clusters', () => ({
  GAME_MAP_NAMES_CACHE_TAG: 'game-map-names',
  ITEM_CATALOG_CACHE_TAG: 'item-catalog',
  getDefaultGameCluster: clusterMock.getDefault,
  getGameClusterByDomain: clusterMock.getByDomain,
  getPublicGameCluster: clusterMock.getPublic,
  listPublicGameClusters: clusterMock.listPublic,
  listGameClusters: clusterMock.listAll,
  listAdminGameClusters: clusterMock.list,
  createAdminGameCluster: clusterMock.create,
  updateAdminGameCluster: clusterMock.update,
  deleteAdminGameCluster: clusterMock.remove,
}));
const mock = vi.hoisted(() => ({
  jar: new Map<string, string>(),
  user: {
    id: 'user-a',
    email: 'me@example.com',
    email_confirmed_at: '2026-01-01',
  },
  send: vi.fn(),
  findAuthUser: vi.fn(),
  verify: vi.fn(),
  refresh: vi.fn(),
  getUser: vi.fn(),
  signOut: vi.fn(),
  start: vi.fn(),
  passkeyVerify: vi.fn(),
}));
vi.mock('next/headers', () => ({
  cookies: async () => ({
    get: (key: string) =>
      mock.jar.has(key) ? { value: mock.jar.get(key) } : undefined,
    set: (key: string, value: string) => mock.jar.set(key, value),
    delete: (key: string) => mock.jar.delete(key),
  }),
}));
vi.mock('../../src/lib/supabase', () => ({
  supabase: () => ({
    auth: {
      signInWithOtp: mock.send,
      verifyOtp: mock.verify,
      getUser: mock.getUser,
      refreshSession: mock.refresh,
      admin: { signOut: mock.signOut },
      passkey: {
        startAuthentication: mock.start,
        verifyAuthentication: mock.passkeyVerify,
      },
    },
  }),
}));
vi.mock('../../src/lib/auth-user-lookup', () => ({
  findAuthUserByEmail: mock.findAuthUser,
}));
vi.mock('../../src/lib/profile', () => ({
  ensureProfile: vi.fn().mockResolvedValue(undefined),
  me: vi.fn(),
  changeNickname: vi.fn(),
}));
import { handle } from '../../src/lib/api';
import { createOrder, listOrders } from '../../src/lib/item-orders';
import { context, ACCESS_COOKIE, REFRESH_COOKIE } from '../../src/lib/session';
const session = {
  access_token: 'access',
  refresh_token: 'refresh',
  expires_at: 2000000000,
  user: mock.user,
};
function request(
  path: string,
  body: unknown = {},
  headers: Record<string, string> = {},
) {
  return new Request(`http://localhost:3000/api/v1/${path}`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Origin: 'http://localhost:3000',
      ...headers,
    },
    body: JSON.stringify(body),
  });
}
beforeEach(() => {
  vi.clearAllMocks();
  mock.jar.clear();
  process.env.SUPABASE_URL = 'http://127.0.0.1:54321';
  process.env.SUPABASE_PUBLISHABLE_KEY = 'public';
  process.env.APP_ORIGIN = 'http://localhost:3000';
  mock.send.mockResolvedValue({ error: null });
  mock.findAuthUser.mockResolvedValue(null);
  mock.verify.mockResolvedValue({ data: { session }, error: null });
  mock.refresh.mockResolvedValue({ data: { session }, error: null });
  mock.getUser.mockResolvedValue({ data: { user: mock.user }, error: null });
  mock.signOut.mockResolvedValue({ error: null });
  adminMock.list.mockResolvedValue({ users: [], page: 1, pageSize: 20, total: 0, totalPages: 0 });
  adminMock.change.mockResolvedValue({ id: 'd6ea38c0-c66a-49cc-a6dc-184ec0279c68', role: 'admin' });
});
describe('管理员用户 API', () => {
  it('未登录无法获取用户列表或修改角色', async () => {
    expect((await handle(new Request('http://localhost:3000/api/v1/admin/users'), 'admin/users')).status).toBe(401);
    const path = 'admin/users/d6ea38c0-c66a-49cc-a6dc-184ec0279c68/role';
    expect((await handle(new Request(`http://localhost:3000/api/v1/${path}`, {
      method: 'PATCH', headers: { Origin: 'http://localhost:3000', 'Content-Type': 'application/json' },
      body: JSON.stringify({ role: 'admin' }),
    }), path)).status).toBe(401);
  });
  it('已登录管理员列表分页并限制角色输入', async () => {
    mock.jar.set(ACCESS_COOKIE, 'access');
    const response = await handle(new Request('http://localhost:3000/api/v1/admin/users?page=2'), 'admin/users');
    expect(response.status).toBe(200);
    expect(adminMock.list).toHaveBeenCalledWith(expect.objectContaining({ user: mock.user }), 2);
    const invalid = await handle(new Request('http://localhost:3000/api/v1/admin/users?page=0'), 'admin/users');
    expect(invalid.status).toBe(400);
    const rolePath = 'admin/users/d6ea38c0-c66a-49cc-a6dc-184ec0279c68/role';
    const badRole = await handle(new Request(`http://localhost:3000/api/v1/${rolePath}`, {
      method: 'PATCH', headers: { Origin: 'http://localhost:3000', 'Content-Type': 'application/json' },
      body: JSON.stringify({ role: 'owner' }),
    }), rolePath);
    expect(badRole.status).toBe(400);
    const changed = await handle(new Request(`http://localhost:3000/api/v1/${rolePath}`, {
      method: 'PATCH', headers: { Origin: 'http://localhost:3000', 'Content-Type': 'application/json' },
      body: JSON.stringify({ role: 'admin' }),
    }), rolePath);
    expect(changed.status).toBe(200);
    expect(adminMock.change).toHaveBeenCalledWith(expect.objectContaining({ user: mock.user }), 'd6ea38c0-c66a-49cc-a6dc-184ec0279c68', 'admin');
  });
  it('集群配置管理接口需要登录态与来源校验', async () => {
    clusterMock.list.mockResolvedValue([]);
    clusterMock.create.mockResolvedValue({ id: 'd6ea38c0-c66a-49cc-a6dc-184ec0279c68', domain: 'game.r2f2.com' });
    clusterMock.update.mockResolvedValue({ id: 'd6ea38c0-c66a-49cc-a6dc-184ec0279c68', isDefault: true });
    clusterMock.remove.mockResolvedValue({ id: 'd6ea38c0-c66a-49cc-a6dc-184ec0279c68', deleted: true });

    expect((await handle(new Request('http://localhost:3000/api/v1/admin/clusters'), 'admin/clusters')).status).toBe(401);
    mock.jar.set(ACCESS_COOKIE, 'access');
    expect((await handle(new Request('http://localhost:3000/api/v1/admin/clusters'), 'admin/clusters')).status).toBe(200);
    expect(clusterMock.list).toHaveBeenCalledWith(expect.objectContaining({ user: mock.user }));

    const createPayload = { name: { 'zh-CN': '国际服', en: 'Global', es: 'Global' }, domain: 'game.r2f2.com' };
    const created = await handle(request('admin/clusters', createPayload), 'admin/clusters');
    expect(created.status).toBe(200);
    expect(clusterMock.create).toHaveBeenCalledWith(expect.objectContaining({ user: mock.user }), createPayload);

    const clusterPath = 'admin/clusters/d6ea38c0-c66a-49cc-a6dc-184ec0279c68';
    const updated = await handle(new Request(`http://localhost:3000/api/v1/${clusterPath}`, {
      method: 'PATCH',
      headers: { Origin: 'http://localhost:3000', 'Content-Type': 'application/json' },
      body: JSON.stringify({ isDefault: true }),
    }), clusterPath);
    expect(updated.status).toBe(200);
    expect(clusterMock.update).toHaveBeenCalledWith(expect.objectContaining({ user: mock.user }), 'd6ea38c0-c66a-49cc-a6dc-184ec0279c68', { isDefault: true });

    const deleted = await handle(new Request(`http://localhost:3000/api/v1/${clusterPath}`, {
      method: 'DELETE',
      headers: { Origin: 'http://localhost:3000' },
    }), clusterPath);
    expect(deleted.status).toBe(200);
    expect(clusterMock.remove).toHaveBeenCalledWith(expect.objectContaining({ user: mock.user }), 'd6ea38c0-c66a-49cc-a6dc-184ec0279c68');
  });
});
describe('道具商城 API', () => {
  it('公开目录无需会话，分类无效返回 400', async () => {
    clusterMock.getDefault.mockResolvedValue({
      id: 'cluster-1',
      name: { 'zh-CN': '测试服', en: 'Test', es: 'Pruebas' },
      domain: 'localhost',
      caddyUser: null,
      caddyPassword: null,
      isDefault: true,
      endpoints: {
        isLocal: true,
        gameConfigUrl: new URL('../../../../config/server-game-common/IGCData/', import.meta.url).href,
        connectApiUrl: 'http://localhost:8080/api/connect/command',
      },
    });
    const response = await handle(new Request('http://localhost:3000/api/v1/items?kind=sword'), 'items');
    expect(response.status).toBe(200);
    const json = await response.json();
    expect(json.data.kind).toBe('sword');
    expect(json.data.items.length).toBeGreaterThan(0);
    expect(json.data.items.find((item: { section: number; index: number }) => item.section === 0 && item.index === 1).name).toBe('Short Sword');
    const zh = await handle(new Request('http://localhost:3000/api/v1/items?kind=sword', { headers: { Cookie: 'r2f2-locale=zh-CN' } }), 'items');
    expect((await zh.json()).data.items.find((item: { section: number; index: number }) => item.section === 0 && item.index === 1).name).toBe('短剑');
    const es = await handle(new Request('http://localhost:3000/api/v1/items?kind=sword', { headers: { 'X-Client-Type': 'app', 'Accept-Language': 'es-MX,zh-CN;q=0.5' } }), 'items');
    expect((await es.json()).data.items.find((item: { section: number; index: number }) => item.section === 0 && item.index === 1).name).toBe('Short Sword');
    const invalid = await handle(new Request('http://localhost:3000/api/v1/items?kind=unknown'), 'items');
    expect(invalid.status).toBe(400);
    clusterMock.getDefault.mockReset();
  });
  it('订单列表和创建要求身份，创建使用已验证的用户上下文', async () => {
    const list = await handle(new Request('http://localhost:3000/api/v1/orders'), 'orders');
    expect(list.status).toBe(401);
    expect(vi.mocked(listOrders)).not.toHaveBeenCalled();
    const input = { section: 0, index: 1, level: 15, excellent: [], additional: 16 };
    const unauthenticated = await handle(request('orders', input), 'orders');
    expect(unauthenticated.status).toBe(401);
    mock.jar.set(ACCESS_COOKIE, 'access');
    const created = await handle(request('orders', input), 'orders');
    expect(created.status).toBe(200);
    expect(vi.mocked(createOrder)).toHaveBeenCalledWith(expect.objectContaining({ user: mock.user }), input, 'en');
    const own = await handle(new Request('http://localhost:3000/api/v1/orders'), 'orders');
    expect(own.status).toBe(200);
    expect(vi.mocked(listOrders)).toHaveBeenCalledWith(expect.anything(), 'en');
  });
});
describe('认证 API', () => {
  it('使用 r2f2 会话 Cookie 名且不读取旧名称', async () => {
    expect(ACCESS_COOKIE).toBe('r2f2_access');
    expect(REFRESH_COOKIE).toBe('r2f2_refresh');
    mock.jar.set('balgass_access', 'legacy');
    await expect(context()).rejects.toMatchObject({ status: 401 });
    expect(mock.getUser).not.toHaveBeenCalled();
  });
  it.each(['signup', 'login'])(
    '发送用途 %s 决定是否允许建号',
    async (intent) => {
      const res = await handle(
        request('auth/otp/send', {
          email: 'me@example.com',
          intent,
          captchaToken: 'test-captcha-token',
        }),
        'auth/otp/send',
      );
      expect(res.status).toBe(200);
      expect(mock.send.mock.calls[0][0].options.shouldCreateUser).toBe(
        intent === 'signup',
      );
      expect(mock.send.mock.calls[0][0].options.captchaToken).toBe(
        'test-captcha-token',
      );
    },
  );
  it('已验证邮箱在注册页返回 409 且不发送邮件', async () => {
    mock.findAuthUser.mockResolvedValue({
      email: 'me@example.com',
      email_confirmed_at: '2026-01-01T00:00:00Z',
    });
    const res = await handle(
      request('auth/otp/send', {
        email: 'ME@example.com',
        intent: 'signup',
        captchaToken: 'test-captcha-token',
      }),
      'auth/otp/send',
    );
    expect(res.status).toBe(409);
    expect((await res.json()).error.code).toBe('EMAIL_ALREADY_REGISTERED');
    expect(mock.findAuthUser).toHaveBeenCalledWith('me@example.com');
    expect(mock.send).not.toHaveBeenCalled();
  });
  it('未验证邮箱继续注册验证码流程', async () => {
    mock.findAuthUser.mockResolvedValue({
      email: 'me@example.com',
      email_confirmed_at: null,
    });
    const res = await handle(
      request('auth/otp/send', {
        email: 'me@example.com',
        intent: 'signup',
        captchaToken: 'test-captcha-token',
      }),
      'auth/otp/send',
    );
    expect(res.status).toBe(200);
    expect(mock.send).toHaveBeenCalledOnce();
  });
  it('查重失败时不发送邮件，登录请求不查重', async () => {
    mock.findAuthUser.mockRejectedValue(new Error('lookup failed'));
    const signup = await handle(
      request('auth/otp/send', {
        email: 'me@example.com',
        intent: 'signup',
        captchaToken: 'test-captcha-token',
      }),
      'auth/otp/send',
    );
    expect(signup.status).toBe(503);
    expect(mock.send).not.toHaveBeenCalled();
    const login = await handle(
      request('auth/otp/send', {
        email: 'me@example.com',
        intent: 'login',
        captchaToken: 'test-captcha-token',
      }),
      'auth/otp/send',
    );
    expect(login.status).toBe(200);
    expect(mock.findAuthUser).toHaveBeenCalledOnce();
  });
  it('不泄露不存在的登录邮箱', async () => {
    mock.send.mockResolvedValue({
      error: { code: 'otp_disabled', status: 400 },
    });
    expect(
      (
        await handle(
          request('auth/otp/send', {
            email: 'none@example.com',
            intent: 'login',
            captchaToken: 'test-captcha-token',
          }),
          'auth/otp/send',
        )
      ).status,
    ).toBe(200);
  });
  it('Cookie 登录不返回令牌', async () => {
    const res = await handle(
      request('auth/otp/verify', { email: 'me@example.com', code: '123456' }),
      'auth/otp/verify',
    );
    const json = await res.json();
    expect(res.status).toBe(200);
    expect(json.data.accessToken).toBeUndefined();
    expect(json.data.refreshToken).toBeUndefined();
    expect(mock.jar.get(ACCESS_COOKIE)).toBe('access');
    expect(mock.jar.get(REFRESH_COOKIE)).toBe('refresh');
  });
  it('App 登录返回令牌且不设置 Cookie', async () => {
    const req = request(
      'auth/otp/verify',
      { email: 'me@example.com', code: '123456' },
      { 'X-Client-Type': 'app' },
    );
    req.headers.delete('Origin');
    const res = await handle(req, 'auth/otp/verify');
    expect((await res.json()).data.refreshToken).toBe('refresh');
    expect(mock.jar.size).toBe(0);
  });
  it.each(['过期', '重用'])('拒绝%s验证码，不产生会话', async () => {
    mock.verify.mockResolvedValue({
      data: { session: null },
      error: { code: 'otp_expired', status: 403 },
    });
    const res = await handle(
      request('auth/otp/verify', { email: 'me@example.com', code: '123456' }),
      'auth/otp/verify',
    );
    expect(res.status).toBe(400);
    expect((await res.json()).error.code).toBe('OTP_INVALID');
    expect(mock.jar.size).toBe(0);
  });
  it('跨站 Cookie 请求被拒绝', async () => {
    expect(
      (
        await handle(
          request('auth/otp/verify', {}, { Origin: 'https://evil.example' }),
          'auth/otp/verify',
        )
      ).status,
    ).toBe(403);
    expect(mock.verify).not.toHaveBeenCalled();
  });
  it('App 标记不能绕过 Cookie 用户身份验证', async () => {
    mock.jar.set(ACCESS_COOKIE, 'cookie-user');
    const req = new Request('http://localhost:3000', {
      headers: { 'X-Client-Type': 'app' },
    });
    await expect(context(req)).rejects.toMatchObject({ status: 401 });
  });
  it('Bearer 优先且由认证服务验证', async () => {
    mock.jar.set(ACCESS_COOKIE, 'other-user');
    const req = new Request('http://localhost:3000', {
      headers: { Authorization: 'Bearer app-token', 'X-Client-Type': 'app' },
    });
    expect((await context(req)).user.id).toBe('user-a');
    expect(mock.getUser).toHaveBeenCalledWith('app-token');
  });
  it('无身份和无效身份返回 401 JSON', async () => {
    const req = new Request('http://localhost:3000/api/v1/me');
    const res = await handle(req, 'me');
    expect(res.status).toBe(401);
    expect((await res.json()).error.code).toBe('UNAUTHENTICATED');
    expect(res.headers.get('Location')).toBeNull();
    mock.getUser.mockResolvedValue({
      data: { user: null },
      error: { status: 401 },
    });
    await expect(
      context(
        new Request('http://localhost:3000', {
          headers: { Authorization: 'Bearer bad', 'X-Client-Type': 'app' },
        }),
      ),
    ).rejects.toMatchObject({ status: 401 });
  });
  it('未验证邮箱不得读取资料', async () => {
    mock.getUser.mockResolvedValue({
      data: { user: { ...mock.user, email_confirmed_at: null } },
      error: null,
    });
    mock.jar.set(ACCESS_COOKIE, 'access');
    await expect(context()).rejects.toMatchObject({ status: 403 });
  });
  it('刷新 Cookie 会话不接受正文中的令牌', async () => {
    mock.jar.set(REFRESH_COOKIE, 'cookie-refresh');
    const res = await handle(
      request('auth/session/refresh', { refreshToken: 'attacker-token' }),
      'auth/session/refresh',
    );
    expect(res.status).toBe(200);
    expect(mock.refresh).toHaveBeenCalledWith({
      refresh_token: 'cookie-refresh',
    });
  });
  it('刷新失效清除 Cookie', async () => {
    mock.jar.set(ACCESS_COOKIE, 'old');
    mock.jar.set(REFRESH_COOKIE, 'old');
    mock.refresh.mockResolvedValue({
      data: { session: null },
      error: { code: 'refresh_token_not_found', status: 400 },
    });
    expect(
      (await handle(request('auth/session/refresh'), 'auth/session/refresh'))
        .status,
    ).toBe(401);
    expect(mock.jar.size).toBe(0);
  });
  it('退出撤销会话并清除 Cookie', async () => {
    mock.jar.set(ACCESS_COOKIE, 'old');
    mock.jar.set(REFRESH_COOKIE, 'old');
    expect((await handle(request('auth/logout'), 'auth/logout')).status).toBe(
      200,
    );
    expect(mock.signOut).toHaveBeenCalledWith('access', 'local');
    expect(mock.jar.size).toBe(0);
  });
  it('邮件限流具有稳定错误与重试时间', async () => {
    mock.send.mockResolvedValue({ error: { status: 429 } });
    const res = await handle(
      request('auth/otp/send', {
        email: 'me@example.com',
        intent: 'login',
        captchaToken: 'test-captcha-token',
      }),
      'auth/otp/send',
    );
    expect(res.status).toBe(429);
    expect(res.headers.get('Retry-After')).toBe('60');
  });
  it.each([
    ['http://localhost:3000', 'auth/otp/send'],
    ['http://localhost:3000', 'auth/passkeys/login/options'],
    ['https://r2f2.example', 'auth/otp/send'],
    ['https://r2f2.example', 'auth/passkeys/login/options'],
  ])('%s 的 %s 缺少 CAPTCHA 时拒绝请求', async (origin, path) => {
    process.env.APP_ORIGIN = origin;
    const res = await handle(
      request(
        path,
        path === 'auth/otp/send'
          ? { email: 'me@example.com', intent: 'signup' }
          : {},
        { Origin: origin },
      ),
      path,
    );
    expect(res.status).toBe(400);
    expect((await res.json()).error.code).toBe('CAPTCHA_REQUIRED');
    expect(mock.send).not.toHaveBeenCalled();
    expect(mock.start).not.toHaveBeenCalled();
  });
  it('Passkey 登录向 Supabase 传递 CAPTCHA token', async () => {
    mock.start.mockResolvedValue({ data: { challenge: 'test' }, error: null });
    const res = await handle(
      request('auth/passkeys/login/options', {
        captchaToken: 'test-captcha-token',
      }),
      'auth/passkeys/login/options',
    );
    expect(res.status).toBe(200);
    expect(mock.start).toHaveBeenCalledWith({
      options: { captchaToken: 'test-captcha-token' },
    });
  });
  it('不缓存私有响应', async () => {
    const res = await handle(
      new Request('http://localhost:3000/api/v1/me'),
      'me',
    );
    expect(res.headers.get('Cache-Control')).toBe('private, no-store');
    expect(res.headers.get('Vary')).toContain('Authorization');
  });
  it('passkey 重放由认证服务拒绝', async () => {
    mock.passkeyVerify.mockResolvedValue({
      data: null,
      error: { code: 'webauthn_challenge_not_found', status: 400 },
    });
    const res = await handle(
      request('auth/passkeys/login/verify', {
        challengeId: '00000000-0000-4000-8000-000000000001',
        credential: {
          id: 'cred',
          rawId: 'cred',
          type: 'public-key',
          response: {
            clientDataJSON: 'YQ',
            authenticatorData: 'YQ',
            signature: 'YQ',
          },
        },
      }),
      'auth/passkeys/login/verify',
    );
    expect(res.status).toBe(400);
    expect((await res.json()).error.code).toBe('WEBAUTHN_CHALLENGE_NOT_FOUND');
  });
  it('未知路径和错误方法返回稳定错误', async () => {
    const notFound = await handle(
      new Request('http://localhost:3000/api/v1/unknown'),
      'unknown',
    );
    expect(notFound.status).toBe(404);
    const wrong = await handle(
      new Request('http://localhost:3000/api/v1/auth/otp/send'),
      'auth/otp/send',
    );
    expect(wrong.status).toBe(405);
    expect(wrong.headers.get('Allow')).toBe('POST');
  });
  it('拒绝过大正文和非 JSON 内容', async () => {
    const huge = await handle(
      request('auth/otp/send', { extra: 'a'.repeat(33000) }),
      'auth/otp/send',
    );
    expect(huge.status).toBe(413);
    const notJson = request('auth/otp/send', {});
    notJson.headers.set('Content-Type', 'text/plain');
    expect((await handle(notJson, 'auth/otp/send')).status).toBe(415);
  });
  it('App 刷新必须显式提供令牌，不能借用 Cookie', async () => {
    mock.jar.set(REFRESH_COOKIE, 'browser-refresh');
    const req = request('auth/session/refresh', {}, { 'X-Client-Type': 'app' });
    req.headers.delete('Origin');
    expect((await handle(req, 'auth/session/refresh')).status).toBe(400);
    expect(mock.refresh).not.toHaveBeenCalled();
  });
  it('浏览器无刷新令牌时清除残留 Cookie', async () => {
    mock.jar.set(ACCESS_COOKIE, 'old');
    expect(
      (await handle(request('auth/session/refresh'), 'auth/session/refresh'))
        .status,
    ).toBe(401);
    expect(mock.jar.size).toBe(0);
  });
  it('认证服务短暂故障不清除 Cookie 或轮换会话', async () => {
    mock.jar.set(ACCESS_COOKIE, 'access');
    mock.jar.set(REFRESH_COOKIE, 'refresh');
    mock.getUser.mockResolvedValue({
      data: { user: null },
      error: { status: 503 },
    });
    const res = await handle(
      new Request('http://localhost:3000/api/v1/me'),
      'me',
    );
    expect(res.status).toBe(502);
    expect(mock.jar.get(REFRESH_COOKIE)).toBe('refresh');
    expect(mock.refresh).not.toHaveBeenCalled();
    mock.refresh.mockResolvedValue({
      data: { session: null },
      error: { status: 503 },
    });
    const refresh = await handle(
      request('auth/session/refresh'),
      'auth/session/refresh',
    );
    expect(refresh.status).toBe(502);
    expect(mock.jar.get(REFRESH_COOKIE)).toBe('refresh');
  });
  it('旧版无集群前缀的 game/servers 路由已移除', async () => {
    const listRes = await handle(
      new Request('http://localhost:3000/api/v1/game/servers'),
      'game/servers',
    );
    expect(listRes.status).toBe(404);
    expect(await listRes.json()).toMatchObject({ error: { code: 'NOT_FOUND' } });

    const singleRes = await handle(
      new Request('http://localhost:3000/api/v1/game/servers/1'),
      'game/servers/1',
    );
    expect(singleRes.status).toBe(404);
    expect(await singleRes.json()).toMatchObject({ error: { code: 'NOT_FOUND' } });
  });
  it('公开集群列表与嵌套服务器路由按管理员权限控制本地集群可见性', async () => {
    clusterMock.listPublic.mockResolvedValue([
      { domain: 'game.r2f2.com', name: { 'zh-CN': '国际服', en: 'Global', es: 'Global' } },
    ]);
    const listRes = await handle(
      new Request('http://localhost:3000/api/v1/game/clusters'),
      'game/clusters',
    );
    expect(listRes.status).toBe(200);
    expect(await listRes.json()).toEqual({
      data: [{ domain: 'game.r2f2.com', name: { 'zh-CN': '国际服', en: 'Global', es: 'Global' } }],
    });
    expect(clusterMock.listPublic).toHaveBeenCalledWith();

    clusterMock.getPublic.mockResolvedValueOnce({
      domain: 'localhost:8080',
      name: { 'zh-CN': '本地', en: 'Local', es: 'Local' },
    });
    const clusterRes = await handle(
      new Request('http://localhost:3000/api/v1/game/clusters/localhost%3A8080'),
      'game/clusters/localhost%3A8080',
    );
    expect(clusterRes.status).toBe(200);
    expect(clusterMock.getPublic).toHaveBeenCalledWith('localhost:8080');
    expect(await clusterRes.json()).toEqual({
      data: {
        domain: 'localhost:8080',
        name: { 'zh-CN': '本地', en: 'Local', es: 'Local' },
      },
    });

    const clusterMethodNotAllowed = await handle(
      new Request('http://localhost:3000/api/v1/game/clusters/localhost', { method: 'POST' }),
      'game/clusters/localhost',
    );
    expect(clusterMethodNotAllowed.status).toBe(405);

    const clusterBadEncoding = await handle(
      new Request('http://localhost:3000/api/v1/game/clusters/%E0%A4%A'),
      'game/clusters/%E0%A4%A',
    );
    expect(clusterBadEncoding.status).toBe(400);
    expect(await clusterBadEncoding.json()).toMatchObject({
      error: { code: 'INVALID_INPUT' },
    });

    clusterMock.getByDomain.mockResolvedValueOnce({
      id: 'local-1',
      name: { 'zh-CN': '本地', en: 'Local', es: 'Local' },
      domain: 'localhost:8080',
      caddyUser: null,
      caddyPassword: null,
      isDefault: false,
      endpoints: {
        isLocal: true,
        gameConfigUrl: '../../config/server-game-common/IGCData/',
        connectApiUrl: 'http://localhost:8080/api/connect/command',
      },
    });
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        Response.json({
          action: 'GetServerList',
          out: { server_list: [{ code: 0, name: 'Local-1', percent: 15, type: 1 }] },
        }),
      ),
    );
    try {
      const localServersRes = await handle(
        new Request('http://localhost:3000/api/v1/game/clusters/localhost%3A8080/servers'),
        'game/clusters/localhost%3A8080/servers',
      );
      expect(localServersRes.status).toBe(200);
      expect(clusterMock.getByDomain).toHaveBeenCalledWith('localhost:8080');
      expect(await localServersRes.json()).toEqual({
        data: [{ code: 0, name: 'Local-1', percent: 15, nonPvp: true }],
      });

      clusterMock.getByDomain.mockResolvedValueOnce({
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
      });
      vi.stubGlobal(
        'fetch',
        vi.fn().mockResolvedValue(
          Response.json({
            action: 'GetServer',
            out: { server: { code: 2, name: 'Global-2', url: 'https://game.r2f2.com/s2' } },
          }),
        ),
      );
      const singleRes = await handle(
        new Request('http://localhost:3000/api/v1/game/clusters/game.r2f2.com/servers/2'),
        'game/clusters/game.r2f2.com/servers/2',
      );
      expect(singleRes.status).toBe(200);
      expect(await singleRes.json()).toEqual({
        data: { code: 2, name: 'Global-2', playWsUrl: 'wss://game.r2f2.com/s2/api/game/play' },
      });

      clusterMock.getByDomain.mockResolvedValueOnce(null);
      const hiddenLocalRes = await handle(
        new Request('http://localhost:3000/api/v1/game/clusters/localhost/servers'),
        'game/clusters/localhost/servers',
      );
      expect(hiddenLocalRes.status).toBe(404);
      expect(await hiddenLocalRes.json()).toMatchObject({
        error: { code: 'CLUSTER_NOT_FOUND' },
      });

      const badEncodingRes = await handle(
        new Request('http://localhost:3000/api/v1/game/clusters/%E0%A4%A/servers'),
        'game/clusters/%E0%A4%A/servers',
      );
      expect(badEncodingRes.status).toBe(400);
      expect(await badEncodingRes.json()).toMatchObject({
        error: { code: 'INVALID_INPUT' },
      });
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it('allows CORS only for public game cluster discovery endpoints from configured game web origin', async () => {
    const prevGameWebUrl = process.env.NEXT_PUBLIC_GAME_WEB_URL;
    process.env.NEXT_PUBLIC_GAME_WEB_URL = 'https://play.r2f2.com';
    try {
      const preflight = await handle(
        new Request('http://localhost:3000/api/v1/game/clusters/game.r2f2.com/servers', {
          method: 'OPTIONS',
          headers: {
            Origin: 'https://play.r2f2.com',
            'Access-Control-Request-Method': 'GET',
            'Access-Control-Request-Headers': 'x-client-type, accept-language',
          },
        }),
        'game/clusters/game.r2f2.com/servers',
      );
      expect(preflight.status).toBe(204);
      expect(preflight.headers.get('access-control-allow-origin')).toBe('https://play.r2f2.com');
      expect(preflight.headers.get('access-control-allow-headers')).toContain('X-Client-Type');
      expect(preflight.headers.get('vary')).toContain('Origin');

      clusterMock.listPublic.mockResolvedValueOnce([]);
      const allowedGet = await handle(
        new Request('http://localhost:3000/api/v1/game/clusters', {
          method: 'GET',
          headers: { Origin: 'https://play.r2f2.com' },
        }),
        'game/clusters',
      );
      expect(allowedGet.status).toBe(200);
      expect(allowedGet.headers.get('access-control-allow-origin')).toBe('https://play.r2f2.com');

      const blockedOriginPreflight = await handle(
        new Request('http://localhost:3000/api/v1/game/clusters', {
          method: 'OPTIONS',
          headers: { Origin: 'https://evil.example' },
        }),
        'game/clusters',
      );
      expect(blockedOriginPreflight.status).toBe(405);
      expect(blockedOriginPreflight.headers.get('access-control-allow-origin')).toBeNull();

      const privatePreflight = await handle(
        new Request('http://localhost:3000/api/v1/me', {
          method: 'OPTIONS',
          headers: { Origin: 'https://play.r2f2.com' },
        }),
        'me',
      );
      expect(privatePreflight.status).toBe(405);
      expect(privatePreflight.headers.get('access-control-allow-origin')).toBeNull();
    } finally {
      if (prevGameWebUrl === undefined) {
        delete process.env.NEXT_PUBLIC_GAME_WEB_URL;
      } else {
        process.env.NEXT_PUBLIC_GAME_WEB_URL = prevGameWebUrl;
      }
    }
  });

  it('requires authentication for game ticket issuance and rejects unauthenticated requests', async () => {
    const unauth = await handle(
      request('game/tickets', { serverCode: 0, accountId: 1 }),
      'game/tickets',
    );
    expect(unauth.status).toBe(401);

    mock.jar.set(ACCESS_COOKIE, 'access');
    const badInput = await handle(
      request('game/tickets', { serverCode: -1, accountId: 1 }),
      'game/tickets',
    );
    expect(badInput.status).toBe(400);
  });
});
