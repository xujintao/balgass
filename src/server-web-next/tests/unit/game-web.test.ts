import { afterEach, describe, expect, it } from 'vitest';
import {
  buildGamePlayUrl,
  detectPlayCornerAction,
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
        hostOrigin: 'https://r2f2.com/',
      }),
    ).toBe(
      'https://play.r2f2.com/client/?api=https%3A%2F%2Fr2f2.com&cluster=game.r2f2.com&locale=zh-CN&host_origin=https%3A%2F%2Fr2f2.com',
    );

    expect(buildGamePlayUrl({})).toBe('https://play.r2f2.com/client/');

    delete process.env.NEXT_PUBLIC_GAME_WEB_URL;
    expect(getGameWebUrl()).toBeNull();
    expect(getGameWebOrigin()).toBeNull();
    expect(buildGamePlayUrl({ cluster: 'r2f2.com' })).toBeNull();
  });

  it('selects play corner action based on fullscreen support, standalone mode, and iPhone UA', () => {
    const iphoneSafariUa =
      'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1';
    const iphoneChromeUa =
      'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/130.0.0.0 Mobile/15E148 Safari/604.1';
    const desktopChromeUa =
      'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36';

    expect(
      detectPlayCornerAction({
        fullscreenEnabled: true,
        standalone: false,
        userAgent: desktopChromeUa,
      }),
    ).toBe('fullscreen');

    expect(
      detectPlayCornerAction({
        fullscreenEnabled: true,
        standalone: true,
        userAgent: desktopChromeUa,
      }),
    ).toBe('fullscreen');

    expect(
      detectPlayCornerAction({
        fullscreenEnabled: false,
        standalone: false,
        userAgent: iphoneSafariUa,
      }),
    ).toBe('ios-pwa-guide');

    expect(
      detectPlayCornerAction({
        fullscreenEnabled: false,
        standalone: false,
        userAgent: iphoneChromeUa,
      }),
    ).toBe('ios-pwa-guide');

    expect(
      detectPlayCornerAction({
        fullscreenEnabled: false,
        standalone: true,
        userAgent: iphoneSafariUa,
      }),
    ).toBe('hidden');

    expect(
      detectPlayCornerAction({
        fullscreenEnabled: false,
        standalone: false,
        userAgent: desktopChromeUa,
      }),
    ).toBe('hidden');
  });
});
