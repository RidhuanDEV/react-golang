import { authFetch } from './auth.js';
import { readErrorMessage } from './http.js';

export interface AccountResult {
  success: boolean;
  message: string;
}

async function post(
  endpoint: string,
  body: unknown,
  fallbackError: string,
  useSession: boolean = false,
): Promise<AccountResult> {
  try {
    const init: RequestInit = {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    };
    const res: Response = useSession
      ? await authFetch(endpoint, init)
      : await fetch(endpoint, { ...init, credentials: 'same-origin' });

    if (res.ok) {
      const data: { message?: string } = await res.json().catch(() => ({}));
      return { success: true, message: data.message ?? 'Berhasil.' };
    }
    if (res.status === 429) {
      return { success: false, message: 'Terlalu banyak permintaan. Coba lagi dalam 1 menit.' };
    }
    return { success: false, message: await readErrorMessage(res, fallbackError) };
  } catch {
    return { success: false, message: 'Gagal terhubung ke server.' };
  }
}

export function forgotPasswordApi(email: string): Promise<AccountResult> {
  return post('/api/auth/password/forgot', { email }, 'Gagal mengirim link reset password.');
}

export function resetPasswordApi(token: string, password: string): Promise<AccountResult> {
  return post('/api/auth/password/reset', { token, password }, 'Gagal mengubah password.');
}

export function verifyEmailApi(token: string): Promise<AccountResult> {
  return post('/api/auth/email/verify', { token }, 'Gagal memverifikasi email.');
}

export function resendVerificationApi(): Promise<AccountResult> {
  return post('/api/auth/email/verify/resend', undefined, 'Gagal mengirim ulang link verifikasi.', true);
}

export type AccountLink = { kind: 'reset-password' | 'verify-email'; token: string };

/**
 * Reads a token link (/reset-password?token=… or /verify-email?token=…) and
 * removes it from the address bar right away, so the single-use token does not
 * stay in history or leak through the Referer header.
 */
export function takeAccountLinkFromUrl(): AccountLink | null {
  const { pathname, search } = window.location;
  const kind: AccountLink['kind'] | null =
    pathname === '/reset-password' ? 'reset-password' : pathname === '/verify-email' ? 'verify-email' : null;
  const token: string | null = new URLSearchParams(search).get('token');
  if (!kind || !token) {
    return null;
  }
  window.history.replaceState(null, '', '/');
  return { kind, token };
}
