import { useEffect, useState } from 'react';
import type { ChangeEvent, FC } from 'react';
import type { AuthUser } from '../types/auth.js';
import type {
  AdminResult,
  AdminUser,
  AuditAction,
  AuditLogEntry,
  // template-example:start
  DeletedBeritaItem,
  // template-example:end
  Paginated,
  UserStatusFilter,
} from '../types/admin.js';
import type { PaginationMeta } from '../types/api.js';
import {
  deleteUser,
  fetchAuditLogs,
  fetchUsers,
  restoreUser,
  // template-example:start
  fetchDeletedBerita,
  restoreBerita,
  // template-example:end
} from '../services/admin.js';
import { useDebounce } from '../hooks/useDebounce.js';
import { formatIndonesianDate } from '../utils/date.js';

type AdminTab =
  | 'users'
  | 'audit'
  // template-example:start
  | 'trash'
  // template-example:end
  ;

const AUDIT_LABELS: Record<AuditAction, string> = {
  // template-example:start
  BERITA_DELETED: 'menghapus berita',
  BERITA_RESTORED: 'memulihkan berita',
  // template-example:end
  USER_DELETED: 'menonaktifkan pengguna',
  USER_RESTORED: 'memulihkan pengguna',
  PASSWORD_RESET: 'mereset password',
};

interface AdminModalProps {
  isOpen: boolean;
  onClose: () => void;
  currentUser: AuthUser | null;
  /** Called after a restore so other lists on the page can refresh. */
  onDataChanged?: () => void;
}

const STATUS_OPTIONS: { value: UserStatusFilter; label: string }[] = [
  { value: 'active', label: 'Aktif' },
  { value: 'deleted', label: 'Terhapus' },
  { value: 'all', label: 'Semua' },
];

const EMPTY_PAGE = { data: [], meta: { total: 0, page: 1, limit: 10, totalPages: 0 } };

