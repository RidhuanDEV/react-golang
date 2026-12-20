import type {
  AdminResult,
  AdminUser,
  AuditLogEntry,
  // template-example:start
  DeletedBeritaItem,
  // template-example:end
  Paginated,
  UserStatusFilter,
} from '../types/admin.js';
// template-example:start
import type { RawBeritaResponseItem } from '../types/berita.js';
// template-example:end
import { authFetch } from './auth.js';
import { readErrorMessage } from './http.js';

const PAGE_SIZE: number = 10;

async function request<T>(
  input: string,
  init: RequestInit,
  fallbackError: string,
): Promise<AdminResult<T>> {
  try {
    const res: Response = await authFetch(input, {
      ...init,
      headers: { Accept: 'application/json', ...init.headers },
    });
    if (res.ok) {
      const data: T = await res.json();
      return { success: true, data };
    }
    if (res.status === 401 || res.status === 403) {
      return { success: false, message: 'Sesi berakhir atau akses ditolak. Silakan login sebagai ADMIN.' };
    }
    return { success: false, message: await readErrorMessage(res, fallbackError) };
  } catch {
    return { success: false, message: 'Gagal terhubung ke server.' };
  }
}

// template-example:start
export function fetchDeletedBerita(page: number): Promise<AdminResult<Paginated<DeletedBeritaItem>>> {
  const query: URLSearchParams = new URLSearchParams({
    page: String(page),
    limit: String(PAGE_SIZE),
  });
  return request(`/api/berita/deleted?${query.toString()}`, {}, 'Gagal memuat berita terhapus.');
}

export function restoreBerita(id: string): Promise<AdminResult<RawBeritaResponseItem>> {
  return request(
    `/api/berita/${encodeURIComponent(id)}/restore`,
    { method: 'PATCH' },
    'Gagal memulihkan berita.',
  );
}
// template-example:end

export function fetchUsers(
  status: UserStatusFilter,
  search: string,
  page: number,
): Promise<AdminResult<Paginated<AdminUser>>> {
  const query: URLSearchParams = new URLSearchParams({
    status,
    page: String(page),
    limit: String(PAGE_SIZE),
  });
  if (search.trim()) {
    query.set('search', search.trim());
  }
  return request(`/api/users?${query.toString()}`, {}, 'Gagal memuat pengguna.');
}

export function deleteUser(id: string): Promise<AdminResult<AdminUser>> {
  return request(
    `/api/users/${encodeURIComponent(id)}`,
    { method: 'DELETE' },
    'Gagal menonaktifkan pengguna.',
  );
}

export function restoreUser(id: string): Promise<AdminResult<AdminUser>> {
  return request(
    `/api/users/${encodeURIComponent(id)}/restore`,
    { method: 'PATCH' },
    'Gagal memulihkan pengguna.',
  );
}

export function fetchAuditLogs(page: number): Promise<AdminResult<Paginated<AuditLogEntry>>> {
  const query: URLSearchParams = new URLSearchParams({
    page: String(page),
    limit: String(PAGE_SIZE),
  });
  return request(`/api/audit-logs?${query.toString()}`, {}, 'Gagal memuat audit log.');
}
