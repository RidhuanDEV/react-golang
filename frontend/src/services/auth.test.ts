import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { authBody, jsonResponse } from '../test/http.js';

type AuthModule = typeof import('./auth.js');

const fetchMock = vi.fn<typeof fetch>();

/** auth.ts keeps the session in module state: load a fresh copy per test. */
async function loadAuth(): Promise<AuthModule> {
  vi.resetModules();
  return import('./auth.js');
}

function authorizationOf(call: number): string | null {
  const init: RequestInit | undefined = fetchMock.mock.calls[call]?.[1];
  return new Headers(init?.headers).get('Authorization');
}

beforeEach(() => {
  vi.useFakeTimers();
  fetchMock.mockReset();
  vi.stubGlobal('fetch', fetchMock);
});

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe('session storage', () => {
  it('keeps the access token in memory only and removes the legacy localStorage token', async () => {
    localStorage.setItem('wartakaca_jwt_token', 'old-token');
    const auth = await loadAuth();
    expect(localStorage.getItem('wartakaca_jwt_token')).toBeNull();

    fetchMock.mockResolvedValueOnce(jsonResponse(200, authBody('access-1')));
    const result = await auth.loginApi({ email: 'admin@example.com', password: 'Password123!' });

    expect(result.success).toBe(true);
    expect(auth.getAccessToken()).toBe('access-1');
    expect(JSON.stringify({ ...localStorage })).not.toContain('access-1');
  });
});

describe('refreshSession', () => {
  it('shares one request between concurrent callers (the server rotates the cookie)', async () => {
    const auth = await loadAuth();
    fetchMock.mockResolvedValueOnce(jsonResponse(200, authBody('access-2')));

    const [first, second] = await Promise.all([auth.refreshSession(), auth.refreshSession()]);

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(first?.id).toBe('u1');
    expect(second).toBe(first);
  });

  it('ends the session when the refresh cookie is rejected', async () => {
    const auth = await loadAuth();
    fetchMock.mockResolvedValueOnce(jsonResponse(200, authBody('access-1')));
    await auth.loginApi({ email: 'admin@example.com', password: 'Password123!' });

    const listener = vi.fn();
    auth.onSessionChange(listener);
    fetchMock.mockResolvedValueOnce(jsonResponse(401));

    await expect(auth.refreshSession()).resolves.toBeNull();
    expect(auth.getAccessToken()).toBeNull();
    expect(listener).toHaveBeenCalledWith(null);
  });

  it('keeps the session on a network error so the next call can retry', async () => {
    const auth = await loadAuth();
    fetchMock.mockResolvedValueOnce(jsonResponse(200, authBody('access-1')));
    await auth.loginApi({ email: 'admin@example.com', password: 'Password123!' });
    fetchMock.mockRejectedValueOnce(new TypeError('Failed to fetch'));

    await expect(auth.refreshSession()).resolves.toBeNull();
    expect(auth.getAccessToken()).toBe('access-1');
  });

  it('renews the access token one minute before it expires', async () => {
    const auth = await loadAuth();
    fetchMock.mockResolvedValueOnce(jsonResponse(200, authBody('access-1', 900)));
    await auth.loginApi({ email: 'admin@example.com', password: 'Password123!' });

    fetchMock.mockResolvedValueOnce(jsonResponse(200, authBody('access-2', 900)));
    await vi.advanceTimersByTimeAsync((900 - 60) * 1000);

    expect(fetchMock).toHaveBeenLastCalledWith('/api/auth/refresh', expect.anything());
    expect(auth.getAccessToken()).toBe('access-2');
  });
});

describe('authFetch', () => {
  it('renews an expired access token once and retries the request with the new one', async () => {
    const auth = await loadAuth();
    fetchMock.mockResolvedValueOnce(jsonResponse(200, authBody('expired')));
    await auth.loginApi({ email: 'admin@example.com', password: 'Password123!' });
    fetchMock.mockClear();

    fetchMock
      .mockResolvedValueOnce(jsonResponse(401))
      .mockResolvedValueOnce(jsonResponse(200, authBody('fresh')))
      .mockResolvedValueOnce(jsonResponse(200, { ok: true }));

    const res = await auth.authFetch('/api/auth/me');

    expect(res.status).toBe(200);
    expect(fetchMock).toHaveBeenCalledTimes(3);
    expect(authorizationOf(0)).toBe('Bearer expired');
    expect(authorizationOf(2)).toBe('Bearer fresh');
  });

  it('falls back to an anonymous request for public lists when the session cannot be renewed', async () => {
    const auth = await loadAuth();
    fetchMock.mockResolvedValueOnce(jsonResponse(200, authBody('expired')));
    await auth.loginApi({ email: 'admin@example.com', password: 'Password123!' });
    fetchMock.mockClear();

    fetchMock
      .mockResolvedValueOnce(jsonResponse(401))
      .mockResolvedValueOnce(jsonResponse(401))
      .mockResolvedValueOnce(jsonResponse(200, { data: [] }));

    const res = await auth.authFetch('/api/public-items', {}, { anonymousFallback: true });

    expect(res.status).toBe(200);
    expect(authorizationOf(2)).toBeNull();
  });

  it('returns the 401 for protected calls when the session cannot be renewed', async () => {
    const auth = await loadAuth();
    fetchMock.mockResolvedValueOnce(jsonResponse(200, authBody('expired')));
    await auth.loginApi({ email: 'admin@example.com', password: 'Password123!' });
    fetchMock.mockClear();

    fetchMock.mockResolvedValueOnce(jsonResponse(401)).mockResolvedValueOnce(jsonResponse(401));

    const res = await auth.authFetch('/api/users');

    expect(res.status).toBe(401);
    expect(fetchMock).toHaveBeenCalledTimes(2);
    expect(auth.getAccessToken()).toBeNull();
  });
});

describe('login errors', () => {
  it('explains rate limiting instead of a generic failure', async () => {
    const auth = await loadAuth();
    fetchMock.mockResolvedValueOnce(jsonResponse(429, { message: 'ThrottlerException' }));

    const result = await auth.loginApi({ email: 'a@b.co', password: 'x' });

    expect(result).toEqual({
      success: false,
      message: 'Terlalu banyak percobaan. Coba lagi dalam 1 menit.',
    });
  });
});
