import { afterEach, describe, expect, it } from 'vitest';
import {
  buildGamePlayUrl,
  getGameWebOrigin,
  getGameWebUrl,
  parseGameWebUrl,
} from '../../src/lib/game-web';

const originalEnv = {
  NEXT_PUBLIC_GAME_WEB_URL: process.env.NEXT_PUBLIC_GAME_WEB_URL,
  NODE_ENV: process.env.NODE_ENV,
};

afterEach(() => {
  if (originalEnv.NEXT_PUBLIC_GAME_WEB_URL === undefined) {
    delete process.env.NEXT_PUBLIC_GAME_WEB_URL;
  } else {
    process.env.NEXT_PUBLIC_GAME_WEB_URL = originalEnv.NEXT_PUBLIC_GAME_WEB_URL;
  }
  (process.env as Record<string, string | undefined>).NODE_ENV = originalEnv.NODE_ENV;
});

describe('game-web config helpers', () => {
  it('accepts valid https URLs and local http URLs outside production', () => {
    expect(parseGameWebUrl('https://play.r2f2.com/')).toBe('https://play.r2f2.com');
    expect(parseGameWebUrl('https://play.r2f2.com/app/')).toBe('https://play.r2f2.com/app');
    expect(parseGameWebUrl('http://localhost:8060/')).toBe('http://localhost:8060');
    expect(parseGameWebUrl('http://127.0.0.1:8060')).toBe('http://127.0.0.1:8060');
  });

  it('rejects non-https remote URLs, credentials, query strings, and local http in production', () => {
    expect(parseGameWebUrl('')).toBeNull();
    expect(parseGameWebUrl('http://play.r2f2.com')).toBeNull();
    expect(parseGameWebUrl('https://user:pass@play.r2f2.com')).toBeNull();
    expect(parseGameWebUrl('https://play.r2f2.com/?foo=1')).toBeNull();
    expect(parseGameWebUrl('https://play.r2f2.com/#hash')).toBeNull();
    expect(parseGameWebUrl('javascript:alert(1)')).toBeNull();

    (process.env as Record<string, string | undefined>).NODE_ENV = 'production';
    expect(parseGameWebUrl('http://localhost:8060')).toBeNull();
    expect(parseGameWebUrl('https://play.r2f2.com')).toBe('https://play.r2f2.com');
  });

  it('extracts origin and builds play URLs with cluster and locale params', () => {
    process.env.NEXT_PUBLIC_GAME_WEB_URL = 'https://play.r2f2.com/client/';
    expect(getGameWebUrl()).toBe('https://play.r2f2.com/client');
    expect(getGameWebOrigin()).toBe('https://play.r2f2.com');

    expect(
      buildGamePlayUrl({
        apiOrigin: 'https://r2f2.com/',
        cluster: 'game.r2f2.com',
        locale: 'zh-CN',
        accountSlot: 2,
        hostOrigin: 'https://r2f2.com/',
      }),
    ).toBe(
      'https://play.r2f2.com/client/?api=https%3A%2F%2Fr2f2.com&cluster=game.r2f2.com&locale=zh-CN&account_slot=2&host_origin=https%3A%2F%2Fr2f2.com',
    );

    expect(buildGamePlayUrl({})).toBe('https://play.r2f2.com/client/');

    delete process.env.NEXT_PUBLIC_GAME_WEB_URL;
    expect(getGameWebUrl()).toBeNull();
    expect(getGameWebOrigin()).toBeNull();
    expect(buildGamePlayUrl({ cluster: 'r2f2.com' })).toBeNull();
  });
});
