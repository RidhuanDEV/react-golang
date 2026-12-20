import type {
  AuthResult,
  AuthUser,
  LoginCredentials,
  RawAuthResponse,
  RawUserProfile,
  RegisterCredentials,
} from '../types/auth.js';
import { readErrorMessage } from './http.js';

/**
 * Session model:
 * - the short-lived access token lives only in memory (never localStorage), so an
 *   XSS payload cannot read a long-lived credential from storage;
 * - the refresh token is an httpOnly cookie set by the API and sent automatically
 *   to /api/auth/* (same-origin via the Vite proxy / reverse proxy);
 * - on page load and before expiry the access token is renewed via /api/auth/refresh.
 */

type SessionListener = (user: AuthUser | null) => void;

const LEGACY_TOKEN_KEY: string = 'wartakaca_jwt_token';
const REFRESH_MARGIN_SECONDS: number = 60;
const MIN_REFRESH_DELAY_SECONDS: number = 10;

let accessToken: string | null = null;
let refreshTimer: ReturnType<typeof setTimeout> | null = null;
let inFlightRefresh: Promise<AuthUser | null> | null = null;
const listeners: Set<SessionListener> = new Set();

// Older versions stored the JWT in localStorage: remove it so it cannot leak.
try {
  localStorage.removeItem(LEGACY_TOKEN_KEY);
} catch {
  // localStorage unavailable (privacy mode)
}

export function getAccessToken(): string | null {
  return accessToken;
}

/** Notified when the session starts, is renewed with a new user, or ends. */
export function onSessionChange(listener: SessionListener): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function mapRawUser(raw: RawUserProfile): AuthUser {
  return {
    id: raw.id,
    email: raw.email,
    name: raw.name,
    role: raw.role,
    emailVerifiedAt: raw.emailVerifiedAt,
    createdAt: raw.createdAt,
    updatedAt: raw.updatedAt,
  };
}

function clearSession(): void {
  accessToken = null;
  if (refreshTimer) {
    clearTimeout(refreshTimer);
    refreshTimer = null;
  }
  listeners.forEach((listener: SessionListener) => listener(null));
}

function applySession(data: RawAuthResponse): AuthUser {
  accessToken = data.accessToken;
  const user: AuthUser = mapRawUser(data.user);

  if (refreshTimer) {
    clearTimeout(refreshTimer);
  }
  const delaySeconds: number = Math.max(
    data.expiresIn - REFRESH_MARGIN_SECONDS,
    MIN_REFRESH_DELAY_SECONDS,
  );
  refreshTimer = setTimeout(() => {
    void refreshSession();
  }, delaySeconds * 1000);

  listeners.forEach((listener: SessionListener) => listener(user));
  return user;
}

/**
 * Exchanges the refresh cookie for a new access token. Concurrent callers share
 * one request, because the server rotates the cookie on every refresh.
 */
export function refreshSession(): Promise<AuthUser | null> {
  if (inFlightRefresh) {
    return inFlightRefresh;
  }

  inFlightRefresh = (async (): Promise<AuthUser | null> => {
    try {
      const res: Response = await fetch('/api/auth/refresh', {
        method: 'POST',
        credentials: 'same-origin',
        headers: { Accept: 'application/json' },
      });
      if (!res.ok) {
        clearSession();
        return null;
      }
      return applySession(await res.json());
    } catch {
      // Network error: keep the current state; the next call will retry.
      return null;
    } finally {
      inFlightRefresh = null;
    }
  })();

  return inFlightRefresh;
}

interface AuthFetchOptions {
  /** On a final 401, retry once without credentials (public endpoints). */
  anonymousFallback?: boolean;
}

/**
 * fetch() that sends the in-memory access token and transparently renews it
 * once when the API answers 401.
 */
export async function authFetch(
  input: string,
  init: RequestInit = {},
  options: AuthFetchOptions = {},
): Promise<Response> {
  const send = (token: string | null): Promise<Response> => {
    const headers: Headers = new Headers(init.headers);
    if (token) {
      headers.set('Authorization', `Bearer ${token}`);
    } else {
      headers.delete('Authorization');
    }
    return fetch(input, { ...init, headers, credentials: 'same-origin' });
  };

  const sentToken: string | null = accessToken;
  const res: Response = await send(sentToken);
  if (res.status !== 401 || !sentToken) {
    return res;
  }

  // Another call may already have renewed the token.
  const renewedToken: string | null =
    accessToken && accessToken !== sentToken
      ? accessToken
      : (await refreshSession())
        ? accessToken
        : null;

  if (renewedToken) {
    return send(renewedToken);
  }
  return options.anonymousFallback ? send(null) : res;
}

async function submitCredentials(
  endpoint: string,
  body: LoginCredentials | RegisterCredentials,
  successMessage: string,
  fallbackError: string,
): Promise<AuthResult> {
  try {
    const res: Response = await fetch(endpoint, {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    });

    if (res.ok) {
      const data: RawAuthResponse = await res.json();
      const user: AuthUser = applySession(data);
      return { success: true, user, token: data.accessToken, message: successMessage };
    }

    if (res.status === 429) {
      return { success: false, message: 'Terlalu banyak percobaan. Coba lagi dalam 1 menit.' };
    }

    return { success: false, message: await readErrorMessage(res, fallbackError) };
  } catch {
    return { success: false, message: 'Gagal terhubung ke server autentikasi.' };
  }
}

export function loginApi(credentials: LoginCredentials): Promise<AuthResult> {
  return submitCredentials(
    '/api/auth/login',
    credentials,
    'Berhasil masuk ke akun!',
    'Email atau kata sandi tidak valid.',
  );
}

export function registerApi(credentials: RegisterCredentials): Promise<AuthResult> {
  return submitCredentials(
    '/api/auth/register',
    credentials,
    'Akun berhasil didaftarkan!',
    'Pendaftaran gagal. Pastikan format data benar.',
  );
}

/** Revokes the refresh session on the server and forgets the access token. */
export async function logoutApi(): Promise<void> {
  try {
    await fetch('/api/auth/logout', { method: 'POST', credentials: 'same-origin' });
  } catch {
    // Offline: the local session is cleared anyway; the cookie expires on its own.
  } finally {
    clearSession();
  }
}