export const AdminModal: FC<AdminModalProps> = ({ isOpen, onClose, currentUser, onDataChanged }) => {
  const [activeTab, setActiveTab] = useState<AdminTab>('users');
  const [page, setPage] = useState<number>(1);
  const [status, setStatus] = useState<UserStatusFilter>('active');
  const [search, setSearch] = useState<string>('');
  const debouncedSearch: string = useDebounce<string>(search, 300);
  const [reloadKey, setReloadKey] = useState<number>(0);

  // template-example:start
  const [trash, setTrash] = useState<Paginated<DeletedBeritaItem>>(EMPTY_PAGE);
  // template-example:end
  const [users, setUsers] = useState<Paginated<AdminUser>>(EMPTY_PAGE);
  const [auditLogs, setAuditLogs] = useState<Paginated<AuditLogEntry>>(EMPTY_PAGE);
  const [isLoading, setIsLoading] = useState<boolean>(true);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [alert, setAlert] = useState<{ type: 'success' | 'error'; message: string } | null>(null);

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent): void => {
      if (e.key === 'Escape' && isOpen) {
        onClose();
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isOpen, onClose]);

  useEffect(() => {
    if (!isOpen) {
      return;
    }
    let isCancelled: boolean = false;

    const load = async (): Promise<void> => {
      if (activeTab === 'users') {
        const res: AdminResult<Paginated<AdminUser>> = await fetchUsers(status, debouncedSearch, page);
        if (isCancelled) return;
        if (res.success) setUsers(res.data);
        else setAlert({ type: 'error', message: res.message });
      }
      if (activeTab === 'audit') {
        const res: AdminResult<Paginated<AuditLogEntry>> = await fetchAuditLogs(page);
        if (isCancelled) return;
        if (res.success) setAuditLogs(res.data);
        else setAlert({ type: 'error', message: res.message });
      }
      // template-example:start
      if (activeTab === 'trash') {
        const res: AdminResult<Paginated<DeletedBeritaItem>> = await fetchDeletedBerita(page);
        if (isCancelled) return;
        if (res.success) setTrash(res.data);
        else setAlert({ type: 'error', message: res.message });
      }
      // template-example:end
      setIsLoading(false);
    };

    void load();
    return () => {
      isCancelled = true;
    };
  }, [isOpen, activeTab, page, status, debouncedSearch, reloadKey]);

  if (!isOpen || !currentUser) {
    return null;
  }

  const refetch = (): void => {
    setIsLoading(true);
    setReloadKey((prev: number) => prev + 1);
  };

  const switchTab = (tab: AdminTab): void => {
    // Re-selecting the open tab would never reload and leave the spinner on.
    if (tab === activeTab) return;
    setIsLoading(true);
    setAlert(null);
    setActiveTab(tab);
    setPage(1);
  };

  const showResult = (message: string, type: 'success' | 'error'): void => {
    setAlert({ type, message });
    setTimeout(() => setAlert(null), 3000);
  };

  const runAction = async <T,>(
    id: string,
    action: () => Promise<AdminResult<T>>,
    successMessage: string,
  ): Promise<void> => {
    setBusyId(id);
    const res: AdminResult<T> = await action();
    setBusyId(null);
    if (res.success) {
      showResult(successMessage, 'success');
      onDataChanged?.();
      refetch();
    } else {
      showResult(res.message, 'error');
    }
  };

  const handleDeactivate = (user: AdminUser): void => {
    const confirmed: boolean = window.confirm(
      `Nonaktifkan akun "${user.name}"? Pengguna langsung keluar dari semua sesi. Data tetap tersimpan dan bisa dipulihkan.`,
    );
    if (confirmed) {
      void runAction(user.id, () => deleteUser(user.id), 'Pengguna dinonaktifkan.');
    }
  };

  const metaByTab: Record<AdminTab, PaginationMeta> = {
    users: users.meta,
    audit: auditLogs.meta,
    // template-example:start
    trash: trash.meta,
    // template-example:end
  };
  const meta: PaginationMeta = metaByTab[activeTab];

  const tabButton = (tab: AdminTab, label: string) => (
    <button
      type="button"
      className={`py-2 px-4 rounded-lg text-xs font-semibold transition-all cursor-pointer ${
        activeTab === tab
          ? 'bg-linear-to-r from-violet-600 via-indigo-600 to-blue-600 text-white shadow-md'
          : 'text-slate-400 hover:text-white'
      }`}
      onClick={() => switchTab(tab)}
    >
      {label}
    </button>
  );

  return (
    <div
      className="fixed inset-0 z-100 bg-glass-backdrop/80 backdrop-blur-2xl flex items-center justify-center p-4 sm:p-6 overflow-y-auto"
      onClick={onClose}
      role="dialog"
      aria-modal="true"
      aria-labelledby="admin-modal-title"
      id="admin-modal"
    >
      <div
        className="w-full max-w-4xl bg-glass-surface/90 backdrop-blur-3xl border border-white/20 rounded-3xl p-6 sm:p-8 relative shadow-2xl shadow-black/80 my-auto flex flex-col max-h-[90vh]"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between pb-5 border-b border-white/10 gap-4">
          <div className="flex flex-col">
            <h2 id="admin-modal-title" className="text-lg font-extrabold text-white tracking-tight">
              🛡️ Panel Admin
            </h2>
            <span className="text-xs text-slate-400">
              Semua penghapusan bersifat soft delete: data tidak pernah hilang dan bisa dipulihkan.
            </span>
          </div>
          <button
            type="button"
            className="w-8 h-8 rounded-full bg-white/5 border border-white/10 text-slate-400 flex items-center justify-center hover:bg-rose-500/80 hover:text-white transition-all cursor-pointer"
            onClick={onClose}
            aria-label="Tutup panel admin"
          >
            ✕
          </button>
        </div>

        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 my-5">
          <div className="flex items-center gap-2 p-1 bg-white/5 rounded-xl border border-white/10">
            {tabButton('users', '👥 Pengguna')}
            {/* template-example:start */}
            {tabButton('trash', '🗑️ Berita Terhapus')}
            {/* template-example:end */}
            {tabButton('audit', '📜 Audit Log')}
          </div>

          {activeTab === 'users' && (
            <div className="flex flex-col sm:flex-row gap-2">
              <input
                type="search"
                value={search}
                onChange={(e: ChangeEvent<HTMLInputElement>) => {
                  setIsLoading(true);
                  setSearch(e.target.value);
                  setPage(1);
                }}
                placeholder="Cari nama atau email..."
                aria-label="Cari pengguna"
                className="py-2 px-3 rounded-xl text-xs bg-white/5 border border-white/10 text-white placeholder:text-slate-500 focus:outline-none focus:border-violet-400/60"
              />
              <div className="flex items-center gap-1 p-1 bg-white/5 rounded-xl border border-white/10">
                {STATUS_OPTIONS.map((option) => (
                  <button
                    key={option.value}
                    type="button"
                    className={`py-1.5 px-3 rounded-lg text-[11px] font-semibold transition-all cursor-pointer ${
                      status === option.value ? 'bg-white/15 text-white' : 'text-slate-400 hover:text-white'
                    }`}
                    onClick={() => {
                      setIsLoading(true);
                      setStatus(option.value);
                      setPage(1);
                    }}
                  >
                    {option.label}
                  </button>
                ))}
              </div>
            </div>
          )}
        </div>

        {alert && (
          <div
            role="status"
            className={`mb-4 p-3 rounded-xl text-xs font-semibold border ${
              alert.type === 'success'
                ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-300'
                : 'bg-rose-500/10 border-rose-500/30 text-rose-300'
            }`}
          >
            {alert.message}
          </div>
        )}

        <div className="flex-1 overflow-y-auto pr-1 flex flex-col gap-3" aria-busy={isLoading}>
          {isLoading ? (
            <div className="py-12 text-center text-slate-500 text-sm">Memuat data...</div>
          ) : activeTab === 'audit' ? (
            auditLogs.data.length === 0 ? (
              <div className="py-12 text-center text-slate-500 text-sm">Belum ada aktivitas tercatat.</div>
            ) : (
              auditLogs.data.map((entry: AuditLogEntry) => (
                <div key={entry.id} className="p-4 rounded-2xl bg-white/5 border border-white/10 text-xs flex flex-col gap-1">
                  <span className="text-white">
                    <span className="font-bold">{entry.actor.name}</span> {AUDIT_LABELS[entry.action]}
                    {entry.metadata?.title && <span className="text-slate-300"> “{entry.metadata.title}”</span>}
                    {entry.metadata?.email && <span className="text-slate-300"> {entry.metadata.email}</span>}
                  </span>
                  <span className="text-[11px] text-slate-500">
                    {formatIndonesianDate(entry.createdAt)} · {entry.actor.email}
                  </span>
                </div>
              ))
            )
          // template-example:start
          ) : activeTab === 'trash' ? (
            trash.data.length === 0 ? (
              <div className="py-12 text-center text-slate-500 text-sm">Tidak ada berita terhapus.</div>
            ) : (
              trash.data.map((item: DeletedBeritaItem) => (
                <div
                  key={item.id}
                  className="flex flex-col sm:flex-row sm:items-center justify-between p-4 rounded-2xl bg-white/5 border border-white/10 gap-4"
                >
                  <div className="flex flex-col min-w-0">
                    <div className="flex items-center gap-2 mb-1">
                      <span className="px-2 py-0.5 rounded-full text-[10px] font-bold uppercase bg-white/10 text-cyan-300">
                        {item.category}
                      </span>
                      <span className="px-2 py-0.5 rounded-full text-[10px] font-bold uppercase bg-rose-500/15 border border-rose-500/30 text-rose-300">
                        Terhapus {formatIndonesianDate(item.deletedAt ?? item.updatedAt)}
                      </span>
                    </div>
                    <h4 className="text-sm font-bold text-white truncate max-w-md">{item.title}</h4>
                    <span className="text-[11px] text-slate-500">Penulis: {item.author.name}</span>
                  </div>
                  <button
                    type="button"
                    className="py-1.5 px-3 rounded-lg text-xs font-semibold text-emerald-300 bg-emerald-500/15 hover:bg-emerald-500/25 border border-emerald-500/20 transition-all cursor-pointer disabled:opacity-50 self-end sm:self-center"
                    onClick={() => void runAction(item.id, () => restoreBerita(item.id), 'Berita dipulihkan.')}
                    disabled={busyId === item.id}
                  >
                    {busyId === item.id ? 'Memulihkan...' : '♻️ Pulihkan'}
                  </button>
                </div>
              ))
            )
          // template-example:end
          ) : users.data.length === 0 ? (
            <div className="py-12 text-center text-slate-500 text-sm">Tidak ada pengguna.</div>
          ) : (
            users.data.map((user: AdminUser) => {
              const isSelf: boolean = user.id === currentUser.id;
              return (
                <div
                  key={user.id}
                  className="flex flex-col sm:flex-row sm:items-center justify-between p-4 rounded-2xl bg-white/5 border border-white/10 gap-4"
                >
                  <div className="flex flex-col min-w-0">
                    <div className="flex items-center gap-2 mb-1">
                      <span className="text-sm font-bold text-white truncate">{user.name}</span>
                      <span className="px-2 py-0.5 rounded-full text-[10px] font-bold tracking-wider uppercase bg-violet-500/20 text-violet-300 border border-violet-500/30">
                        {user.role}
                      </span>
                      {user.deletedAt ? (
                        <span className="px-2 py-0.5 rounded-full text-[10px] font-bold uppercase bg-rose-500/15 border border-rose-500/30 text-rose-300">
                          Nonaktif
                        </span>
                      ) : (
                        <span className="px-2 py-0.5 rounded-full text-[10px] font-bold uppercase bg-emerald-500/15 border border-emerald-500/30 text-emerald-300">
                          Aktif
                        </span>
                      )}
                    </div>
                    <span className="text-[11px] text-slate-400 truncate">{user.email}</span>
                    <span className="text-[11px] text-slate-500">
                      Bergabung {formatIndonesianDate(user.createdAt)}
                    </span>
                  </div>
                  <div className="self-end sm:self-center">
                    {user.deletedAt ? (
                      <button
                        type="button"
                        className="py-1.5 px-3 rounded-lg text-xs font-semibold text-emerald-300 bg-emerald-500/15 hover:bg-emerald-500/25 border border-emerald-500/20 transition-all cursor-pointer disabled:opacity-50"
                        onClick={() => void runAction(user.id, () => restoreUser(user.id), 'Pengguna dipulihkan.')}
                        disabled={busyId === user.id}
                      >
                        {busyId === user.id ? 'Memulihkan...' : '♻️ Pulihkan'}
                      </button>
                    ) : (
                      <button
                        type="button"
                        className="py-1.5 px-3 rounded-lg text-xs font-semibold text-rose-300 bg-rose-500/15 hover:bg-rose-500/25 border border-rose-500/20 transition-all cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
                        onClick={() => handleDeactivate(user)}
                        disabled={isSelf || busyId === user.id}
                        title={isSelf ? 'Tidak dapat menonaktifkan akun sendiri' : undefined}
                      >
                        {busyId === user.id ? 'Memproses...' : '⛔ Nonaktifkan'}
                      </button>
                    )}
                  </div>
                </div>
              );
            })
          )}
        </div>

        {meta.totalPages > 1 && (
          <div className="flex items-center justify-between pt-4 mt-4 border-t border-white/10 text-xs text-slate-400">
            <span>
              Halaman {meta.page} dari {meta.totalPages} • {meta.total} data
            </span>
            <div className="flex gap-2">
              <button
                type="button"
                className="py-1.5 px-3 rounded-lg bg-white/5 border border-white/10 hover:bg-white/10 disabled:opacity-40 cursor-pointer"
                disabled={page <= 1}
                onClick={() => {
                  setIsLoading(true);
                  setPage(page - 1);
                }}
              >
                ← Sebelumnya
              </button>
              <button
                type="button"
                className="py-1.5 px-3 rounded-lg bg-white/5 border border-white/10 hover:bg-white/10 disabled:opacity-40 cursor-pointer"
                disabled={page >= meta.totalPages}
                onClick={() => {
                  setIsLoading(true);
                  setPage(page + 1);
                }}
              >
                Berikutnya →
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
};
